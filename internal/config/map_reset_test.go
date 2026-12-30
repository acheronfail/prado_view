package config

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"
)

func TestMapResetUsesAuditedNativeModelWithoutChangingStrategy(t *testing.T) {
	t.Parallel()
	raw, e := os.ReadFile("../../research/map_reset_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var outer struct {
		SHA   string `json:"exe_sha256"`
		Cases []struct {
			Injector, Strategy, Reply int
			Loads                     []struct {
				Mode, Mask, Progress, Resource int
				Parameters                     []int
			}
		}
	}
	if e = json.Unmarshal(raw, &outer); e != nil || outer.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(outer.Cases) != 180 {
		t.Fatal("incomplete native reset routes", e)
	}
	for _, c := range outer.Cases {
		if c.Reply == 7 {
			if len(c.Loads) != 0 {
				t.Fatal("rejected native reset had effects")
			}
			continue
		}
		if len(c.Loads) != 1 || c.Loads[0].Mode != 9 || c.Loads[0].Mask != 2 || c.Loads[0].Progress != 1 || c.Loads[0].Parameters[1] != c.Injector {
			t.Fatal("native reset route differs", c)
		}
	}
	core, e := os.ReadFile("../../research/map_reset_core_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var audit struct {
		SHA      string `json:"model_sha256"`
		Progress int    `json:"progress_flag"`
		Results  []struct {
			Injector   int
			Variant    string
			Parameters int
		}
	}
	if e = json.Unmarshal(core, &audit); e != nil || audit.SHA != fmt.Sprintf("%x", sha256.Sum256(strategyPresetsJSON)) || audit.Progress != 1 || len(audit.Results) != 60 {
		t.Fatal("incomplete reset-core audit", e)
	}
	seen := map[int]map[string]bool{}
	for _, r := range audit.Results {
		if seen[r.Injector] == nil {
			seen[r.Injector] = map[string]bool{}
		}
		if seen[r.Injector][r.Variant] || r.Parameters != 337 {
			t.Fatal("invalid reset core baseline")
		}
		seen[r.Injector][r.Variant] = true
	}
	if len(seen) != 30 {
		t.Fatal("missing reset injector types")
	}
	m, e := strategyPresets()
	if e != nil {
		t.Fatal(e)
	}
	before := calibrationMapFixture(t)
	for _, p := range m.Presets {
		doc := mustDoc(t, before.Data)
		for i := range doc {
			for j := range doc[i].Entries {
				entry := &doc[i].Entries[j]
				switch doc[i].Name + "." + entry.Key {
				case "Iniezione.TipoIniettoreSoftware", "Iniezione.TipoIniettoreHardware":
					entry.Value = strconv.Itoa(p.Code)
				}
			}
		}
		base, e := EncodeDocument(doc)
		if e != nil {
			t.Fatal(e)
		}
		target, e := EditStrategy(base, StrategyEdit{ResetMap: true})
		if e != nil {
			t.Fatal(p.Code, e)
		}
		v := documentValues(mustDoc(t, target))
		expected := map[string]string{}
		for k, n := range m.Common {
			expected[k] = n
		}
		for k, n := range p.Values {
			expected[k] = n
		}
		for k, n := range expected {
			if v[k] != n {
				t.Fatal("native map reset differs", p.Code, k, v[k], n)
			}
		}
		old := documentValues(doc)
		for k, n := range old {
			if _, reset := expected[k]; !reset && n != v[k] {
				t.Fatal("reset changed unrelated setting", p.Code, k)
			}
		}
		if e := ValidateStrategyTarget(base, target, StrategyEdit{ResetMap: true}); e != nil {
			t.Fatal(e)
		}
	}
	choice := 0
	turbo := false
	for _, edit := range []StrategyEdit{{ResetMap: true, Choice: &choice}, {ResetMap: true, Turbo: &turbo}} {
		if _, e := EditStrategy(before.Data, edit); e == nil {
			t.Fatal("combined reset accepted", edit)
		}
	}
}
