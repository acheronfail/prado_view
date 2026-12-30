package config

import (
	"bytes"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestCutoffPetrolMatchesNativeCountAndPlans(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../research/cutoff_petrol_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var native struct {
		SHA    string `json:"exe_sha256"`
		Cutoff struct {
			Record                 uint16
			Unit                   string
			Enabled, Disabled, Max int
			Label                  struct{ ID, Eng string } `json:"translated_label"`
		}
		Cases []struct {
			Flag2                     byte
			Record                    uint16
			Requested, Stored, Actual int
		}
	}
	if err = json.Unmarshal(data, &native); err != nil {
		t.Fatal(err)
	}
	if native.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(native.Cases) != 914 || native.Cutoff.Record != 106 || native.Cutoff.Unit != "injections" || native.Cutoff.Enabled != 1 || native.Cutoff.Disabled != 0 || native.Cutoff.Max != 255 || native.Cutoff.Label.Eng != "Injections for petrol switch-back" {
		t.Fatal("invalid native cutoff evidence")
	}
	baselines := map[byte]Readback{}
	sources := map[byte]restoreFixtureSource{}
	for _, flag := range []byte{137, 129} {
		_, source := transientFixture(t, flag)
		source[Query{106, -1, -1, false}] = []byte{0}
		baselines[flag] = restoreReadback(t, source)
		sources[flag] = source
	}
	cases := 0
	for _, sample := range native.Cases {
		if sample.Record != 106 {
			continue
		}
		cases++
		before := baselines[sample.Flag2]
		enabled := sample.Requested != 0
		edit := TransientEdit{CutoffEnabled: &enabled}
		if enabled {
			edit.CutoffInjections = &sample.Requested
		}
		target, err := EditTransientSetup(before.Data, edit)
		if err != nil {
			t.Fatal(sample, err)
		}
		doc, _ := OpenDocument(target)
		values := documentValues(doc)
		original, _ := OpenDocument(before.Data)
		if values["Emulazione.Prt0012"] != strconv.Itoa(sample.Stored) || sample.Actual != sample.Stored {
			t.Fatal("cutoff scale mismatch", sample)
		}
		for k, v := range documentValues(original) {
			if k != "Emulazione.Prt0012" && k != "Generale.Ufficiale" && values[k] != v {
				t.Fatal("unselected field changed", k)
			}
		}
		if !enabled {
			if !bytes.Equal(target, before.Data) {
				t.Fatal("disabled no-op changed file")
			}
			continue
		}
		if sample.Requested != 1 && sample.Requested != 127 && sample.Requested != 128 && sample.Requested != 255 {
			continue
		}
		plan, err := PlanRestore(before, target)
		if err != nil || len(plan.Writes) != 1 || plan.Writes[0].Record != 106 || len(plan.Writes[0].Data) != 1 || plan.Writes[0].Data[0] != byte(sample.Stored) {
			t.Fatal("wrong cutoff write", plan, err)
		}
		source := restoreFixtureSource{}
		for q, v := range sources[sample.Flag2] {
			source[q] = v
		}
		write := plan.Writes[0]
		source[write.Query], err = write.ApplyToRead(source[write.Query])
		if err != nil {
			t.Fatal(err)
		}
		actual := restoreReadback(t, source)
		comparison, err := CompareRestoreConfigurations(actual.Data, target, actual.Reads)
		if err != nil || len(comparison.Differences) != 0 {
			t.Fatal("cutoff readback", err)
		}
	}
	if cases != 512 {
		t.Fatal("native cutoff coverage changed", cases)
	}
}

func TestCutoffPetrolDefaultsGuardsAndAvailability(t *testing.T) {
	t.Parallel()
	_, source := transientFixture(t, 137)
	source[Query{106, -1, -1, false}] = []byte{0}
	before := restoreReadback(t, source)
	enabled := true
	target, err := EditTransientSetup(before.Data, TransientEdit{CutoffEnabled: &enabled})
	if err != nil {
		t.Fatal(err)
	}
	doc, _ := OpenDocument(target)
	setup, err := ReadTransientSetup(doc, nil)
	if err != nil || setup.CutoffPetrol == nil || *setup.CutoffPetrol != 1 {
		t.Fatal("native default must be one injection", err)
	}
	source[Query{106, -1, -1, false}] = []byte{200}
	custom := restoreReadback(t, source)
	same, err := EditTransientSetup(custom.Data, TransientEdit{CutoffEnabled: &enabled})
	if err != nil || !bytes.Equal(same, custom.Data) {
		t.Fatal("enabling an enabled setting reset its count", err)
	}
	enabled = false
	off, err := EditTransientSetup(custom.Data, TransientEdit{CutoffEnabled: &enabled})
	if err != nil {
		t.Fatal(err)
	}
	offDoc, _ := OpenDocument(off)
	offSetup, err := ReadTransientSetup(offDoc, nil)
	if err != nil || offSetup.CutoffPetrol == nil || *offSetup.CutoffPetrol != 0 {
		t.Fatal("disabled cutoff count was retained", err)
	}
	for _, n := range []int{-1, 0, 256} {
		enabled = true
		if _, err := EditTransientSetup(before.Data, TransientEdit{CutoffEnabled: &enabled, CutoffInjections: &n}); err == nil {
			t.Fatal("invalid cutoff count accepted", n)
		}
	}
	n := 6
	enabled = false
	if _, err := EditTransientSetup(before.Data, TransientEdit{CutoffEnabled: &enabled, CutoffInjections: &n}); err == nil {
		t.Fatal("disabled injection count accepted")
	}
	baselineDoc, _ := OpenDocument(before.Data)
	for _, data := range [][]byte{{1}, {0, 0}, {}} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Query == (Query{106, -1, -1, false}) {
				reads[i].Data = data
			}
		}
		if _, err := ReadTransientSetup(baselineDoc, reads); err == nil {
			t.Fatal("stale/malformed cutoff evidence accepted", data)
		}
	}
	reads := append([]ReadResult(nil), before.Reads...)
	for i := range reads {
		if reads[i].Query == (Query{106, -1, -1, false}) {
			reads[i].Available = false
		}
	}
	missing, err := ReadTransientSetup(baselineDoc, reads)
	if err != nil || missing.CutoffPetrol != nil || missing.Acceleration == nil || missing.IdleLeaning == nil {
		t.Fatal("unavailable cutoff inferred from file defaults or hid other controls", missing, err)
	}
	for i := range reads {
		if reads[i].Record == 116 || reads[i].Record == 180 {
			reads[i].Available = false
		}
		if reads[i].Record == 106 {
			reads[i].Available = true
		}
	}
	only, err := ReadTransientSetup(baselineDoc, reads)
	if err != nil || only.CutoffPetrol == nil || only.Acceleration != nil || only.IdleLeaning != nil {
		t.Fatal("independent cutoff availability lost", only, err)
	}
}
