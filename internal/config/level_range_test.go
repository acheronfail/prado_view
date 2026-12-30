package config

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestLevelRangeMatchesNativeCaptureAndFind(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/level_range_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var native struct {
		SHA      string `json:"exe_sha256"`
		Captures [][]json.RawMessage
		Find     [][]json.RawMessage
		Packet   []int `json:"packet_get_int"`
	}
	if e = json.Unmarshal(b, &native); e != nil || native.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(native.Captures) != 192 || len(native.Find) != 528 || len(native.Packet) != 256 {
		t.Fatal("native level range evidence", e)
	}
	for _, row := range native.Captures {
		if string(row[6]) != "true" {
			continue
		} // Connection/status/RPM are transaction-owner guards, not fabricated samples.
		var operation string
		var sample, before, after int
		_ = json.Unmarshal(row[0], &operation)
		_ = json.Unmarshal(row[4], &sample)
		_ = json.Unmarshal(row[5], &before)
		_ = json.Unmarshal(row[7], &after)
		refs, e := DecodeLevelRange([]byte{byte(before), byte(before >> 8)})
		if e != nil {
			t.Fatal(e)
		}
		updated, e := refs.Capture(operation, sample)
		if e != nil {
			t.Fatal(e)
		}
		raw, e := updated.Bytes()
		if e != nil || int(raw[0])|int(raw[1])<<8 != after {
			t.Fatal("native endpoint mismatch", row, e, raw)
		}
	}
	for _, row := range native.Find {
		code := byte(4)
		if string(row[0]) == "true" {
			code = 131
		}
		var empty, full int
		var expected []int
		_ = json.Unmarshal(row[1], &empty)
		_ = json.Unmarshal(row[2], &full)
		_ = json.Unmarshal(row[3], &expected)
		points, e := CalculateLevelThresholds(code, LevelRange{Empty: empty, Full: full})
		if (e == nil) != (string(row[4]) == "true") {
			t.Fatal("native FIND acceptance mismatch", row, e)
		}
		if len(expected) == 4 {
			for i, n := range expected {
				if points[i] != n {
					t.Fatal("native FIND calculation mismatch", row, points)
				}
			}
		}
	}
	for i, n := range native.Packet {
		if i != n {
			t.Fatal("packet ttNone domain changed")
		}
	}
}
func TestLevelRangeStagesOnlyFileBackedThresholds(t *testing.T) {
	t.Parallel()
	before, _ := levelFixture(t)
	code := 131
	refs := LevelRange{Empty: 220, Full: 20}
	calculated, e := EditLevelSensor(before.Data, LevelSensorEdit{Sensor: &code, Range: &refs})
	if e != nil {
		t.Fatal(e)
	}
	points, e := CalculateLevelThresholds(byte(code), refs)
	if e != nil {
		t.Fatal(e)
	}
	manual, e := EditLevelSensor(before.Data, LevelSensorEdit{Sensor: &code, Thresholds: points[:]})
	if e != nil || !bytes.Equal(calculated, manual) {
		t.Fatal("calculated draft differs from native manual Confirm", e)
	}
	values := documentValues(mustDoc(t, calculated))
	original := documentValues(mustDoc(t, before.Data))
	if len(values) != len(original) {
		t.Fatal("runtime18 references invented as configuration fields")
	}
	for _, bad := range []LevelSensorEdit{{Range: &refs}, {Sensor: &code, Range: &LevelRange{Empty: 20, Full: 220}}, {Sensor: &code, Range: &LevelRange{Empty: 3, Full: 0}}, {Sensor: &code, Range: &refs, Thresholds: []int{220, 180, 110, 30}}} {
		if _, e := EditLevelSensor(before.Data, bad); e == nil {
			t.Fatal("invalid calculated draft accepted", bad)
		}
	}
	for _, bad := range []LevelRange{{Empty: -1}, {Full: 256}} {
		if _, e := bad.Bytes(); e == nil {
			t.Fatal("invalid endpoint accepted", bad)
		}
	}
	for _, data := range [][]byte{nil, {0}, {0, 0, 0}} {
		if _, e := DecodeLevelRange(data); e == nil {
			t.Fatal("invalid reference shape accepted", data)
		}
	}
	if _, e := refs.Capture("guess", 123); e == nil {
		t.Fatal("unknown endpoint capture accepted")
	}
	if _, e := refs.Capture("empty", 256); e == nil {
		t.Fatal("out-of-range captured sample accepted")
	}
}
func TestLevelRangeIsMeasuredOnlyAndDoesNotEnterTheSavedFile(t *testing.T) {
	t.Parallel()
	before, _ := levelFixture(t)
	doc := mustDoc(t, before.Data)
	settings, e := ReadLevelSensor(doc, nil)
	if e != nil || settings.References != nil {
		t.Fatal("file default became runtime endpoints", e)
	}
	reads := append([]ReadResult(nil), before.Reads...)
	reads = append(reads, ReadResult{Query: Query{18, -1, -1, false}, Available: true, Data: []byte{0, 255}})
	settings, e = ReadLevelSensor(doc, reads)
	if e != nil || settings.References == nil || settings.References.Empty != 0 || settings.References.Full != 255 {
		t.Fatal("positive zero endpoint lost", e, settings)
	}
	reads[len(reads)-1].Available = false
	settings, e = ReadLevelSensor(doc, reads)
	if e != nil || settings.References != nil {
		t.Fatal("unavailable references fabricated", e)
	}
	reads[len(reads)-1].Available = true
	reads[len(reads)-1].Data = []byte{0}
	if _, e := ReadLevelSensor(doc, reads); e == nil {
		t.Fatal("malformed runtime register accepted")
	}
}
