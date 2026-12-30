package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"testing"
)

func extraInjectionFixture(t *testing.T, flag uint16, diagnosis byte) (Readback, restoreFixtureSource) {
	t.Helper()
	_, s := mapPresenceFixture(t, flag, diagnosis, []int{100, 500, 100, 500, 35, 826})
	s[Query{155, -1, -1, true}] = []byte{111, 0, 78, 0, 77, 1}
	s[Query{156, -1, -1, false}] = []byte{13, 3}
	s[Query{192, -1, -1, true}] = []byte{0, 0x30, 0xab, 0xcd}
	return restoreReadback(t, s), s
}
func TestExtraInjectionTimingCodecMatchesNative(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/extra_injection_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var n struct {
		Timing      struct{ Cases [][3]float64 }
		Recognition struct{ Cases [][3]float64 }
	}
	if e = json.Unmarshal(b, &n); e != nil || len(n.Timing.Cases) != 19 || len(n.Recognition.Cases) != 1001 {
		t.Fatal(e)
	}
	for _, row := range n.Timing.Cases {
		if got := extraTicks(row[0] * .2); got != uint16(row[1]) {
			t.Fatal("native gas-time encoding", row, got)
		}
	}
	for _, row := range n.Recognition.Cases {
		if got := extraTicks(row[0] / 1000); got != uint16(row[1]) {
			t.Fatal("native recognition encoding", row, got)
		}
	}
}
func TestExtraInjectionDraftPlanPreservesInactiveAndSiblingValues(t *testing.T) {
	t.Parallel()
	for _, f1 := range []uint16{9344, 1152, 1168} {
		for _, d := range []byte{137, 129} {
			for _, off := range []uint16{0, 512} {
				before, source := extraInjectionFixture(t, f1|off, d)
				setup, e := ReadExtraInjectionSetup(mustDoc(t, before.Data), before.Reads)
				if e != nil || setup.GasTime == nil || setup.Recognition == nil || setup.Cut == nil {
					t.Fatal(e)
				}
				enabled, cut, gas, recognition := true, false, 1.0, 2.4
				target, e := EditExtraInjectionSetup(before.Data, ExtraInjectionEdit{Enabled: &enabled, Cut: &cut, GasTime: &gas, Recognition: &recognition})
				if e != nil {
					t.Fatal(e)
				}
				plan, e := PlanRestore(before, target)
				if e != nil {
					t.Fatal(e)
				}
				for _, w := range plan.Writes {
					source[w.Query], e = w.ApplyToRead(source[w.Query])
					if e != nil {
						t.Fatal(e)
					}
				}
				if !bytes.Equal(source[Query{155, -1, -1, true}], []byte{111, 0, 135, 1, 77, 1}) || !bytes.Equal(source[Query{192, -1, -1, true}], []byte{0, 0x30, 0xab, 0xcd}) {
					t.Fatal("vector siblings changed")
				}
				after := restoreReadback(t, source)
				cmp, e := CompareRestoreConfigurations(after.Data, target, after.Reads)
				if e != nil || len(cmp.Differences) != 0 {
					t.Fatal("full verification", e)
				}
				no, e := EditExtraInjectionSetup(before.Data, ExtraInjectionEdit{GasTime: &setup.GasTime.Milliseconds, Recognition: &setup.Recognition.Milliseconds})
				if e != nil || !bytes.Equal(no, before.Data) {
					t.Fatal("no-op requantized stored timings", e)
				}
				cut = true
				cutFile, e := EditExtraInjectionSetup(before.Data, ExtraInjectionEdit{Cut: &cut})
				if e != nil {
					t.Fatal(e)
				}
				old, v := documentValues(mustDoc(t, before.Data)), documentValues(mustDoc(t, cutFile))
				for k, want := range old {
					if k != "Generale.Flag3" && k != "Generale.Ufficiale" && v[k] != want {
						t.Fatal("cut reset inactive settings", k)
					}
				}
				if v["Generale.Flag3"] != "12289" || v["Generale.Flag4"] != "52651" {
					t.Fatal("cut corrupted neighbouring flags")
				}
			}
		}
	}
}
func TestExtraInjectionAvailabilityBoundsAndCustomNoop(t *testing.T) {
	t.Parallel()
	before, _ := extraInjectionFixture(t, 9344, 137)
	setup, e := ReadExtraInjectionSetup(mustDoc(t, before.Data), before.Reads)
	if e != nil {
		t.Fatal(e)
	}
	for _, value := range []float64{-.2, .1, 3.8, math.NaN(), math.Inf(1)} {
		if _, e := EditExtraInjectionSetup(before.Data, ExtraInjectionEdit{GasTime: &value}); e == nil {
			t.Fatal("invalid gas time", value)
		}
	}
	for _, value := range []float64{-.02, .01, 20.02} {
		if _, e := EditExtraInjectionSetup(before.Data, ExtraInjectionEdit{Recognition: &value}); e == nil {
			t.Fatal("invalid recognition", value)
		}
	}
	cut := true
	data, e := EditExtraInjectionSetup(before.Data, ExtraInjectionEdit{Cut: &cut})
	if e != nil {
		t.Fatal(e)
	}
	gas := 1.
	if _, e = EditExtraInjectionSetup(data, ExtraInjectionEdit{GasTime: &gas}); e == nil {
		t.Fatal("edited suppressed sensitivity")
	}
	disabled := false
	off, e := EditExtraInjectionSetup(before.Data, ExtraInjectionEdit{Enabled: &disabled})
	if e != nil {
		t.Fatal(e)
	}
	old, offValues := documentValues(mustDoc(t, before.Data)), documentValues(mustDoc(t, off))
	for k, want := range old {
		if k != "Generale.Flag1" && k != "Generale.Ufficiale" && offValues[k] != want {
			t.Fatal("disabling sensitivity reset an inactive value", k)
		}
	}
	tiny := mutateConfiguration(t, before.Data, "Iniezione", "TempiExtraIniettate1", "79")
	cmp, e := CompareRestoreConfigurations(before.Data, tiny, before.Reads)
	if e != nil || len(cmp.Differences) != 1 || cmp.Differences[0].Before != cmp.Differences[0].After || cmp.Differences[0].Detail == "" {
		t.Fatal("indistinguishable rounded timing review", e, cmp.Differences)
	}

	custom := mutateConfiguration(t, before.Data, "Iniezione", "TempiExtraIniettate1", "82")
	current, e := ReadExtraInjectionSetup(mustDoc(t, custom), nil)
	if e != nil {
		t.Fatal(e)
	}
	same, e := EditExtraInjectionSetup(custom, ExtraInjectionEdit{GasTime: &current.GasTime.Milliseconds})
	if e != nil || !bytes.Equal(same, custom) {
		t.Fatal("custom raw timing lost", e)
	}
	for _, q := range []Query{{155, -1, -1, true}, {156, -1, -1, false}, {192, -1, -1, true}} {
		for _, available := range []bool{false, true} {
			reads := append([]ReadResult(nil), before.Reads...)
			for i := range reads {
				if reads[i].Query == q {
					reads[i].Available = available
					reads[i].Data = []byte{0}
				}
			}
			got, e := ReadExtraInjectionSetup(mustDoc(t, before.Data), reads)
			if available {
				if e == nil {
					t.Fatal("malformed evidence accepted", q)
				}
			} else {
				if e != nil || got.Enabled != setup.Enabled || q.Record == 155 && got.GasTime != nil || q.Record == 156 && got.Recognition != nil || q.Record == 192 && got.Cut != nil {
					t.Fatal("availability inferred", q, e)
				}
			}
		}
	}
	// Exact whole-word recognition and word1 encoding are retained in native plans.
	if binary.LittleEndian.Uint16([]byte{13, 3}) != setup.Recognition.Raw {
		t.Fatal("recognition word mismatch")
	}
}
