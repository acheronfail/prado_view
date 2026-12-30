package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestStrategyDraftMatchesEveryNativeInjectorReset(t *testing.T) {
	t.Parallel()
	raw, e := os.ReadFile("../../research/strategy_presets_model2568d.json")
	if e != nil {
		t.Fatal(e)
	}
	sum := sha256.Sum256(raw)
	m, e := strategyPresets()
	if e != nil || m.Source != hex.EncodeToString(sum[:]) {
		t.Fatal("reset source mismatch", e)
	}
	var research strategyPresetModel
	if e = json.Unmarshal(raw, &research); e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(mustJSON(t, m.Common), mustJSON(t, research.Common)) || !bytes.Equal(mustJSON(t, m.Presets), mustJSON(t, research.Presets)) || !bytes.Equal(mustJSON(t, m.Axis), mustJSON(t, research.Axis)) {
		t.Fatal("application differs from verified research model")
	}
	before := calibrationMapFixture(t)
	for _, preset := range m.Presets {
		for _, choice := range []int{1, 2} {
			data := mutateConfiguration(t, before.Data, "Iniezione", "TipoIniettoreSoftware", strconv.Itoa(preset.Code))
			target, e := EditStrategy(data, StrategyEdit{Choice: &choice})
			if e != nil {
				t.Fatal(preset.Code, choice, e)
			}
			old, v := documentValues(mustDoc(t, data)), documentValues(mustDoc(t, target))
			expected := map[string]string{}
			for k, n := range m.Common {
				expected[k] = n
			}
			for k, n := range preset.Values {
				expected[k] = n
			}
			if choice == 2 {
				for i, n := range m.Axis {
					expected["RiferimentiTempiK.RifTempiK"+strconv.Itoa(i)] = strconv.Itoa(n)
				}
			}
			for k, n := range expected {
				if v[k] != n {
					t.Fatal("native reset mismatch", preset.Code, choice, k, n, v[k])
				}
			}
			for k, n := range old {
				if _, reset := expected[k]; !reset && k != "Generale.Flag1" && k != "Generale.Flag2" && k != "Generale.Flag4" && v[k] != n {
					t.Fatal("unrelated setting changed", k)
				}
			}
			got, e := ReadInjectionStrategy(mustDoc(t, target), nil)
			if e != nil || got.Code != choice || got.Turbo {
				t.Fatal("wrong strategy", got, e)
			}
		}
	}
	same := 0
	noOp, e := EditStrategy(before.Data, StrategyEdit{Choice: &same})
	if e != nil || !bytes.Equal(noOp, before.Data) {
		t.Fatal("unchanged choice reset the map", e)
	}
	turbo := true
	target, e := EditStrategy(before.Data, StrategyEdit{Turbo: &turbo})
	if e != nil {
		t.Fatal(e)
	}
	old, v := documentValues(mustDoc(t, before.Data)), documentValues(mustDoc(t, target))
	for k, n := range old {
		if k != "Generale.Flag2" && k != "Generale.Ufficiale" && k != "Sez0005.Prt0002" && v[k] != n {
			t.Fatal("turbo reset unrelated data", k)
		}
	}
}
func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	b, e := json.Marshal(value)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestStrategyReviewedPlanRoundTripsAndRejectsOtherChanges(t *testing.T) {
	t.Parallel()
	before := calibrationMapFixture(t)
	source := restoreFixtureSource{}
	for _, r := range before.Reads {
		if r.Available {
			source[r.Query] = r.Data
		}
	}
	choice := 2
	edit := StrategyEdit{Choice: &choice}
	target, e := EditStrategy(before.Data, edit)
	if e != nil {
		t.Fatal(e)
	}
	setup, e := ReadStrategySetup(mustDoc(t, before.Data), before.Reads)
	if e != nil || !setup.CanEdit {
		t.Fatal("live sources", setup, e)
	}
	cmp, e := CompareStrategyConfigurations(before.Data, target, before.Reads, edit)
	if e != nil || !cmp.CanRestore {
		t.Fatal("comparison", cmp, e)
	}
	named := false
	for _, d := range cmp.Differences {
		if d.Label == "Injection strategy" {
			named = d.Before == "Sequential" && d.After == "Full group"
		}
	}
	if !named {
		t.Fatal("missing named strategy change")
	}
	plan, e := PlanStrategyRestore(before, target, edit)
	if e != nil {
		t.Fatal(e)
	}
	for _, w := range plan.Writes {
		source[w.Query], e = w.ApplyToRead(source[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	after := restoreReadback(t, source)
	cmp, e = CompareRestoreConfigurations(after.Data, target, after.Reads)
	if e != nil || len(cmp.Differences) != 0 {
		t.Fatal("readback", cmp, e)
	}
	settings, e := ReadStrategySetup(mustDoc(t, after.Data), after.Reads)
	if e != nil || !settings.CanEdit || settings.Code != 2 {
		t.Fatal(settings, e)
	}
	mixed := mutateConfiguration(t, target, "Accensione-Cambio", "RitardoMinimoCambio", "31")
	if _, e = PlanStrategyRestore(before, mixed, edit); e == nil {
		t.Fatal("unrelated change accepted")
	}
	missing := mutateConfiguration(t, target, "MappaCoefficientiK", "MappaK0_0", "1")
	if _, e = PlanStrategyRestore(before, missing, edit); e == nil {
		t.Fatal("incomplete reset accepted")
	}
	for _, q := range []Query{{148, -1, -1, true}, {84, 12, -1, true}, {55, -1, -1, true}, {61, -1, -1, true}, {121, -1, -1, false}} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Query == q {
				reads[i].Available = false
			}
		}
		if _, e = CompareStrategyConfigurations(before.Data, target, reads, edit); e == nil {
			t.Fatal("unavailable dependency accepted", q)
		}
	}
	// Complete-file loading restores the supplied map rather than rerunning a preset.
	if _, e = PlanRestore(before, target); e != nil {
		t.Fatal("audited complete-file strategy restore rejected", e)
	}
	if _, e = EditCalibrationMap(after.Data, []MapCellEdit{{Row: 0, Column: 0, Value: 99}}); e == nil {
		t.Fatal("strategy read support enabled unrelated map editing")
	}
}

func TestStrategyDraftRejectsUnauditedProfiles(t *testing.T) {
	t.Parallel()
	before := calibrationMapFixture(t)
	choice := 2
	for _, field := range []struct{ section, key, value string }{
		{"Generale", "Flag1", "9346"}, // CNG resource is not this LPG model.
		{"Generale", "Flag3", "1"},
		{"Generale", "Flag4", "64"},
		{"Temperatura", "TipoSensoreTemperaturaGas", "1"},
		{"MappaCoefficientiK", "NumeroRighe", "11"},
		{"Iniezione", "TipoIniettoreSoftware", "255"},
		{"Arricchimento", "TipoIniezione", "6"},
	} {
		t.Run(field.section+"."+field.key, func(t *testing.T) {
			data := mutateConfiguration(t, before.Data, field.section, field.key, field.value)
			if _, err := EditStrategy(data, StrategyEdit{Choice: &choice}); err == nil {
				t.Fatal("unaudited reset accepted")
			}
			got, err := ReadStrategySetup(mustDoc(t, data), nil)
			if err == nil && got.CanEdit {
				t.Fatal("unaudited profile advertised editing")
			}
		})
	}
}
