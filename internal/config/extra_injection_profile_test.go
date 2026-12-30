package config

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"
)

func TestExtraInjectionProfilesMatchNativeCoreAndComponents(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/extra_injection_profile_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var evidence struct {
		SHA      string `json:"exe_sha256"`
		Reads    int    `json:"read_descriptors"`
		Bindings int    `json:"file_bindings"`
		Writes   int    `json:"write_calls"`
		Entries  int    `json:"component_entries"`
		Profiles []struct {
			F1      uint64 `json:"flag1"`
			F2      uint64 `json:"flag2"`
			Enabled bool   `json:"sensitivity_enabled"`
		}
	}
	if e = json.Unmarshal(b, &evidence); e != nil || evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(evidence.Profiles) != 12 || evidence.Reads != 395 || evidence.Bindings != 1784 || evidence.Writes != 774 || evidence.Entries != 553 {
		t.Fatal("native profile evidence", e)
	}
	seen := map[[2]uint64]bool{}
	for _, p := range evidence.Profiles {
		key := [2]uint64{p.F1, p.F2}
		if seen[key] || !ordinaryFlag1(p.F1) || !ordinaryFlag2(p.F2) || p.Enabled != (p.F1&extraInjectionDisabledMask == 0) {
			t.Fatal("native profile rejected or misclassified", p)
		}
		seen[key] = true
		for _, fuel := range []uint64{0, 0x800, 0x1000, 0x1800} {
			if !ordinaryFlag1(p.F1 | fuel) {
				t.Fatal("fuel state lost")
			}
		}
		for _, unknown := range []uint64{1, 4, 0x8000, 0x4000, 0x10000} {
			if ordinaryFlag1(p.F1 | unknown) {
				t.Fatal("unproven bit accepted", p, unknown)
			}
		}
	}
}

func TestCompleteConfigurationReadsSensitivityDisabledAllSensors(t *testing.T) {
	t.Parallel()
	_, source := restoreFixture(t)
	source[Query{241, 11, -1, false}] = []byte{88, 0}
	source[Query{158, -1, -1, true}] = []byte{250, 251, 252, 253, 254, 255, 0, 1, 2, 3, 4, 5}
	for _, f1 := range []uint16{9344, 1152, 1168} {
		for _, f2 := range []byte{137, 129} {
			for reducer := byte(0); reducer < 7; reducer++ {
				for gas := byte(0); gas < 3; gas++ {
					source[Query{134, -1, -1, false}] = []byte{reducer | gas<<5, 0}
					source[Query{3, -1, -1, true}] = []byte{byte(f1), byte(f1 >> 8), f2, 0}
					old, e := ReadDocument(context.Background(), NewReader(source, 0), "0038340b", "same.ml8")
					if e != nil {
						t.Fatal(e)
					}
					off := f1 | 512
					source[Query{3, -1, -1, true}] = []byte{byte(off), byte(off >> 8), f2, 0}
					after, e := ReadDocument(context.Background(), NewReader(source, 0), "0038340b", "same.ml8")
					if e != nil {
						t.Fatal(f1, f2, reducer, gas, e)
					}
					beforeValues, afterValues := documentValues(old), documentValues(after)
					if len(beforeValues) != len(afterValues) {
						t.Fatal("field layout changed")
					}
					for k, want := range beforeValues {
						if k == "Generale.Flag1" {
							n, e := strconv.Atoi(want)
							if e != nil || afterValues[k] != strconv.Itoa(n|512) {
								t.Fatal("disable flag lost")
							}
						} else if afterValues[k] != want {
							t.Fatal("disable flag changed another setting", f1, f2, reducer, gas, k)
						}
					}
				}
			}
		}
	}
}

func TestExtraInjectionFlagRestoreReviewAndPreservation(t *testing.T) {
	t.Parallel()
	calibration := []int{100, 500, 100, 500, 35, 826}
	for _, base := range []uint16{9344, 1152, 1168} {
		for _, f2 := range []byte{137, 129} {
			for _, extra := range []uint16{0, 512} {
				f1 := base | extra | 0x1800
				before, source := mapPresenceFixture(t, f1, f2, calibration)
				target := mutateConfiguration(t, before.Data, "Generale", "Flag1", strconv.Itoa(int((base|extra)^512))) // File fuel bits are not commands.
				plan, e := PlanRestore(before, target)
				if e != nil || len(plan.Writes) != 1 || plan.Writes[0].Record != 3 {
					t.Fatal("filter-state restore blocked", f1, f2, e, plan.Writes)
				}
				w := plan.Writes[0]
				if binary.LittleEndian.Uint16(w.Data) != f1^512 || w.Data[2] != f2 || w.Data[3] != 0 {
					t.Fatal("flag or sibling bits changed", w.Data)
				}
				if len(plan.Comparison.Differences) != 1 || plan.Comparison.Differences[0].Label != "Extra-injection sensitivity" || plan.Comparison.Differences[0].Before == plan.Comparison.Differences[0].After {
					t.Fatal("filter review was labelled as MAP", plan.Comparison.Differences)
				}
				source[w.Query], e = w.ApplyToRead(source[w.Query])
				if e != nil {
					t.Fatal(e)
				}
				after := restoreReadback(t, source)
				cmp, e := CompareRestoreConfigurations(after.Data, target, after.Reads)
				if e != nil || len(cmp.Differences) != 0 {
					t.Fatal("full readback", e, cmp)
				}
				// MAP edits retain the independent sensitivity state. A combined file load
				// still requires the existing canonical target calibration checks.
				mapped, e := EditMAPPresence(before.Data, base == 1152)
				if e != nil {
					t.Fatal(e)
				}
				values := documentValues(mustDoc(t, mapped))
				n, _ := strconv.Atoi(values["Generale.Flag1"])
				combined := mutateConfiguration(t, mapped, "Generale", "Flag1", strconv.Itoa(n^512))
				joined, e := PlanRestore(before, combined)
				if e != nil || len(joined.Writes) != 1 || joined.Comparison.Differences[0].Label != "MAP / extra-injection sensitivity" {
					t.Fatal("combined MAP/filter review", e, joined.Comparison)
				}
				// Preset resets keep their separate native profile gate.
				setup, e := ReadInjectorSetup(mustDoc(t, target), nil)
				if e == nil && ((base|extra)^512)&512 != 0 && len(setup.Options) != 0 {
					t.Fatal("read support enabled unproven injector resets")
				}
			}
		}
	}
	before, _ := mapPresenceFixture(t, 9344, 137, calibration)
	target := mutateConfiguration(t, before.Data, "Generale", "Flag1", fmt.Sprint(9344|512))
	for _, data := range [][]byte{nil, {0x80, 0x24, 0x89}, {0x80, 0x26, 0x89, 0}} {
		current := before
		current.Reads = append([]ReadResult(nil), before.Reads...)
		for i := range current.Reads {
			if current.Reads[i].Query == (Query{3, -1, -1, true}) {
				current.Reads[i].Data = bytes.Clone(data)
				current.Reads[i].Available = data != nil
			}
		}
		if _, e := PlanRestore(current, target); e == nil {
			t.Fatal("stale or unavailable flag evidence accepted")
		}
	}
}
