package config

import (
	"bytes"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func levelFixture(t *testing.T) (Readback, restoreFixtureSource) {
	t.Helper()
	_, s := changeoverSetupFixture(t, 0)
	s[Query{36, -1, -1, false}] = []byte{129}
	s[Query{37, -1, -1, true}] = []byte{199, 140, 93, 39}
	caps := make([]byte, 30)
	caps[8] = 4
	s[Query{194, -1, -1, true}] = caps
	return restoreReadback(t, s), s
}
func TestLevelSensorMatchesNativeCodecsAndInstalledChoices(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/level_sensor_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var native struct {
		SHA         string `json:"exe_sha256"`
		Conversions []struct {
			Inverted bool
			Cases    [][3]int
		} `json:"threshold_conversions"`
	}
	if e = json.Unmarshal(b, &native); e != nil || native.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(native.Conversions) != 8 {
		t.Fatal("native level sensor evidence", e)
	}
	for _, group := range native.Conversions {
		code := byte(4)
		if group.Inverted {
			code = 131
		}
		if len(group.Cases) != 256 {
			t.Fatal("incomplete native conversions")
		}
		for _, sample := range group.Cases {
			if levelDisplay(code, sample[0]) != sample[1] || levelDisplay(code, sample[1]) != sample[2] {
				t.Fatal("native scale mismatch", group, sample)
			}
		}
	}
	b, e = os.ReadFile("../../research/level_sensor_choices_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var choices struct {
		DLL   string `json:"dll_sha256"`
		Cases []struct {
			Available bool `json:"available194"`
			Bits      byte `json:"byte8"`
			Items     []struct {
				Index int
				Name  string
			}
		}
	}
	if e = json.Unmarshal(b, &choices); e != nil || len(choices.Cases) != 8 || choices.DLL != "eb7d1200b034f555bbd8e9c3b14d275e20e7d4847b32bfad25efbe806da2ad1e" {
		t.Fatal("native dropdown evidence", e)
	}
	mapping := map[int]byte{0: 129, 1: 2, 5: 7, 14: 4, 15: 131}
	for _, c := range choices.Cases {
		options := levelSensorOptions(c.Available && c.Bits&4 != 0)
		if len(options) != len(c.Items) {
			t.Fatal("dropdown mismatch")
		}
		for i, o := range options {
			if o.Code != mapping[c.Items[i].Index] {
				t.Fatal("choice ID confused with visible position", o, c.Items)
			}
		}
	}
}
func TestLevelSensorPresetResetCustomPreservationAndPlans(t *testing.T) {
	t.Parallel()
	before, s := levelFixture(t)
	on := 129
	unchanged, e := EditLevelSensor(before.Data, LevelSensorEdit{Sensor: &on})
	if e != nil || !bytes.Equal(unchanged, before.Data) {
		t.Fatal("unchanged draft resets preset", e)
	}
	for _, option := range levelSensorOptions(true) {
		code := int(option.Code)
		target, e := EditLevelSensor(before.Data, LevelSensorEdit{Sensor: &code, Reset: len(option.Defaults) > 0})
		if e != nil {
			t.Fatal(e)
		}
		setup, e := ReadLevelSensor(mustDoc(t, target), nil)
		if e != nil || setup.Code != option.Code {
			t.Fatal("level settings", e, setup)
		}
		values := documentValues(mustDoc(t, target))
		original := documentValues(mustDoc(t, before.Data))
		for i := 0; i < 4; i++ {
			want := int(s[Query{37, -1, -1, true}][i])
			if len(option.Defaults) > 0 {
				want = levelDisplay(option.Code, option.Defaults[i])
			}
			if values["SensoreDiLivello.RifSensore"+strconv.Itoa(i)] != strconv.Itoa(want) {
				t.Fatal("preset/raw preservation mismatch", option, i, values)
			}
		}
		for k, v := range original {
			if k != "Generale.Ufficiale" && k != "SensoreDiLivello.TipoSensore" && k != "SensoreDiLivello.RifSensore0" && k != "SensoreDiLivello.RifSensore1" && k != "SensoreDiLivello.RifSensore2" && k != "SensoreDiLivello.RifSensore3" && values[k] != v {
				t.Fatal("unrelated level setting changed", k)
			}
		}
		plan, e := PlanRestore(before, target)
		if e != nil {
			t.Fatal("level restore plan", option, e)
		}
		copySource := restoreFixtureSource{}
		for q, data := range s {
			copySource[q] = bytes.Clone(data)
		}
		for _, w := range plan.Writes {
			if w.Record != 36 && w.Record != 37 && w.Record != 53 {
				t.Fatal("unexpected level write", w)
			}
			copySource[w.Query], e = w.ApplyToRead(copySource[w.Query])
			if e != nil {
				t.Fatal(e)
			}
		}
		after := restoreReadback(t, copySource)
		cmp, e := CompareRestoreConfigurations(after.Data, target, after.Reads)
		if e != nil || len(cmp.Differences) != 0 {
			t.Fatal("level full readback", e, cmp)
		}
	}
	inverted := 131
	target, e := EditLevelSensor(before.Data, LevelSensorEdit{Sensor: &inverted, Thresholds: []int{220, 180, 110, 30}})
	if e != nil {
		t.Fatal(e)
	}
	settings, e := ReadLevelSensor(mustDoc(t, target), nil)
	if e != nil || settings.Thresholds != [4]int{220, 180, 110, 30} {
		t.Fatal("custom level counts", e, settings)
	}
	for _, bad := range []LevelSensorEdit{{}, {Sensor: levelInt(999)}, {Sensor: levelInt(133)}, {Reset: true, Sensor: levelInt(4)}, {Thresholds: []int{}}, {Thresholds: []int{1, 2, 3}}, {Thresholds: []int{1, 2, 3, 4, 5}}, {Thresholds: []int{1, 2, 3, 4}}, {Sensor: &inverted, Thresholds: []int{10, 20, 30, 40}}, {Sensor: &inverted, Thresholds: []int{40, 30, 30, 10}}, {Sensor: &inverted, Thresholds: []int{256, 30, 20, 10}}} {
		if _, e := EditLevelSensor(before.Data, bad); e == nil {
			t.Fatal("invalid level edit accepted", bad)
		}
	}
}
func TestLevelSensorFreshnessAvailabilityAndCartesioGate(t *testing.T) {
	t.Parallel()
	before, _ := levelFixture(t)
	cartesio := 7
	target, e := EditLevelSensor(before.Data, LevelSensorEdit{Sensor: &cartesio})
	if e != nil {
		t.Fatal(e)
	}
	for _, available := range []bool{false, true} {
		for _, bits := range []byte{0, 1, 4, 255} {
			reads := append([]ReadResult(nil), before.Reads...)
			for i := range reads {
				if reads[i].Query.Record == 194 {
					reads[i].Available = available
					reads[i].Data = make([]byte, 30)
					reads[i].Data[8] = bits
				}
			}
			setup, e := ReadLevelSensor(mustDoc(t, before.Data), reads)
			if e != nil || !setup.CanEdit {
				t.Fatal("basic level editing requires unrelated optional capability", e)
			}
			cmp, e := CompareRestoreConfigurations(before.Data, target, reads)
			if e != nil || cmp.CanRestore != (available && bits&4 != 0) {
				t.Fatal("Cartesio gate", e, cmp)
			}
		}
	}
	for _, q := range []Query{{36, -1, -1, false}, {37, -1, -1, true}, {194, -1, -1, true}} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Query == q {
				reads[i].Data = []byte{0}
			}
		}
		if _, e := ReadLevelSensor(mustDoc(t, before.Data), reads); e == nil {
			t.Fatal("stale/malformed level data accepted", q)
		}
	}
	reads := append([]ReadResult(nil), before.Reads...)
	for i := range reads {
		if reads[i].Query.Record == 37 {
			reads[i].Available = false
		}
	}
	if _, e := ReadLevelSensor(mustDoc(t, before.Data), reads); e == nil {
		t.Fatal("unavailable level vector fabricated")
	}
}

func levelInt(value int) *int { return &value }

func TestLevelSensorEditorMatchesNativeConfirmGuards(t *testing.T) {
	t.Parallel()
	data, e := os.ReadFile("../../research/level_sensor_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var native struct{ Guards [][]json.RawMessage }
	if e = json.Unmarshal(data, &native); e != nil || len(native.Guards) != 12 {
		t.Fatal("native Confirm cases", e)
	}
	before, _ := levelFixture(t)
	for _, row := range native.Guards {
		code := 4
		if string(row[0]) == "true" {
			code = 131
		}
		var points []int
		if e = json.Unmarshal(row[1], &points); e != nil {
			t.Fatal(e)
		}
		_, e := EditLevelSensor(before.Data, LevelSensorEdit{Sensor: &code, Thresholds: points})
		if (e == nil) != (string(row[2]) == "true") {
			t.Fatal("native Confirm guard mismatch", row, e)
		}
	}
}
