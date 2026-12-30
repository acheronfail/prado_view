package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
)

func correctionMapFixture(t *testing.T) Readback {
	_, source := mapAxisFixture(t)
	for row := 0; row < 12; row++ {
		data := make([]byte, 6)
		for c := range data {
			data[c] = byte((row*6 + c) * 7)
		}
		source[Query{235, row, -1, true}] = data
	}
	// Odd sums distinguish native floor(pair average) from rounding.
	binary.LittleEndian.PutUint16(source[Query{61, -1, -1, true}][2:], 1001)
	return restoreReadback(t, source)
}
func TestCorrectionMapNativeDisplayAndCompleteSnapshot(t *testing.T) {
	t.Parallel()
	raw, e := os.ReadFile("../../research/correction_map_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var proof struct {
		SHA         string   `json:"exe_sha256"`
		GetterCases int      `json:"getter_cases"`
		Signed      [][2]int `json:"signed_readbacks"`
		RPM         []struct {
			Axis     []int
			Headings []int
		} `json:"rpm_cases"`
		Times [][2]float64 `json:"time_cases"`
	}
	if e = json.Unmarshal(raw, &proof); e != nil || proof.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || proof.GetterCases != 18432 || len(proof.Signed) != 256 || len(proof.RPM) != 3 || len(proof.Times) != 12 {
		t.Fatal("incomplete native display proof", e)
	}
	before := correctionMapFixture(t)
	grid, e := ReadCorrectionMap(mustDoc(t, before.Data), before.Reads)
	if e != nil || len(grid.Values) != 12 || len(grid.RPM) != 6 || grid.RPM[0] != 750 {
		t.Fatal(grid, e)
	}
	// Test actual exporter decoding of every signed byte, then the display reader.
	_, source := mapAxisFixture(t)
	for row := 0; row < 12; row++ {
		source[Query{235, row, -1, true}] = make([]byte, 6)
	}
	for offset := 0; offset < 256; offset += 72 {
		for row := 0; row < 12; row++ {
			for c := 0; c < 6; c++ {
				source[Query{235, row, -1, true}][c] = byte(offset + row*6 + c)
			}
		}
		snapshot := restoreReadback(t, source)
		got, e := ReadCorrectionMap(mustDoc(t, snapshot.Data), snapshot.Reads)
		if e != nil {
			t.Fatal(e)
		}
		for row := 0; row < 12; row++ {
			for c, n := range got.Values[row] {
				raw := int(source[Query{235, row, -1, true}][c])
				if n != proof.Signed[raw][1] {
					t.Fatal("native signed display mismatch", raw, n)
				}
			}
		}
	}
	for _, x := range proof.RPM {
		doc := mustDoc(t, before.Data)
		for i, n := range x.Axis {
			setCorrectionMapTestValue(doc, "RiferimentiGiriK", fmt.Sprintf("RifGiriK%d", i), fmt.Sprint(n))
		}
		got, e := ReadCorrectionMap(doc, nil)
		if e != nil {
			t.Fatal(e)
		}
		for c, n := range x.Headings {
			if got.RPM[c] != n {
				t.Fatal("native RPM heading mismatch", c, got.RPM, n)
			}
		}
	}
	for _, x := range proof.Times {
		doc := mustDoc(t, before.Data)
		setCorrectionMapTestValue(doc, "RiferimentiTempiK", "RifTempiK0", fmt.Sprint(int(x[0])))
		// Use one point at the end for larger times, keeping the axis increasing.
		for i := 1; i < 12; i++ {
			setCorrectionMapTestValue(doc, "RiferimentiTempiK", fmt.Sprintf("RifTempiK%d", i), fmt.Sprint(int(x[0])+i*100))
		}
		got, e := ReadCorrectionMap(doc, nil)
		if e != nil || math.Abs(got.PetrolMS[0]-x[1]) > 1e-10 {
			t.Fatal("native time heading mismatch", x, e)
		}
	}
}
func TestCorrectionMapRejectsIncompleteStaleAndUnsupportedEvidence(t *testing.T) {
	t.Parallel()
	before := correctionMapFixture(t)
	doc := mustDoc(t, before.Data)
	queries := []Query{{3, -1, -1, true}, {121, -1, -1, false}, {55, -1, -1, true}, {61, -1, -1, true}}
	for row := 0; row < 12; row++ {
		queries = append(queries, Query{235, row, -1, true})
	}
	for _, q := range queries {
		for _, bad := range []string{"missing", "short", "extra", "stale"} {
			reads := append([]ReadResult(nil), before.Reads...)
			for i := range reads {
				if reads[i].Query != q {
					continue
				}
				reads[i].Data = bytes.Clone(reads[i].Data)
				switch bad {
				case "missing":
					reads[i].Available = false
				case "short":
					reads[i].Data = reads[i].Data[:len(reads[i].Data)-1]
				case "extra":
					reads[i].Data = append(reads[i].Data, 0)
				case "stale":
					reads[i].Data[0] ^= 1
				}
			}
			if _, e := ReadCorrectionMap(doc, reads); e == nil {
				t.Fatal("invalid live evidence appeared", q, bad)
			}
		}
	}
	for _, x := range []struct{ s, k, v string }{{"Sez0005", "Prt00030_0", "128"}, {"Sez0005", "Prt000311_5", "-129"}, {"Sez0005", "Prt00031_1", ""}, {"Generale", "Centralina", "OTHER"}, {"MappaCoefficientiK", "NumeroColonne", "6"}, {"RiferimentiGiriK", "RifGiriK1", "500"}, {"RiferimentiTempiK", "RifTempiK1", "1000"}} {
		doc := mustDoc(t, before.Data)
		setCorrectionMapTestValue(doc, x.s, x.k, x.v)
		if _, e := ReadCorrectionMap(doc, nil); e == nil {
			t.Fatal("invalid saved map appeared", x)
		}
	}
}

