package config

import (
	"bytes"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func startingFixture(t *testing.T) (Readback, restoreFixtureSource) {
	t.Helper()
	_, s := changeoverSetupFixture(t, 0)
	s[Query{213, -1, -1, false}] = []byte{255}
	caps := make([]byte, 30)
	caps[8] = 1
	s[Query{194, -1, -1, true}] = caps
	return restoreReadback(t, s), s
}
func TestEmergencyStartAllowanceMatchesNativeBytesAndPreservesSettings(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/starting_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var native struct {
		SHA       string `json:"exe_sha256"`
		Emergency struct {
			Cases [][]int `json:"cases"`
			Total int     `json:"total_cases"`
		}
	}
	if e = json.Unmarshal(b, &native); e != nil || native.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(native.Emergency.Cases) != 256 || native.Emergency.Total != 12288 {
		t.Fatal("native emergency allowance evidence", e)
	}
	before, s := startingFixture(t)
	description := bytes.Clone(s[Query{53, -1, -1, true}])
	original := documentValues(mustDoc(t, before.Data))
	for _, c := range native.Emergency.Cases {
		n := c[0]
		target, e := EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: 1600, Delay: 30, EmergencyStarts: &n})
		if e != nil {
			t.Fatal(n, e)
		}
		settings, e := ReadEmergencyStartAllowance(mustDoc(t, target), nil)
		if e != nil || settings.Allowed != c[1] {
			t.Fatal("native allowance mismatch", n, e, settings)
		}
		values := documentValues(mustDoc(t, target))
		for k, want := range original {
			if k != "Accensione-Cambio.Prt0024" && k != "Generale.Ufficiale" && values[k] != want {
				t.Fatal("unrelated starting setting changed", n, k)
			}
		}
		if n == 255 && !bytes.Equal(target, before.Data) {
			t.Fatal("no-op allowance changed the original file")
		}
		if n == 0 || n == 1 || n == 254 {
			plan, e := PlanRestore(before, target)
			if e != nil || len(plan.Writes) != 2 || plan.Writes[0].Record != 213 || !bytes.Equal(plan.Writes[0].Data, []byte{byte(n)}) || plan.Writes[1].Record != 53 {
				t.Fatal("allowance plan", n, e, plan.Writes)
			}
			for _, w := range plan.Writes {
				s[w.Query], e = w.ApplyToRead(s[w.Query])
				if e != nil {
					t.Fatal(e)
				}
			}
			after := restoreReadback(t, s)
			cmp, e := CompareRestoreConfigurations(after.Data, target, after.Reads)
			if e != nil || len(cmp.Differences) != 0 {
				t.Fatal("allowance full readback", e, cmp)
			}
			s[Query{213, -1, -1, false}] = []byte{255}
			s[Query{53, -1, -1, true}] = bytes.Clone(description)
		}
	}
}
func TestStartingModesCompleteRestoreAndNativeSchemaEvidence(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/starting_profile_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var native struct {
		Reads      int `json:"read_descriptors"`
		Bindings   int `json:"file_bindings"`
		Writes     int `json:"write_calls"`
		Components int `json:"component_entries"`
		Profiles   []struct {
			Speed uint16 `json:"speed"`
		}
	}
	if e = json.Unmarshal(b, &native); e != nil || len(native.Profiles) != 3 || native.Reads != 395 || native.Bindings != 1784 || native.Writes != 774 || native.Components != 553 {
		t.Fatal("native starting file compatibility", e)
	}
	before, s := startingFixture(t)
	original := documentValues(mustDoc(t, before.Data))
	count := 24
	for _, profile := range native.Profiles {
		target, e := EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: profile.Speed, Delay: 30, EmergencyStarts: &count})
		if e != nil {
			t.Fatal(profile.Speed, e)
		}
		plan, e := PlanRestore(before, target)
		if e != nil {
			t.Fatal(e)
		}
		for _, w := range plan.Writes {
			if w.Record != 16 && w.Record != 213 && w.Record != 53 {
				t.Fatal("starting selection reset unrelated settings", w.Record)
			}
			s[w.Query], e = w.ApplyToRead(s[w.Query])
			if e != nil {
				t.Fatal(e)
			}
		}
		after := restoreReadback(t, s)
		settings, e := ReadChangeoverSetup(mustDoc(t, after.Data), after.Reads)
		if e != nil || settings.Speed != profile.Speed || settings.Emergency == nil || settings.Emergency.Allowed != count || !settings.Emergency.CanEdit {
			t.Fatal("starting setup readback", e, settings)
		}
		cmp, e := CompareRestoreConfigurations(after.Data, target, after.Reads)
		if e != nil || len(cmp.Differences) != 0 {
			t.Fatal("starting full readback", e, cmp)
		}
		values := documentValues(mustDoc(t, after.Data))
		for k, want := range original {
			if k != "Accensione-Cambio.GiriPerCambio" && k != "Accensione-Cambio.Prt0024" && k != "Generale.Ufficiale" && values[k] != want {
				t.Fatal("starting selection changed unrelated configuration", k)
			}
		}
		restore, e := PlanRestore(after, before.Data)
		if e != nil {
			t.Fatal(e)
		}
		for _, w := range restore.Writes {
			s[w.Query], e = w.ApplyToRead(s[w.Query])
			if e != nil {
				t.Fatal(e)
			}
		}
	}
}
func TestStartingAvailabilityInactiveInputsAndCustomNoOp(t *testing.T) {
	t.Parallel()
	before, s := startingFixture(t)
	for _, available := range []bool{false, true} {
		for _, value := range []byte{0, 1, 2, 128, 255} {
			if available {
				caps := make([]byte, 30)
				caps[8] = value
				s[Query{194, -1, -1, true}] = caps
			} else {
				delete(s, Query{194, -1, -1, true})
			}
			current := restoreReadback(t, s)
			setting, e := ReadEmergencyStartAllowance(mustDoc(t, current.Data), current.Reads)
			if e != nil || setting.CanEdit != (available && value&1 != 0) {
				t.Fatal("emergency capability gate", available, value, e, setting)
			}
		}
	}
	for _, n := range []int{-1, 256} {
		if _, e := EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: 1600, Delay: 30, EmergencyStarts: &n}); e == nil {
			t.Fatal("invalid allowance accepted", n)
		}
	}
	for _, edit := range []ChangeoverEdit{{Speed: 0, Delay: 31}, {Speed: 0, Delay: 30, Temperature: ptrInt(70)}} {
		if _, e := EditChangeoverSetup(before.Data, edit); e == nil {
			t.Fatal("inactive changeover value edited", edit)
		}
	}
	custom := mutateConfiguration(t, before.Data, "Accensione-Cambio", "GiriPerCambio", "65535")
	custom = mutateConfiguration(t, custom, "Accensione-Cambio", "RitardoMinimoCambio", "255")
	n := 23
	target, e := EditChangeoverSetup(custom, ChangeoverEdit{Speed: 65535, Delay: 255, EmergencyStarts: &n})
	if e != nil {
		t.Fatal("custom inactive values prevent independent allowance edit", e)
	}
	v := documentValues(mustDoc(t, target))
	if v["Accensione-Cambio.GiriPerCambio"] != "65535" || v["Accensione-Cambio.RitardoMinimoCambio"] != "255" || v["Accensione-Cambio.Prt0024"] != strconv.Itoa(n) {
		t.Fatal("custom values were normalized")
	}
	for _, q := range []Query{{213, -1, -1, false}, {194, -1, -1, true}} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Query == q {
				reads[i].Data = []byte{}
			}
		}
		if _, e := ReadEmergencyStartAllowance(mustDoc(t, before.Data), reads); e == nil {
			t.Fatal("malformed allowance/capability accepted", q)
		}
	}
}
