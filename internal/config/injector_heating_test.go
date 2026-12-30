package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func heatingFixture(t *testing.T) (Readback, restoreFixtureSource) {
	t.Helper()
	_, s := changeoverSetupFixture(t, 0)
	s[Query{192, -1, -1, true}] = []byte{0, 0x30, 0xab, 0xcd}
	s[Query{219, -1, -1, true}] = []byte{120, 5, 22, 0, 11, 0, 12, 0, 13, 0, 14, 0}
	s[Query{231, -1, -1, true}] = []byte{231, 247, 246, 245}
	caps := make([]byte, 30)
	caps[6] = 1
	s[Query{194, -1, -1, true}] = caps
	return restoreReadback(t, s), s
}
func TestInjectorHeatingMatchesNativeFlagCasesAndPreservesParameters(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/heating_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var native struct {
		SHA   string              `json:"exe_sha256"`
		Cases [][]json.RawMessage `json:"toggle_cases"`
	}
	if e = json.Unmarshal(b, &native); e != nil || native.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(native.Cases) != 768 {
		t.Fatal("native heating evidence", e)
	}
	before, _ := heatingFixture(t)
	for _, c := range native.Cases {
		data := bytes.Clone(before.Data)
		for i, key := range []string{"Flag1", "Flag2", "Flag3", "Flag4"} {
			data = mutateConfiguration(t, data, "Generale", key, string(c[i]))
		}
		enabled := string(c[4]) == "true"
		target, e := EditInjectorHeating(data, enabled)
		if e != nil {
			t.Fatal(e)
		}
		original := documentValues(mustDoc(t, data))
		values := documentValues(mustDoc(t, target))
		if values["Generale.Flag3"] != string(c[5]) {
			t.Fatal("native flag mismatch", c, values["Generale.Flag3"])
		}
		for k, v := range original {
			if k != "Generale.Flag3" && k != "Generale.Ufficiale" && values[k] != v {
				t.Fatal("heating reset unrelated setting", k)
			}
		}
		if string(c[2]) == string(c[5]) && !bytes.Equal(data, target) {
			t.Fatal("no-op heating changed file")
		}
	}
}
func TestInjectorHeatingReadReviewAndCompleteRestore(t *testing.T) {
	t.Parallel()
	before, s := heatingFixture(t)
	settings, e := ReadInjectorHeating(mustDoc(t, before.Data), before.Reads)
	if e != nil || settings.Enabled || !settings.CanEdit || settings.TemperatureCelsius == nil || *settings.TemperatureCelsius != -20 || settings.PeakMicroseconds == nil || *settings.PeakMicroseconds != 1400 || *settings.PeriodMilliseconds != 22 {
		t.Fatal("heating readings", e, settings)
	}
	target, e := EditInjectorHeating(before.Data, true)
	if e != nil {
		t.Fatal(e)
	}
	cmp, e := CompareRestoreConfigurations(before.Data, target, before.Reads)
	if e != nil || !cmp.CanRestore {
		t.Fatal("heating review", e, cmp)
	}
	found := false
	for _, d := range cmp.Differences {
		if d.Label == "Injector heating" {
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
	if len(plan.Writes) != 2 || plan.Writes[0].Record != 192 || !bytes.Equal(plan.Writes[0].Data, []byte{64, 0x30, 0xab, 0xcd}) || plan.Writes[1].Record != 53 {
		t.Fatal("heating write plan", plan.Writes)
	}
	for _, w := range plan.Writes {
		s[w.Query], e = w.ApplyToRead(s[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	after := restoreReadback(t, s)
	cmp, e = CompareRestoreConfigurations(after.Data, target, after.Reads)
	if e != nil || len(cmp.Differences) != 0 {
		t.Fatal("heating readback", e, cmp)
	}
	// Combined edits retain meaningful option names and capability checks.
	target = mutateConfiguration(t, target, "Generale", "Flag3", strconv.Itoa(0x3041))
	cmp, e = CompareRestoreConfigurations(before.Data, target, before.Reads)
	if e != nil || !cmp.CanRestore {
		t.Fatal("combined flags", e, cmp)
	}
}
func TestInjectorHeatingAvailabilityAndFreshSiblings(t *testing.T) {
	t.Parallel()
	before, s := heatingFixture(t)
	doc := mustDoc(t, before.Data)
	target, e := EditInjectorHeating(before.Data, true)
	if e != nil {
		t.Fatal(e)
	}
	for _, available := range []bool{false, true} {
		for _, value := range []byte{0, 1, 2, 128, 255} {
			reads := append([]ReadResult(nil), before.Reads...)
			for i := range reads {
				if reads[i].Query.Record == 194 {
					reads[i].Available = available
					reads[i].Data = make([]byte, 30)
					reads[i].Data[6] = value
				}
			}
			settings, e := ReadInjectorHeating(doc, reads)
			want := available && value&1 != 0
			if e != nil || settings.CanEdit != want {
				t.Fatal("heating capability", e, settings)
			}
			cmp, e := CompareRestoreConfigurations(before.Data, target, reads)
			if e != nil || cmp.CanRestore != want {
				t.Fatal("heating load capability", e, cmp)
			}
		}
	}
	for _, q := range []Query{{192, -1, -1, true}, {194, -1, -1, true}, {219, -1, -1, true}, {231, -1, -1, true}} {
		for _, bad := range []bool{false, true} {
			reads := append([]ReadResult(nil), before.Reads...)
			for i := range reads {
				if reads[i].Query == q {
					reads[i].Data = bytes.Clone(reads[i].Data)
					if bad {
						reads[i].Data = reads[i].Data[:1]
					} else if q.Record != 194 {
						reads[i].Data[len(reads[i].Data)-1] ^= 1
					} else {
						continue
					}
				}
			}
			if !bad && q.Record == 194 {
				continue
			}
			if _, e := ReadInjectorHeating(doc, reads); e == nil {
				t.Fatal("malformed/stale heating data accepted", q, bad)
			}
		}
	}
	delete(s, Query{219, -1, -1, true})
	delete(s, Query{231, -1, -1, true})
	missing := restoreReadback(t, s)
	settings, e := ReadInjectorHeating(mustDoc(t, missing.Data), missing.Reads)
	if e != nil || settings.PeakMicroseconds != nil || settings.PeriodMilliseconds != nil || settings.TemperatureCelsius != nil {
		t.Fatal("fabricated unavailable heating data", e, settings)
	}
	// All four flag bytes are checked, including the untouched Flag4 word.
	if binary.LittleEndian.Uint16(s[Query{192, -1, -1, true}][2:]) != 0xcdab {
		t.Fatal("fixture neighbour")
	}
}

func TestHeatingReadingsUseNativeSelectedGasCurve(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/heating_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var native struct {
		Temperature struct {
			Profiles []struct {
				Gas     uint16
				Forward [][2]float64
			} `json:"gas_profiles"`
		}
	}
	if e = json.Unmarshal(b, &native); e != nil || len(native.Temperature.Profiles) != 3 {
		t.Fatal("native heating curves", e)
	}
	for _, p := range native.Temperature.Profiles {
		before, _ := changeoverSetupFixture(t, p.Gas<<5)
		curve, e := changeoverCurve(documentValues(mustDoc(t, before.Data)))
		if e != nil {
			t.Fatal(e)
		}
		if len(p.Forward) != 256 {
			t.Fatal("incomplete native curve")
		}
		for _, sample := range p.Forward {
			actual, outside, e := curve.Celsius(byte(sample[0]))
			delta := actual - sample[1]
			if e != nil || (!outside && (delta > 1e-10 || delta < -1e-10)) {
				t.Fatal("heating gas curve", p.Gas, sample, actual, e)
			}
		}
	}
}
