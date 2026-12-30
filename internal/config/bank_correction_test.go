package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"
)

func bankDocument(t *testing.T, before Readback, values []int) []byte {
	t.Helper()
	doc := mustDoc(t, before.Data)
	for i := range doc {
		for j := range doc[i].Entries {
			entry := &doc[i].Entries[j]
			for point, n := range values {
				if doc[i].Name == "Iniezione" && entry.Key == fmt.Sprintf("CorrSecondaBancata%d", point) {
					entry.Value = strconv.Itoa(n)
				}
			}
		}
	}
	b, e := EncodeDocument(doc)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestBankCorrectionMatchesCompleteNativeHandler(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/bank_correction_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var wire struct {
		SHA     string              `json:"exe_sha256"`
		Cases   [][]json.RawMessage `json:"cases"`
		Getters [][3]int            `json:"getters"`
	}
	if e = json.Unmarshal(b, &wire); e != nil || wire.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(wire.Cases) != 492 || len(wire.Getters) != 3072 {
		t.Fatal("native evidence", e)
	}
	baselines := map[[3]int][]byte{}
	for _, row := range wire.Cases {
		var f1, f2, id, level int
		var expected [12]int
		for i, d := range []any{&f1, &f2, &id, &level, &expected} {
			if e = json.Unmarshal(row[i], d); e != nil {
				t.Fatal(e)
			}
		}
		key := [3]int{f1, f2, id}
		before, ok := baselines[key]
		if !ok {
			fixture, _ := transitionFixture(t, f1, f2, 1)
			values := make([]int, 12)
			if id == 1 {
				for i := range values {
					values[i] = i - 6
				}
			}
			before = bankDocument(t, fixture, values)
			baselines[key] = before
		}
		target, e := EditBankCorrection(before, level)
		if e != nil {
			t.Fatal(e)
		}
		got, e := ReadBankCorrection(mustDoc(t, target), nil)
		if e != nil || got.Uniform == nil || *got.Uniform != level || got.Values != expected {
			t.Fatal("native vector mismatch", e, got, expected)
		}
		old, v := documentValues(mustDoc(t, before)), documentValues(mustDoc(t, target))
		for k, want := range old {
			isBank := false
			for i := 0; i < 12; i++ {
				if k == fmt.Sprintf("Iniezione.CorrSecondaBancata%d", i) {
					isBank = true
				}
			}
			if !isBank && k != "Generale.Ufficiale" && v[k] != want {
				t.Fatal("unrelated change", k)
			}
		}
		if id == 0 && level == 0 && !bytes.Equal(before, target) {
			t.Fatal("no-op changed file")
		}
	}
	before, _ := transitionFixture(t, 9344, 137, 1)
	for _, row := range wire.Getters {
		values := make([]int, 12)
		values[row[0]] = row[2]
		got, e := ReadBankCorrection(mustDoc(t, bankDocument(t, before, values)), nil)
		if e != nil || got.Values[row[0]] != row[2] || int(int8(byte(row[1]))) != row[2] {
			t.Fatal("signed native getter mismatch", row, e)
		}
	}
}
func TestBankCorrectionPlanAvailabilityAndNoop(t *testing.T) {
	t.Parallel()
	before, source := transitionFixture(t, 9344, 137, 1)
	for _, level := range []int{-20, 0, 20} {
		target, e := EditBankCorrection(before.Data, level)
		if e != nil {
			t.Fatal(e)
		}
		plan, e := PlanRestore(before, target)
		if e != nil || len(plan.Writes) != 1 || plan.Writes[0].Record != 158 {
			t.Fatal("bank plan", e, plan.Writes)
		}
		for _, d := range plan.Comparison.Differences {
			if d.Section == "Iniezione" && d.Label == d.Key {
				t.Fatal("raw bank label")
			}
		}
		src := restoreFixtureSource{}
		for q, b := range source {
			src[q] = bytes.Clone(b)
		}
		w := plan.Writes[0]
		src[w.Query], e = w.ApplyToRead(src[w.Query])
		if e != nil || len(src[w.Query]) != 12 {
			t.Fatal(e)
		}
		for _, v := range src[w.Query] {
			if int(int8(v)) != level {
				t.Fatal("signed write")
			}
		}
		after := restoreReadback(t, src)
		cmp, e := CompareRestoreConfigurations(after.Data, target, after.Reads)
		if e != nil || len(cmp.Differences) != 0 {
			t.Fatal("complete readback", e)
		}
	}
	for _, level := range []int{-129, -21, 21, 128} {
		if _, e := EditBankCorrection(before.Data, level); e == nil {
			t.Fatal("out of bounds", level)
		}
	}
	for _, change := range [][3]string{{"Generale", "Flag1", "9348"}, {"Generale", "Flag2", "0"}, {"Generale", "Centralina", "unknown"}, {"Iniezione", "CorrSecondaBancata11", "128"}} {
		invalid := mutateConfiguration(t, before.Data, change[0], change[1], change[2])
		if _, err := EditBankCorrection(invalid, 1); err == nil {
			t.Fatal("unsupported/malformed bank profile accepted", change)
		}
	}
	values := make([]int, 12)
	for i := range values {
		values[i] = -128
	}
	custom := bankDocument(t, before, values)
	if got, e := EditBankCorrection(custom, -128); e != nil || !bytes.Equal(got, custom) {
		t.Fatal("custom no-op", e)
	}
	for _, data := range [][]byte{nil, {}, {0}, make([]byte, 11), make([]byte, 13), bytes.Repeat([]byte{99}, 12)} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Query == (Query{158, -1, -1, true}) {
				reads[i].Data = data
				reads[i].Available = data != nil
			}
		}
		if _, e := ReadBankCorrection(mustDoc(t, before.Data), reads); e == nil {
			t.Fatal("unavailable/stale vector accepted", data)
		}
	}
}
