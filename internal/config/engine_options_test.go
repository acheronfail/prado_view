package config

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestEngineOptionsMatchNativeAndPreserveOtherSettings(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/engine_options_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var native struct {
		SHA   string `json:"exe_sha256"`
		Cases [][]json.RawMessage
	}
	if e = json.Unmarshal(b, &native); e != nil || len(native.Cases) != 84 || native.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" {
		t.Fatal("native engine options evidence", e)
	}
	before, _ := heatingFixture(t)
	for _, c := range native.Cases {
		if string(c[6]) != "true" {
			continue
		} // Rejected native dialog corresponds to cancelling the draft.
		data := mutateConfiguration(t, before.Data, "Generale", "Flag3", string(c[1]))
		data = mutateConfiguration(t, data, "Generale", "Flag4", string(c[2]))
		enabled := string(c[3]) == "true"
		edit := EngineOptionsEdit{}
		if string(c[0]) == `"valvetronik"` {
			edit.Valvetronik = &enabled
		} else {
			edit.MultiAir = &enabled
		}
		target, e := EditEngineOptions(data, edit)
		if e != nil {
			t.Fatal(e)
		}
		original := documentValues(mustDoc(t, data))
		values := documentValues(mustDoc(t, target))
		if values["Generale.Flag3"] != string(c[5]) {
			t.Fatal("native engine option mismatch", c)
		}
		for k, v := range original {
			if k != "Generale.Flag3" && k != "Generale.Ufficiale" && values[k] != v {
				t.Fatal("engine option changed unrelated field", k)
			}
		}
		if string(c[1]) == string(c[5]) && !bytes.Equal(data, target) {
			t.Fatal("engine option no-op changed bytes")
		}
	}
	if _, e := EditEngineOptions(before.Data, EngineOptionsEdit{}); e == nil {
		t.Fatal("empty option edit accepted")
	}
}
func TestEngineOptionsCapabilitiesReviewAndRestore(t *testing.T) {
	t.Parallel()
	_, s := heatingFixture(t)
	s[Query{194, -1, -1, true}][6] = 128
	before := restoreReadback(t, s)
	on := true
	target, e := EditEngineOptions(before.Data, EngineOptionsEdit{Valvetronik: &on, MultiAir: &on})
	if e != nil {
		t.Fatal(e)
	}
	for _, available := range []bool{false, true} {
		for _, bits := range []byte{0, 1, 64, 128, 255} {
			reads := append([]ReadResult(nil), before.Reads...)
			for i := range reads {
				if reads[i].Query.Record == 194 {
					reads[i].Available = available
					reads[i].Data = make([]byte, 30)
					reads[i].Data[6] = bits
				}
			}
			want := available && bits&128 != 0
			options, e := ReadEngineOptions(mustDoc(t, before.Data), reads)
			if e != nil || options.CanEdit != want {
				t.Fatal("option capability", e, options)
			}
			cmp, e := CompareRestoreConfigurations(before.Data, target, reads)
			if e != nil || cmp.CanRestore != want {
				t.Fatal("option load capability", e, cmp)
			}
		}
	}
	plan, e := PlanRestore(before, target)
	if e != nil || len(plan.Writes) != 2 || plan.Writes[0].Record != 192 || !bytes.Equal(plan.Writes[0].Data, []byte{12, 0x30, 0xab, 0xcd}) || plan.Writes[1].Record != 53 {
		t.Fatal("engine option plan", e, plan.Writes)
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
		t.Fatal("engine option readback", e, cmp)
	}
	options, e := ReadEngineOptions(mustDoc(t, after.Data), after.Reads)
	if e != nil || !options.Valvetronik || !options.MultiAir {
		t.Fatal("engine options not applied", e, options)
	}
	for _, q := range []Query{{192, -1, -1, true}, {194, -1, -1, true}} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Query == q {
				reads[i].Data = []byte{0}
			}
		}
		if _, e := ReadEngineOptions(mustDoc(t, before.Data), reads); e == nil {
			t.Fatal("malformed options accepted", q)
		}
	}
	reads := append([]ReadResult(nil), before.Reads...)
	for i := range reads {
		if reads[i].Query.Record == 192 {
			reads[i].Data = bytes.Clone(reads[i].Data)
			reads[i].Data[3] ^= 1
		}
	}
	if _, e := ReadEngineOptions(mustDoc(t, before.Data), reads); e == nil {
		t.Fatal("stale Flag4 accepted")
	}
}
