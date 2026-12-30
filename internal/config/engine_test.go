package config

import (
	"bytes"
	"fmt"
	"testing"
)

func engineFixture(t *testing.T) Readback {
	_, source := restoreFixture(t)
	source[Query{20, -1, -1, false}] = []byte{193}
	source[Query{52, -1, -1, false}] = []byte{5}
	source[Query{13, 0, -1, true}] = []byte{0, 1, 2, 182, 4, 5, 6, 182}
	source[Query{13, 1, -1, true}] = []byte{1, 2, 12, 0, 16, 32, 192, 0}
	return restoreReadback(t, source)
}
func TestEngineRPMEncodingAndPreservedFlag(t *testing.T) {
	t.Parallel()
	before := engineFixture(t)
	for _, count := range []int{3, 4, 5, 6, 8} {
		for _, input := range []string{"single_coil", "dual_coil", "tachometer", "tachometer_4"} {
			for _, weak := range []bool{false, true} {
				desired := EngineSetup{count, input, weak}
				data, e := EditEngineSetup(before.Data, desired)
				if e != nil {
					t.Fatal(e)
				}
				doc, _ := OpenDocument(data)
				actual, e := ReadEngineSetup(doc, nil)
				if e != nil {
					t.Fatal(e)
				}
				// Native refresh cannot distinguish these two equivalent encodings.
				if input == "tachometer_4" && count == 4 {
					desired.RPMInput = "tachometer"
				}
				if actual != desired {
					t.Fatalf("roundtrip %+v != %+v", actual, desired)
				}
				v := documentValues(doc)
				core := map[string]int{"single_coil": 1, "dual_coil": 2, "tachometer": count, "tachometer_4": 4}[input]
				raw := 128 | core
				if weak {
					raw |= 64
				}
				if v["Accensione-Cambio.NumeroCilindri"] != fmt.Sprint(raw) {
					t.Fatal("separate RPM flag lost")
				}
			}
		}
	}
}
func TestEngineCylinderEditResetsSequenceAndPreservesOtherSettings(t *testing.T) {
	t.Parallel()
	before := engineFixture(t)
	// Tachometer tracks count; start with six cylinders, then select four.
	_, source := restoreFixture(t)
	for _, r := range before.Reads {
		if r.Available {
			source[Query{r.Record, r.Row, r.Column, r.Vector}] = append([]byte(nil), r.Data...)
		}
	}
	source[Query{20, -1, -1, false}] = []byte{198}
	before = restoreReadback(t, source)
	target, e := EditEngineSetup(before.Data, EngineSetup{4, "tachometer", true})
	if e != nil {
		t.Fatal(e)
	}
	doc, _ := OpenDocument(target)
	v := documentValues(doc)
	if v["Accensione-Cambio.NumeroCilindri"] != "196" || v["Arricchimento.TipoIniezione"] != "3" {
		t.Fatal("count/RPM dependency missing")
	}
	for col, mask := range []int{1, 2, 4, 8, 0, 0, 0, 0} {
		slot := col
		if mask == 0 {
			slot = 182
		}
		if v[fmt.Sprintf("Sez0001.Prt00000_%d", col)] != fmt.Sprint(slot) || v[fmt.Sprintf("Sez0001.Prt00001_%d", col)] != fmt.Sprint(mask) {
			t.Fatal("native sequence reset mismatch", col)
		}
	}
	old, _ := OpenDocument(before.Data)
	for key, value := range documentValues(old) {
		if key == "Accensione-Cambio.NumeroCilindri" || key == "Arricchimento.TipoIniezione" || key == "Generale.Ufficiale" {
			continue
		}
		if len(key) >= 8 && key[:8] == "Sez0001." {
			continue
		}
		if v[key] != value {
			t.Fatal("unrelated setting changed", key)
		}
	}
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	seen := map[uint16]bool{}
	for _, w := range plan.Writes {
		seen[w.Record] = true
		if w.Record != 13 && w.Record != 20 && w.Record != 52 {
			t.Fatal("unexpected record", w.Record)
		}
	}
	for _, r := range []uint16{13, 20, 52} {
		if !seen[r] {
			t.Fatal("missing dependent write", r)
		}
	}
}
func TestEngineUnchangedDoesNotResetCustomSequence(t *testing.T) {
	t.Parallel()
	before := engineFixture(t)
	before.Data = mutateConfiguration(t, before.Data, "Sez0001", "Prt00000_0", "7")
	target, e := EditEngineSetup(before.Data, EngineSetup{6, "single_coil", true})
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(before.Data, target) {
		t.Fatal("unchanged edit altered document")
	}
	target, e = EditEngineSetup(before.Data, EngineSetup{6, "dual_coil", false})
	if e != nil {
		t.Fatal(e)
	}
	doc, _ := OpenDocument(target)
	if documentValues(doc)["Sez0001.Prt00000_0"] != "7" {
		t.Fatal("RPM edit reset sequence")
	}
}
func TestEngineRejectsUnsupportedAndUnavailable(t *testing.T) {
	t.Parallel()
	before := engineFixture(t)
	for _, desired := range []EngineSetup{{7, "single_coil", false}, {6, "unknown", false}, {0, "", false}} {
		if _, e := EditEngineSetup(before.Data, desired); e == nil {
			t.Fatal("invalid request accepted")
		}
	}
	for _, entry := range [][3]string{{"Arricchimento", "TipoIniezione", "35"}, {"Accensione-Cambio", "NumeroCilindri", "0"}, {"Generale", "Flag1", "9408"}} {
		data := mutateConfiguration(t, before.Data, entry[0], entry[1], entry[2])
		if _, e := EditEngineSetup(data, EngineSetup{6, "single_coil", true}); e == nil {
			t.Fatal("unsupported encoding accepted", entry)
		}
	}
	doc, _ := OpenDocument(before.Data)
	for _, record := range []uint16{3, 13, 20, 52, 53} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Record == record {
				reads[i].Available = false
			}
		}
		if _, e := ReadEngineSetup(doc, reads); e == nil {
			t.Fatal("unavailable reads exposed as editable", record)
		}
	}
}

func TestEngineMutationClearsManufacturerFlag(t *testing.T) {
	t.Parallel()
	before := engineFixture(t)
	before.Data = mutateConfiguration(t, before.Data, "Generale", "Ufficiale", "1")
	target, e := EditEngineSetup(before.Data, EngineSetup{6, "dual_coil", true})
	if e != nil {
		t.Fatal(e)
	}
	doc, _ := OpenDocument(target)
	if documentValues(doc)["Generale.Ufficiale"] != "0" {
		t.Fatal("manufacturer flag retained after edit")
	}
}
