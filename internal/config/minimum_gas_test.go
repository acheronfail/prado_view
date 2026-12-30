package config

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func minimumGasFixture(t *testing.T) (Readback, restoreFixtureSource) {
	_, source := petrolFixture(t)
	source[Query{192, -1, -1, true}] = []byte{0x4f, 0x30, 0xab, 0xcd}
	caps := make([]byte, 30)
	caps[8] = 2
	source[Query{194, -1, -1, true}] = caps
	return restoreReadback(t, source), source
}
func TestMinimumGasFallbackPreservesSiblingFlagsAndReturnsBackup(t *testing.T) {
	t.Parallel()
	before, source := minimumGasFixture(t)
	on := true
	target, e := EditPetrolOperation(before.Data, PetrolOperationEdit{MinimumGas: &on})
	if e != nil {
		t.Fatal(e)
	}
	cmp, e := CompareRestoreConfigurations(before.Data, target, before.Reads)
	if e != nil || !cmp.CanRestore {
		t.Fatal(cmp, e)
	}
	found := false
	for _, d := range cmp.Differences {
		if d.Label == "Temporary petrol at minimum gas time" {
			found = d.Before == "Off" && d.After == "On"
		}
	}
	if !found {
		t.Fatal("missing named review")
	}
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	for _, w := range plan.Writes {
		if w.Record != 192 && w.Record != 53 {
			t.Fatal("unrelated write", w)
		}
		source[w.Query], e = w.ApplyToRead(source[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	raw := source[Query{192, -1, -1, true}]
	if !bytes.Equal(raw, []byte{0x4f, 0xb0, 0xab, 0xcd}) {
		t.Fatal("sibling flags changed", raw)
	}
	after := restoreReadback(t, source)
	settings, e := ReadMinimumGasFallback(mustDoc(t, after.Data), after.Reads)
	if e != nil || !settings.Enabled || !settings.CanEdit {
		t.Fatal(settings, e)
	}
	same, e := EditPetrolOperation(after.Data, PetrolOperationEdit{MinimumGas: &on})
	if e != nil || !bytes.Equal(same, after.Data) {
		t.Fatal("no-op changed", e)
	}
	back, e := PlanRestore(after, before.Data)
	if e != nil {
		t.Fatal(e)
	}
	for _, w := range back.Writes {
		source[w.Query], e = w.ApplyToRead(source[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	returned := restoreReadback(t, source)
	cmp, e = CompareConfigurations(returned.Data, before.Data)
	if e != nil || len(cmp.Differences) > 0 {
		t.Fatal("original not restored", cmp, e)
	}
}
func TestMinimumGasFallbackRequiresFreshCapabilityAndFlags(t *testing.T) {
	t.Parallel()
	before, _ := minimumGasFixture(t)
	on := true
	target, e := EditPetrolOperation(before.Data, PetrolOperationEdit{MinimumGas: &on})
	if e != nil {
		t.Fatal(e)
	}
	for _, q := range []Query{{3, -1, -1, true}, {192, -1, -1, true}, {194, -1, -1, true}} {
		for _, mode := range []string{"missing", "short", "changed"} {
			reads := append([]ReadResult{}, before.Reads...)
			for i := range reads {
				if reads[i].Query == q {
					reads[i].Data = bytes.Clone(reads[i].Data)
					switch mode {
					case "missing":
						reads[i].Available = false
					case "short":
						reads[i].Data = reads[i].Data[:1]
					case "changed":
						if q.Record == 194 {
							reads[i].Data[8] &^= 2
						} else {
							reads[i].Data[0] ^= 1
						}
					}
				}
			}
			cmp, e := CompareRestoreConfigurations(before.Data, target, reads)
			if e != nil || cmp.CanRestore || cmp.Blocked == 0 {
				t.Fatal("uncorroborated fallback load", q, mode, cmp, e)
			}
		}
	}
	doc := mustDoc(t, before.Data) // Advance sequence is a coupled unsupported profile, never a standalone switch.
	for i := range doc {
		if doc[i].Name == "Generale" {
			for j := range doc[i].Entries {
				if doc[i].Entries[j].Key == "Flag1" {
					doc[i].Entries[j].Value = "9376"
				}
			}
		}
	}
	if _, e := ReadMinimumGasFallback(doc, nil); e == nil {
		t.Fatal("advance-sequence profile admitted")
	}
}
func TestMinimumGasFallbackNativeRoutingAndCapturedEligibility(t *testing.T) {
	t.Parallel()
	data, e := os.ReadFile("../../research/minimum_gas_sequence_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	// Projection contains Boolean states; inspect without coercing them to numbers.
	var raw struct {
		SHA        string `json:"exe_sha256"`
		Mask       int    `json:"advance_sequence_flag1_mask"`
		Projection [][]json.RawMessage
	}
	if e = json.Unmarshal(data, &raw); e != nil || raw.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || raw.Mask != 32 || len(raw.Projection) != 16 {
		t.Fatal("sequence proof", e)
	}
	for _, r := range raw.Projection {
		var f1 uint16
		var checked bool
		if len(r) != 3 {
			t.Fatal("invalid native projection shape")
		}
		if e := json.Unmarshal(r[0], &f1); e != nil {
			t.Fatal(e)
		}
		if e := json.Unmarshal(r[2], &checked); e != nil {
			t.Fatal(e)
		}
		if (f1&32 != 0) != checked {
			t.Fatal("sequence gate mapping")
		}
	}
	data, e = os.ReadFile("../../research/minimum_gas_capture_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var capture struct {
		States struct {
			Advertised bool `json:"minimum_gas_fallback_advertised"`
			Advance    bool `json:"advance_sequence_enabled"`
		}
	}
	if e = json.Unmarshal(data, &capture); e != nil || !capture.States.Advertised || capture.States.Advance {
		t.Fatal("fitted fallback eligibility", e)
	}
}

func TestMinimumGasFallbackCompleteNativeLayoutEvidence(t *testing.T) {
	t.Parallel()
	read := func(name string) map[string]json.RawMessage {
		t.Helper()
		data, e := os.ReadFile("../../research/" + name)
		if e != nil {
			t.Fatal(e)
		}
		var report map[string]json.RawMessage
		if e = json.Unmarshal(data, &report); e != nil {
			t.Fatal(e)
		}
		return report
	}
	core, previous := read("minimum_gas_profile_evidence.json"), read("partial_petrol_profile_evidence.json")
	for _, key := range []string{"exe_sha256", "read_descriptors_sha256", "file_bindings_sha256", "write_layouts_sha256", "read_descriptors", "file_bindings", "write_calls"} {
		if !bytes.Equal(core[key], previous[key]) {
			t.Fatal("native core layout changed", key)
		}
	}
	var profiles []struct {
		Flag1, Flag2 int
		Enabled      bool `json:"minimum_gas_fallback"`
	}
	if e := json.Unmarshal(core["profiles"], &profiles); e != nil || len(profiles) != 768 {
		t.Fatal("incomplete core profile audit", e)
	}
	seen := map[[3]int]bool{}
	for _, p := range profiles {
		enabled := 0
		if p.Enabled {
			enabled = 1
		}
		key := [3]int{p.Flag1, p.Flag2, enabled}
		if seen[key] {
			t.Fatal("duplicate core profile")
		}
		seen[key] = true
	}
	components, oldComponents := read("minimum_gas_component_evidence.json"), read("partial_petrol_component_evidence.json")
	for _, key := range []string{"binary_sha256", "component_entries", "entries_sha256", "observed_flag_word_reads"} {
		if !bytes.Equal(components[key], oldComponents[key]) {
			t.Fatal("native component layout changed", key)
		}
	}
	var contexts []json.RawMessage
	if e := json.Unmarshal(components["profiles"], &contexts); e != nil || len(contexts) != 768 {
		t.Fatal("incomplete component audit", e)
	}
}
