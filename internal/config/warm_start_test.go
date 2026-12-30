package config

import (
	"bytes"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func warmFixture(t *testing.T, selector int) Readback {
	t.Helper()
	_, source := sensorLiveFixture(t, uint16(selector))
	source[Query{16, -1, -1, false}] = []byte{64, 6}
	source[Query{134, -1, -1, false}] = []byte{byte(selector), 0}
	source[Query{192, -1, -1, true}] = []byte{0xa5, 0xa5, 0x5a, 0x5a} // varied sibling flags; warm bit initially off
	source[Query{195, -1, -1, false}] = []byte{50}
	caps := make([]byte, 30)
	caps[10] = 32
	source[Query{194, -1, -1, true}] = caps
	return restoreReadback(t, source)
}
func TestWarmStartMatchesNativeEvidence(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../research/warm_start_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		SHA   string `json:"exe_sha256"`
		Reset int    `json:"toggle_reset_c"`
		Cases []struct {
			Gas       int `json:"gas_code"`
			Requested int `json:"requested_c"`
			Raw       int `json:"raw"`
			Actual    int `json:"actual_c"`
		} `json:"cases"`
		Toggles []struct {
			Flag3   int  `json:"flag3"`
			Flag4   int  `json:"flag4"`
			Enabled bool `json:"enabled"`
			After3  int  `json:"after3"`
			After4  int  `json:"after4"`
		} `json:"toggles"`
	}
	if err = json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(fixture.Cases) != 153 || len(fixture.Toggles) != 8 || fixture.Reset != 60 {
		t.Fatal("native fixture mismatch")
	}
	for reducer := 0; reducer < 7; reducer++ {
		for gas := 0; gas < 3; gas++ {
			before := warmFixture(t, reducer|gas<<5)
			doc, _ := OpenDocument(before.Data)
			setup, err := ReadWarmStartSetup(doc, before.Reads)
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range fixture.Cases {
				if c.Gas != gas {
					continue
				}
				option := setup.Temperature.Options[c.Requested-20]
				if int(option.Raw) != c.Raw || option.Actual != c.Actual {
					t.Fatalf("native option mismatch selector %d/%d temperature%d", reducer, gas, c.Requested)
				}
			}
			enabled := true
			target, err := EditWarmStartSetup(before.Data, WarmStartEdit{Enabled: &enabled})
			if err != nil {
				t.Fatal(err)
			}
			d, _ := OpenDocument(target)
			after, err := ReadWarmStartSetup(d, nil)
			if err != nil || !after.Enabled {
				t.Fatal("toggle failed", err)
			}
			same, err := EditWarmStartSetup(target, WarmStartEdit{Temperature: &after.Temperature.Celsius})
			if err != nil || !bytes.Equal(same, target) {
				t.Fatal("unchanged displayed threshold re-encoded raw", err)
			}
			option := setup.Temperature.Options[60-20]
			if after.Temperature.Raw != uint16(option.Raw) {
				t.Fatal("toggle omitted60C reset")
			}
			plan, err := PlanRestore(before, target)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[uint16]bool{}
			for _, w := range plan.Writes {
				seen[w.Record] = true
				if w.Record != 192 && w.Record != 195 && w.Record != 53 {
					t.Fatal("unrelated record written", w.Record)
				}
			}
			if !seen[192] || seen[195] != (after.Temperature.Raw != setup.Temperature.Raw) {
				t.Fatal("toggle dependencies missing", seen)
			}
			source := restoreFixtureSource{}
			for _, r := range before.Reads {
				if r.Available {
					source[r.Query] = append([]byte(nil), r.Data...)
				}
			}
			for _, w := range plan.Writes {
				source[w.Query], err = w.ApplyToRead(source[w.Query])
				if err != nil {
					t.Fatal(err)
				}
			}
			readback := restoreReadback(t, source)
			comparison, err := CompareRestoreConfigurations(readback.Data, target, readback.Reads)
			if err != nil || len(comparison.Differences) != 0 {
				t.Fatal("warm-start readback mismatch", err)
			}
		}
	}
	for _, c := range fixture.Toggles {
		before := warmFixture(t, 0)
		doc, _ := OpenDocument(before.Data)
		for i := range doc {
			for j := range doc[i].Entries {
				e := &doc[i].Entries[j]
				if doc[i].Name == "Generale" && e.Key == "Flag3" {
					e.Value = strconv.Itoa(c.Flag3)
				}
				if doc[i].Name == "Generale" && e.Key == "Flag4" {
					e.Value = strconv.Itoa(c.Flag4)
				}
			}
		}
		source, _ := EncodeDocument(doc)
		target, err := EditWarmStartSetup(source, WarmStartEdit{Enabled: &c.Enabled})
		if err != nil {
			t.Fatal(err)
		}
		result, _ := OpenDocument(target)
		v := documentValues(result)
		if v["Generale.Flag3"] != strconv.Itoa(c.After3) || v["Generale.Flag4"] != strconv.Itoa(c.After4) {
			t.Fatal("native flag mismatch")
		}
	}
}

func TestWarmStartNoopValidationAndEvidence(t *testing.T) {
	t.Parallel()
	before := warmFixture(t, 0)
	doc, _ := OpenDocument(before.Data)
	setup, err := ReadWarmStartSetup(doc, before.Reads)
	if err != nil {
		t.Fatal(err)
	}
	target, err := EditWarmStartSetup(before.Data, WarmStartEdit{Enabled: &setup.Enabled})
	if err != nil || !bytes.Equal(target, before.Data) {
		t.Fatal("no-op changed file", err)
	}
	if _, err = EditWarmStartSetup(before.Data, WarmStartEdit{}); err == nil {
		t.Fatal("empty edit accepted")
	}
	for _, temp := range []int{19, 71, 60} {
		if _, err = EditWarmStartSetup(before.Data, WarmStartEdit{Temperature: &temp}); err == nil {
			t.Fatal("invalid/disabled temperature accepted", temp)
		}
	}
	for _, record := range []uint16{3, 16, 134, 192, 195} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Record == record {
				reads[i].Data = append([]byte(nil), reads[i].Data...)
				reads[i].Data[0] ^= 1
			}
		}
		if _, err := ReadWarmStartSetup(doc, reads); err == nil {
			t.Fatal("stale evidence accepted", record)
		}
	}
	for _, cap := range []byte{0, 32} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Record == 194 {
				reads[i].Data = make([]byte, 30)
				reads[i].Data[10] = cap
			}
		}
		s, err := ReadWarmStartSetup(doc, reads)
		if err != nil || s.CanEditTemperature != (cap == 32) {
			t.Fatal("capability mismatch", err)
		}
	}
	enabled := true
	temperature := 47
	target, err = EditWarmStartSetup(before.Data, WarmStartEdit{Enabled: &enabled, Temperature: &temperature})
	if err != nil {
		t.Fatal(err)
	}
	after, _ := OpenDocument(target)
	s, err := ReadWarmStartSetup(after, nil)
	if err != nil || s.Temperature.Raw != uint16(setup.Temperature.Options[27].Raw) {
		t.Fatal("explicit threshold must follow toggle reset", err)
	}
	_, source := restoreFixture(t)
	source[Query{192, -1, -1, true}] = []byte{2, 0, 0, 0}
	source[Query{195, -1, -1, false}] = []byte{50}
	source[Query{16, -1, -1, false}] = []byte{0, 0}
	unsupported := restoreReadback(t, source)
	d, _ := OpenDocument(unsupported.Data)
	if _, err := ReadWarmStartSetup(d, unsupported.Reads); err == nil {
		t.Fatal("start-on-gas profile accepted")
	}
}
