package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"
)

func mapPresenceFixture(t *testing.T, flags uint16, flag2 byte, calibration []int) (Readback, restoreFixtureSource) {
	t.Helper()
	before := pressureFixture(t)
	source := restoreFixtureSource{}
	for _, read := range before.Reads {
		if read.Available {
			source[read.Query] = bytes.Clone(read.Data)
		}
	}
	source[Query{3, -1, -1, true}] = []byte{byte(flags), byte(flags >> 8), flag2, 0}
	p := make([]byte, 12)
	for i, n := range calibration {
		binary.LittleEndian.PutUint16(p[2*i:], uint16(n))
	}
	source[Query{120, -1, -1, true}] = p
	return restoreReadback(t, source), source
}
func TestMAPPresenceMatchesNativeHandler(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../research/map_presence_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var native struct {
		SHA   string `json:"exe_sha256"`
		Cases []struct {
			Before      uint16 `json:"flag1_before"`
			Flag2       byte
			Absent      bool   `json:"map_absent"`
			Calibration []int  `json:"pressure_coefficients"`
			After       uint16 `json:"flag1_after"`
		}
	}
	if err = json.Unmarshal(data, &native); err != nil {
		t.Fatal(err)
	}
	if native.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(native.Cases) != 96 {
		t.Fatal("invalid native MAP evidence")
	}
	for _, tc := range native.Cases {
		if !ordinaryFlag1(uint64(tc.Before)) {
			continue
		} // Native can repair unsupported dual-bit states; PradoView cannot infer their read schema.
		before, source := mapPresenceFixture(t, tc.Before, tc.Flag2, tc.Calibration)
		target, err := EditMAPPresence(before.Data, !tc.Absent)
		if err != nil {
			t.Fatal(tc, err)
		}
		unchanged := (tc.Before&0x2010 != 0) == !tc.Absent
		if unchanged {
			if !bytes.Equal(target, before.Data) {
				t.Fatal("no-op normalised mode")
			}
			continue
		}
		doc, _ := OpenDocument(target)
		values := documentValues(doc)
		if values["Generale.Flag1"] != strconv.Itoa(int(tc.After)) || values["Generale.Flag2"] != strconv.Itoa(int(tc.Flag2)) {
			t.Fatal("native flag mode differs", tc, values["Generale.Flag1"])
		}
		original, _ := OpenDocument(before.Data)
		for k, v := range documentValues(original) {
			if k != "Generale.Flag1" && k != "Generale.Ufficiale" && values[k] != v {
				t.Fatal("MAP edit changed sibling", k)
			}
		}
		plan, err := PlanRestore(before, target)
		if err != nil || len(plan.Writes) != 1 || plan.Writes[0].Record != 3 || !bytes.Equal(plan.Writes[0].Data, []byte{byte(tc.After), byte(tc.After >> 8), tc.Flag2, 0}) {
			t.Fatal("MAP restore plan", tc, plan, err)
		}
		write := plan.Writes[0]
		source[write.Query], err = write.ApplyToRead(source[write.Query])
		if err != nil {
			t.Fatal(err)
		}
		actual := restoreReadback(t, source)
		cmp, err := CompareRestoreConfigurations(actual.Data, target, actual.Reads)
		if err != nil || len(cmp.Differences) != 0 {
			t.Fatal("MAP readback mismatch", err)
		}
	}
}

