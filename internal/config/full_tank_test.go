package config

import (
	"bytes"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func fullTankFixture(t *testing.T) (Readback, restoreFixtureSource) {
	t.Helper()
	_, s := levelFixture(t)
	s[Query{250, -1, -1, true}] = []byte{0, 0, 0xab, 0xcd}
	s[Query{194, -1, -1, true}][15] = 16
	return restoreReadback(t, s), s
}
func TestFullTankMatchesNativeAndPreservesOtherFlagFamilies(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/full_tank_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var native struct {
		SHA          string               `json:"exe_sha256"`
		Cases        [][]json.RawMessage  `json:"cases"`
		Capabilities [][2]json.RawMessage `json:"capabilities"`
	}
	if e = json.Unmarshal(b, &native); e != nil || native.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(native.Cases) != 48 || len(native.Capabilities) != 256 {
		t.Fatal("native full-tank evidence", e)
	}
	before, s := fullTankFixture(t)
	for _, row := range native.Cases {
		data := mutateConfiguration(t, before.Data, "Generale", "Flag5", string(row[0]))
		data = mutateConfiguration(t, data, "Generale", "Flag6", string(row[1]))
		enabled := string(row[2]) == "true"
		target, e := EditLevelSensor(data, LevelSensorEdit{FullTank: &enabled})
		if e != nil {
			t.Fatal(e)
		}
		old, values := documentValues(mustDoc(t, data)), documentValues(mustDoc(t, target))
		if values["Generale.Flag5"] != string(row[3]) || values["Generale.Flag6"] != string(row[4]) {
			t.Fatal("native flag mismatch", row)
		}
		for k, v := range old {
			if k != "Generale.Flag5" && k != "Generale.Ufficiale" && values[k] != v {
				t.Fatal("unrelated field changed", k)
			}
		}
		if string(row[0]) == string(row[3]) && !bytes.Equal(data, target) {
			t.Fatal("no-op changed bytes")
		}
	}
	for _, row := range native.Capabilities {
		n, _ := strconv.Atoi(string(row[0]))
		s[Query{194, -1, -1, true}][15] = byte(n)
		back := restoreReadback(t, s)
		setting, e := ReadFullTankRecognition(mustDoc(t, back.Data), back.Reads)
		if e != nil || setting.CanEdit != (string(row[1]) == "true") {
			t.Fatal("capability mismatch", row, e)
		}
	}
}
func TestFullTankReviewPlanAndAvailability(t *testing.T) {
	t.Parallel()
	before, s := fullTankFixture(t)
	enabled := true
	target, e := EditLevelSensor(before.Data, LevelSensorEdit{FullTank: &enabled})
	if e != nil {
		t.Fatal(e)
	}
	cmp, e := CompareRestoreConfigurations(before.Data, target, before.Reads)
	if e != nil || !cmp.CanRestore {
		t.Fatal(cmp, e)
	}
	found := false
	for _, d := range cmp.Differences {
		if d.Label == "Full-tank recognition" {
			found = d.Before == "Off" && d.After == "On"
		}
	}
	if !found {
		t.Fatal("missing named review", cmp)
	}
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	if len(plan.Writes) != 2 || plan.Writes[0].Record != 250 || !bytes.Equal(plan.Writes[0].Data, []byte{0, 16, 0xab, 0xcd}) || plan.Writes[1].Record != 53 {
		t.Fatal("wrong flags vector", plan)
	}
	for _, kind := range []string{"unsupported", "unavailable", "short", "stale", "short-cap"} {
		t.Run(kind, func(t *testing.T) {
			reads := append([]ReadResult(nil), before.Reads...)
			for i := range reads {
				switch reads[i].Record {
				case 194:
					reads[i].Data = bytes.Clone(reads[i].Data)
					if kind == "unsupported" {
						reads[i].Data[15] = 0
					}
					if kind == "short-cap" {
						reads[i].Data = []byte{16}
					}
				case 250:
					if kind == "unavailable" {
						reads[i].Available = false
					}
					if kind == "short" {
						reads[i].Data = []byte{0, 0}
					}
					if kind == "stale" {
						reads[i].Data = []byte{1, 0, 0xab, 0xcd}
					}
				}
			}
			setting, e := ReadFullTankRecognition(mustDoc(t, before.Data), reads)
			if e == nil && setting.CanEdit {
				t.Fatal("bad evidence allowed editing")
			}
			cmp, e := CompareRestoreConfigurations(before.Data, target, reads)
			if e != nil {
				t.Fatal(e)
			}
			if kind == "unavailable" {
				for _, d := range cmp.Differences {
					if d.Key == "Flag5" && !d.Unavailable {
						t.Fatal("unavailable field advertised")
					}
				}
			} else if cmp.CanRestore {
				t.Fatal("unsupported flag mutation allowed", cmp)
			}
		})
	}
	for _, w := range plan.Writes {
		var e error
		s[w.Query], e = w.ApplyToRead(s[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	after := restoreReadback(t, s)
	cmp, e = CompareRestoreConfigurations(after.Data, target, after.Reads)
	if e != nil || len(cmp.Differences) != 0 {
		t.Fatal("readback", cmp, e)
	}
}