func setCorrectionMapTestValue(doc Document, section, key, value string) {
	for i := range doc {
		if doc[i].Name == section {
			for j := range doc[i].Entries {
				if doc[i].Entries[j].Key == key {
					doc[i].Entries[j].Value = value
					return
				}
			}
		}
	}
	panic("fixture field missing: " + section + "." + key)
}

func TestCorrectionMapStagedAssignmentsPreserveCustomSiblingsAndBackupDomain(t *testing.T) {
	t.Parallel()
	before := correctionMapFixture(t)
	values := CorrectionMapValues{"0:0": -50, "5:3": 17, "11:5": 50}
	target, e := EditCorrectionMap(before.Data, values)
	if e != nil {
		t.Fatal(e)
	}
	av, bv := documentValues(mustDoc(t, before.Data)), documentValues(mustDoc(t, target))
	for key, a := range av {
		if key == "Sez0005.Prt00030_0" || key == "Sez0005.Prt00035_3" || key == "Sez0005.Prt000311_5" || key == "Generale.Ufficiale" {
			continue
		}
		if a != bv[key] {
			t.Fatal("changed sibling or metadata", key)
		}
	}
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	if len(plan.Writes) != 3 {
		t.Fatal("expected three changed row writes", plan.Writes)
	}
	for _, w := range plan.Writes {
		if w.Record != 235 || len(w.Data) != 6 || w.Row != 0 && w.Row != 5 && w.Row != 11 {
			t.Fatal("wrong correction write", w)
		}
		for c, n := range w.Data {
			if (w.Row == 0 && c == 0) || (w.Row == 5 && c == 3) || (w.Row == 11 && c == 5) {
				continue
			}
			if n != byte(int8(mustCorrectionMap(t, before).Values[w.Row][c])) {
				t.Fatal("row sibling changed")
			}
		}
	}
	grid := mustCorrectionMap(t, before)
	unchanged, e := EditCorrectionMap(before.Data, CorrectionMapValues{"3:0": grid.Values[3][0]})
	if e != nil || !bytes.Equal(before.Data, unchanged) {
		t.Fatal("raw custom no-op lost", e)
	}
	// Whole-file restore must retain the original full signed-byte domain,
	// independently of the interactive editor's standard-role limits.
	after := Readback{Data: target, Reads: append([]ReadResult(nil), before.Reads...)}
	for i := range after.Reads {
		if after.Reads[i].Record == 235 {
			after.Reads[i].Data = bytes.Clone(after.Reads[i].Data)
			for id, n := range values {
				if id == fmt.Sprintf("%d:%d", after.Reads[i].Row, 0) {
					after.Reads[i].Data[0] = byte(int8(n))
				}
				for c := 1; c < 6; c++ {
					if id == fmt.Sprintf("%d:%d", after.Reads[i].Row, c) {
						after.Reads[i].Data[c] = byte(int8(n))
					}
				}
			}
		}
	}
	if _, e := PlanRestore(after, before.Data); e != nil {
		t.Fatal("original custom bytes cannot be restored", e)
	}
	for _, v := range []CorrectionMapValues{nil, {"12:0": 1}, {"0:6": 1}, {"00:0": 1}, {"0:0": 51}, {"0:0": -51}} {
		if _, e := EditCorrectionMap(before.Data, v); e == nil {
			t.Fatal("invalid cell accepted", v)
		}
	}
	for _, raw := range []string{`null`, `{"0:0":null}`, `{"0:0":1.5}`, `{"0:0":"1"}`} {
		var v CorrectionMapValues
		e := json.Unmarshal([]byte(raw), &v)
		if e == nil {
			_, e = EditCorrectionMap(before.Data, v)
		}
		if e == nil {
			t.Fatal("invalid JSON assignment accepted", raw)
		}
	}
}
func mustCorrectionMap(t *testing.T, b Readback) CorrectionMap {
	t.Helper()
	m, e := ReadCorrectionMap(mustDoc(t, b.Data), nil)
	if e != nil {
		t.Fatal(e)
	}
	return m
}
func TestCorrectionMapLoadRequiresWholePositiveEvidence(t *testing.T) {
	t.Parallel()
	before := correctionMapFixture(t)
	target, e := EditCorrectionMap(before.Data, CorrectionMapValues{"0:0": 17})
	if e != nil {
		t.Fatal(e)
	}
	queries := []Query{{3, -1, -1, true}, {121, -1, -1, false}, {55, -1, -1, true}, {61, -1, -1, true}}
	for row := 0; row < 12; row++ {
		queries = append(queries, Query{235, row, -1, true})
	}
	for _, q := range queries {
		for _, bad := range []string{"missing", "short", "extra", "stale"} {
			current := Readback{Data: before.Data, Reads: append([]ReadResult(nil), before.Reads...)}
			for i := range current.Reads {
				r := &current.Reads[i]
				if r.Query != q {
					continue
				}
				r.Data = bytes.Clone(r.Data)
				switch bad {
				case "missing":
					r.Available = false
				case "short":
					r.Data = r.Data[:len(r.Data)-1]
				case "extra":
					r.Data = append(r.Data, 0)
				case "stale":
					r.Data[0] ^= 1
				}
			}
			if _, e := PlanRestore(current, target); e == nil {
				t.Fatal("invalid live evidence allowed a load", q, bad)
			}
		}
	}
}

func TestCorrectionMapCompleteBackupRetainsUnusualAxes(t *testing.T) {
	t.Parallel()
	_, source := mapAxisFixture(t)
	for row := 0; row < 12; row++ {
		source[Query{235, row, -1, true}] = []byte{128, 129, 255, 0, 1, 127}
	}
	// A stored axis need not satisfy an interactive display/editor constraint.
	source[Query{61, -1, -1, true}] = make([]byte, 24)
	before := restoreReadback(t, source)
	if _, e := ReadCorrectionMap(mustDoc(t, before.Data), before.Reads); e == nil {
		t.Fatal("unsorted display axis accepted")
	}
	target := mutateConfiguration(t, before.Data, "Sez0005", "Prt00030_0", "127")
	plan, e := PlanRestore(before, target)
	if e != nil || len(plan.Writes) != 1 || plan.Writes[0].Record != 235 {
		t.Fatal("complete original-configuration domain narrowed by editor constraints", plan, e)
	}
}