func TestMAPProfilesReadAllOrdinarySensorsAndComponents(t *testing.T) {
	t.Parallel()
	for _, flag := range []uint16{9344, 1152, 1168} {
		for _, flag2 := range []byte{137, 129} {
			for reducer := uint16(0); reducer < 7; reducer++ {
				for gas := uint16(0); gas < 3; gas++ {
					selector := reducer | gas<<5
					t.Run(fmt.Sprintf("%x_%d_%d", flag, flag2, selector), func(t *testing.T) {
						_, source := sensorLiveFixture(t, selector)
						source[Query{3, -1, -1, true}] = []byte{byte(flag), byte(flag >> 8), flag2, 0}
						source[Query{120, -1, -1, true}] = []byte{100, 0, 244, 1, 100, 0, 244, 1, 35, 0, 58, 3}
						before := restoreReadback(t, source)
						doc, _ := OpenDocument(before.Data)
						settings, err := ReadMAPPresence(doc, before.Reads)
						if err != nil || settings.Present != (flag&0x2010 != 0) {
							t.Fatal("mode projection", err)
						}
						if _, err := ReadSensorSetup(doc, before.Reads); err != nil {
							t.Fatal(err)
						}
						if _, err := readTemperatureCorrection(doc, before.Reads, "gas_temperature"); err != nil {
							t.Fatal(err)
						}
						if _, err := readTemperatureCorrection(doc, before.Reads, "reducer_temperature"); err != nil {
							t.Fatal(err)
						}
						// Re-encode a component temperature through the existing complete read path;
						// changing only MAP/diagnosis words cannot change its engineering value.
						source[Query{3, -1, -1, true}] = []byte{128, 36, 137, 0}
						original := restoreReadback(t, source)
						originalDoc, _ := OpenDocument(original.Data)
						a, b := documentValues(originalDoc), documentValues(doc)
						for k, v := range a {
							if k != "Generale.Flag1" && k != "Generale.Flag2" && b[k] != v {
								t.Fatal("MAP mode changed component/core conversion", k)
							}
						}
					})
				}
			}
		}
	}
}

func TestMAPPresenceRequiresFreshCompleteCalibrationAndPreservesFuelState(t *testing.T) {
	t.Parallel()
	before, _ := mapPresenceFixture(t, 9344|0x1800, 137, []int{100, 500, 100, 500, 35, 826})
	doc, _ := OpenDocument(before.Data)
	for _, query := range []Query{{3, -1, -1, true}, {120, -1, -1, true}} {
		for _, mutation := range []string{"missing", "short", "changed"} {
			reads := append([]ReadResult(nil), before.Reads...)
			for i := range reads {
				if reads[i].Query == query {
					reads[i].Data = bytes.Clone(reads[i].Data)
					switch mutation {
					case "missing":
						reads[i].Available = false
					case "short":
						reads[i].Data = reads[i].Data[:len(reads[i].Data)-1]
					case "changed":
						reads[i].Data[0] ^= 1
					}
				}
			}
			if _, err := ReadMAPPresence(doc, reads); err == nil {
				t.Fatal("stale MAP evidence accepted", query, mutation)
			}
			target, err := EditMAPPresence(before.Data, false)
			if err != nil {
				t.Fatal(err)
			}
			stale := before
			stale.Reads = reads
			if _, err := PlanRestore(stale, target); err == nil {
				t.Fatal("MAP load accepted incomplete/stale calibration", query, mutation)
			}
		}
	}
	target, err := EditMAPPresence(before.Data, false)
	if err != nil {
		t.Fatal(err)
	}
	edited, _ := OpenDocument(target)
	for i := range edited {
		for j := range edited[i].Entries {
			if edited[i].Name == "Generale" && edited[i].Entries[j].Key == "Flag1" {
				edited[i].Entries[j].Value = "1152"
			}
		}
	}
	target, _ = EncodeDocument(edited) // File saved on petrol; current ECU is on gas.
	plan, err := PlanRestore(before, target)
	if err != nil || len(plan.Writes) != 1 || binary.LittleEndian.Uint16(plan.Writes[0].Data) != 1152|0x1800 {
		t.Fatal("restore changed observed fuel-state bits", plan, err)
	}
	for _, flags := range []uint64{0, 9360, 9345, 65536, 0xffff} {
		if ordinaryFlag1(flags) {
			t.Fatal("unknown flag profile accepted", flags)
		}
	}
	for _, flags := range []uint64{9344, 1152, 1168, 9344 | 0x1800, 1152 | 0x1800, 1168 | 0x1800} {
		if !ordinaryFlag1(flags) {
			t.Fatal("known MAP mode rejected", flags)
		}
	}
	var evidence struct {
		Entries  int `json:"component_entries"`
		Profiles []struct {
			SHA string `json:"entries_sha256"`
		}
		Reads []any `json:"observed_flag_word_reads"`
	}
	b, err := os.ReadFile("../../research/map_component_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, &evidence); err != nil || evidence.Entries != 553 || len(evidence.Profiles) != 6 || len(evidence.Reads) != 0 {
		t.Fatal("component profile evidence missing", err)
	}
	for _, p := range evidence.Profiles {
		if !reflect.DeepEqual(p, evidence.Profiles[0]) {
			t.Fatal("native component results differ between modes")
		}
	}
}
