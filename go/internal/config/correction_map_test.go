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
