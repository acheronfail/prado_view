package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func petrolFixture(t *testing.T) (Readback, restoreFixtureSource) {
	t.Helper()
	_, s := restoreFixture(t)
	s[Query{21, -1, -1, false}] = []byte{2}
	for q, values := range map[Query][]uint16{Query{160, -1, -1, true}: {111, 222, 333, 444}, Query{161, -1, -1, true}: {555, 666}, Query{100, -1, -1, false}: {777}} {
		b := make([]byte, len(values)*2)
		for i, n := range values {
			binary.LittleEndian.PutUint16(b[2*i:], n)
		}
		s[q] = b
	}
	return restoreReadback(t, s), s
}
func TestPetrolOperationModesMatchNativeResetsAndReadback(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/petrol_modes_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var native struct {
		Cases   [][]any     `json:"mode_cases"`
		Timings [][]float64 `json:"timing_cases"`
	}
	if e = json.Unmarshal(b, &native); e != nil || len(native.Cases) != 6 || len(native.Timings) != 3001 {
		t.Fatal("native mode evidence", e)
	}
	for _, c := range native.Cases {
		before, s := petrolFixture(t)
		settings, e := ReadPetrolOperation(mustDoc(t, before.Data), before.Reads)
		if e != nil {
			t.Fatal(e)
		}
		mode := int(c[3].(float64))
		var edit PetrolOperationEdit
		if c[2] == "idle" {
			value := []string{"gas", "return", "petrol"}[mode]
			if value == settings.IdleMode {
				continue
			}
			edit.IdleMode = &value
		} else {
			value := []string{"gas", "petrol", "contribution"}[mode]
			if value == settings.HighMode {
				continue
			}
			edit.HighMode = &value
		}
		target, e := EditPetrolOperation(before.Data, edit)
		if e != nil {
			t.Fatal(e)
		}
		plan, e := PlanRestore(before, target)
		if e != nil {
			t.Fatal(c, e)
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
			t.Fatal("complete mode readback", e, cmp)
		}
		actual := []uint16{}
		for _, q := range []Query{{160, -1, -1, true}, {161, -1, -1, true}, {100, -1, -1, false}} {
			for i := 0; i < len(s[q]); i += 2 {
				actual = append(actual, binary.LittleEndian.Uint16(s[q][i:]))
			}
		}
		for i, want := range c[5].([]any) {
			if actual[i] != uint16(want.(float64)) {
				t.Fatal("dependent reset differs from native", c[2], mode, i, actual)
			}
		}
		if binary.LittleEndian.Uint16(s[Query{3, -1, -1, true}][2:]) != uint16(c[4].(float64)) {
			t.Fatal("mode bits differ from native")
		}
	}
	for _, row := range native.Timings {
		if extraTicks(row[0]/100) != uint16(row[1]) {
			t.Fatal("native petrol timing quantization", row)
		}
	}
}
func TestPetrolOperationNativeCapabilitiesAndNoOpPreservation(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/petrol_controls_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var native struct {
		Cases   [][]any `json:"capabilities"`
		Minimum uint16  `json:"high_gas_minimum_time_word"`
	}
	if e = json.Unmarshal(b, &native); e != nil || len(native.Cases) != 40 || native.Minimum != 11522 {
		t.Fatal("capability evidence", e)
	}
	before, s := petrolFixture(t)
	for _, c := range native.Cases {
		s[Query{21, -1, -1, false}] = []byte{byte(c[0].(float64))}
		if !c[1].(bool) {
			delete(s, Query{194, -1, -1, true})
		} else {
			caps := make([]byte, 30)
			caps[16] = byte(c[2].(float64))
			s[Query{194, -1, -1, true}] = caps
		}
		current := restoreReadback(t, s)
		settings, e := ReadPetrolOperation(mustDoc(t, current.Data), current.Reads)
		if e != nil || settings.CanIdle != c[3].(bool) || settings.CanHigh != c[3].(bool) || settings.CanContribute != c[4].(bool) {
			t.Fatal("native capability mismatch", c, e, settings)
		}
	}
	settings, e := ReadPetrolOperation(mustDoc(t, before.Data), nil)
	if e != nil {
		t.Fatal(e)
	}
	unchanged, e := EditPetrolOperation(before.Data, PetrolOperationEdit{IdleMode: &settings.IdleMode, HighMode: &settings.HighMode, Contribution: &settings.Contribution.Milliseconds, Threshold: &settings.Threshold.Milliseconds})
	if e != nil || !bytes.Equal(unchanged, before.Data) {
		t.Fatal("opening/saving normalizes custom values", e)
	}
	for _, q := range []Query{{3, -1, -1, true}, {160, -1, -1, true}, {161, -1, -1, true}, {100, -1, -1, false}} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Query == q {
				reads[i].Data = bytes.Clone(reads[i].Data)
				reads[i].Data[0] ^= 1
			}
		}
		if _, e := ReadPetrolOperation(mustDoc(t, before.Data), reads); e == nil {
			t.Fatal("stale petrol settings accepted", q)
		}
	}
}
func TestPetrolOperationCapabilityGatesRestoreAndInputValidation(t *testing.T) {
	t.Parallel()
	before, s := petrolFixture(t)
	petrol := "petrol"
	target, e := EditPetrolOperation(before.Data, PetrolOperationEdit{IdleMode: &petrol, HighMode: &petrol})
	if e != nil {
		t.Fatal(e)
	}
	delete(s, Query{21, -1, -1, false})
	delete(s, Query{194, -1, -1, true})
	unknown := restoreReadback(t, s)
	if _, e := PlanRestore(unknown, target); e == nil {
		t.Fatal("mode flag changes accepted without fresh capability evidence")
	}
	zero, large, fraction := 0, 9001, 1.005
	invalid := "other"
	gas := "gas"
	badtime := .49
	for _, edit := range []PetrolOperationEdit{{}, {IdleMode: &invalid}, {HighMode: &invalid}, {HighRPM: &zero}, {UpperRPM: &large}, {Threshold: &fraction}, {Contribution: &badtime}, {IdleMode: &gas, IdleRPM: &large}} {
		if _, e := EditPetrolOperation(before.Data, edit); e == nil {
			t.Fatal("invalid/inactive petrol edit accepted", edit)
		}
	}
}

func TestPetrolOperationNativeGasClassificationBoundary(t *testing.T) {
	t.Parallel()
	before, _ := petrolFixture(t)
	data := mutateConfiguration(t, before.Data, "Generale", "Flag2", "9")
	for _, rpm := range []int{8499, 8500, 9000} {
		for _, raw := range []int{0, 11520, 11521, 11522, 11523, 11719, 65535} {
			candidate := mutateConfiguration(t, data, "Sez0004", "Prt00001", strconv.Itoa(rpm))
			candidate = mutateConfiguration(t, candidate, "Sez0004", "Prt00013", strconv.Itoa(raw))
			settings, e := ReadPetrolOperation(mustDoc(t, candidate), nil)
			if e != nil || (settings.HighMode == "gas") != (rpm >= 8500 && raw >= 11522) {
				t.Fatal("native gas-mode boundary", rpm, raw, e, settings.HighMode)
			}
		}
	}
}
