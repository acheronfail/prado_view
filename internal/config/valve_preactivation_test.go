package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestValveNativeProfileAndSiblingPreservation(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../research/valve_preactivation_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var native struct{ Cases [][]json.RawMessage }
	if err = json.Unmarshal(raw, &native); err != nil || len(native.Cases) != 960 {
		t.Fatal(err)
	}
	before, _ := heatingFixture(t)
	// Native evidence already sweeps the flag matrix. Exercise one complete
	// file transaction per ordinary state/direction, avoiding duplicate dialog
	// outcomes and unrelated flags in the expensive document codec.
	for _, c := range native.Cases {
		if string(c[1]) != "137" || string(c[2]) != "0" || string(c[5]) != "6" {
			continue
		}
		f1, _ := strconv.ParseUint(string(c[0]), 10, 16)
		if !ordinaryFlag1(f1) {
			continue
		}
		data := before.Data
		for i, key := range []string{"Flag1", "Flag2", "Flag3", "Flag4"} {
			data = mutateConfiguration(t, data, "Generale", key, string(c[i]))
		}
		target, e := EditValvePreactivation(data, string(c[4]) == "true")
		if e != nil {
			t.Fatal(e)
		}
		av, bv := documentValues(mustDoc(t, data)), documentValues(mustDoc(t, target))
		if bv["Generale.Flag1"] != string(c[6]) {
			t.Fatal("native mismatch", c)
		}
		for k, v := range av {
			if k != "Generale.Flag1" && k != "Generale.Ufficiale" && bv[k] != v {
				t.Fatal("changed sibling", k)
			}
		}
		if string(c[0]) == string(c[6]) && !bytes.Equal(data, target) {
			t.Fatal("no-op changed bytes")
		}
	}
	// Newly admitted profiles must remain completely readable, including all
	// optional schema siblings, rather than just passing the editor's flag gate.
	_, source := heatingFixture(t)
	for _, base := range []uint16{9344, 1152, 1168, 9856, 1664, 1680} {
		for _, enabled := range []bool{true, false} {
			f1 := base
			if !enabled {
				f1 &^= 128
			}
			binary.LittleEndian.PutUint16(source[Query{3, -1, -1, true}], f1)
			rb := restoreReadback(t, source)
			settings, e := ReadValvePreactivation(mustDoc(t, rb.Data), rb.Reads)
			if e != nil || settings.Enabled != enabled {
				t.Fatal("profile readback", f1, e)
			}
		}
	}
}

func TestValveCapabilityReviewAndOriginalReturn(t *testing.T) {
	t.Parallel()
	_, source := heatingFixture(t)
	source[Query{194, -1, -1, true}][16] = 4
	before := restoreReadback(t, source)
	target, e := EditValvePreactivation(before.Data, false)
	if e != nil {
		t.Fatal(e)
	}
	for _, available := range []bool{false, true} {
		for _, bits := range []byte{0, 1, 4, 255} {
			reads := append([]ReadResult(nil), before.Reads...)
			for i := range reads {
				if reads[i].Query.Record == 194 {
					reads[i].Available = available
					reads[i].Data = make([]byte, 30)
					reads[i].Data[16] = bits
				}
			}
			want := available && bits&4 != 0
			cmp, e := CompareRestoreConfigurations(before.Data, target, reads)
			if e != nil || cmp.CanRestore != want {
				t.Fatal("capability gate", bits, available, e, cmp)
			}
			for _, d := range cmp.Differences {
				if d.Key == "Generale.Flag1" && d.Label != "Valve preactivation" {
					t.Fatal("review label", d)
				}
			}
		}
	}
	plan, e := PlanRestore(before, target)
	if e != nil || len(plan.Writes) != 2 || plan.Writes[0].Record != 3 {
		t.Fatal("valve plan", e, plan.Writes)
	}
	for _, w := range plan.Writes {
		source[w.Query] = bytes.Clone(w.Data)
	}
	after := restoreReadback(t, source)
	plan, e = PlanRestore(after, before.Data)
	if e != nil || len(plan.Writes) != 2 || plan.Writes[0].Record != 3 {
		t.Fatal("original return", e)
	}
	// Malformed and stale positive evidence cannot authorize a change.
	for _, record := range []uint16{3, 194} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Query.Record == record {
				reads[i].Data = []byte{4}
			}
		}
		cmp, e := CompareRestoreConfigurations(before.Data, target, reads)
		if e == nil && cmp.CanRestore {
			t.Fatal("malformed evidence accepted", record)
		}
	}
}
