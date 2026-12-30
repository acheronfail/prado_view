package config

import (
	"bytes"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestPressureSensorNativePresetsAndProfiles(t *testing.T) {
	t.Parallel()
	var native struct {
		SHA      string                  `json:"exe_sha256"`
		Dropdown []struct{ Codes []int } `json:"installed_dropdown"`
		Presets  []struct {
			Name          string
			Offset, Slope int
			Reducer       byte
		}
		Cases []json.RawMessage
	}
	raw, err := os.ReadFile("../../research/pressure_sensor_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &native); err != nil {
		t.Fatal(err)
	}
	if native.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(native.Dropdown) != 2 || len(native.Dropdown[0].Codes) != 3 || len(native.Dropdown[1].Codes) != 4 || len(native.Presets) != 7 || len(native.Cases) != 128 {
		t.Fatal("incomplete routing proof")
	}
	for i, p := range pressurePresets {
		n := native.Presets[i]
		if p.name != n.Name || p.offset != n.Offset || p.slope != n.Slope || p.reducer != n.Reducer {
			t.Fatal("preset differs from native", i)
		}
	}
	var core struct {
		Profiles []struct {
			Reads, Bindings, Writes int
			SameReads               bool `json:"same_reads"`
			SameBindings            bool `json:"same_bindings"`
			SameLayout              bool `json:"same_write_layout"`
		}
	}
	raw, err = os.ReadFile("../../research/pressure_sensor_profiles_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &core); err != nil {
		t.Fatal(err)
	}
	if len(core.Profiles) != 7 {
		t.Fatal("missing core profiles")
	}
	for _, p := range core.Profiles {
		if p.Reads != 395 || p.Bindings != 1784 || p.Writes != 774 || !p.SameReads || !p.SameBindings || !p.SameLayout {
			t.Fatal("core changed", p)
		}
	}
	var comp struct {
		Entries  int     `json:"component_entries"`
		Reads    [][]int `json:"observed_flag_word_reads"`
		Profiles []json.RawMessage
	}
	raw, err = os.ReadFile("../../research/pressure_sensor_components_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &comp); err != nil {
		t.Fatal(err)
	}
	if comp.Entries != 553 || len(comp.Profiles) != 7 || len(comp.Reads) != 0 {
		t.Fatal("component dependency changed")
	}
}
func TestPressureSensorDraftsAndRestore(t *testing.T) {
	t.Parallel()
	before := pressureFixture(t)
	for code, p := range pressurePresets {
		for selector := 0; selector <= 70; selector++ {
			if selector&31 > 6 || selector>>5 > 2 {
				continue
			}
			data := mutateConfiguration(t, before.Data, "Temperatura", "TipoSensoreTemperaturaGas", strconv.Itoa(selector))
			data = mutateConfiguration(t, data, "Generale", "OffsetDiff", "111")
			data = mutateConfiguration(t, data, "Generale", "PendenzaDiff", "999")
			target, err := editPressurePreset(data, code)
			if err != nil {
				t.Fatal(code, selector, err)
			}
			got, err := ReadPressureSensor(mustDoc(t, target), nil)
			if err != nil || got.Code != code {
				t.Fatal(got, err)
			}
			migrated, err := EditSensorSetup(data, "reducer", p.reducer)
			if err != nil {
				t.Fatal(err)
			}
			v := documentValues(mustDoc(t, target))
			if v["Generale.OffsetDiff"] != strconv.Itoa(p.offset) || v["Generale.PendenzaDiff"] != strconv.Itoa(p.slope) || v["Generale.OffsetMapEsterno"] != "100" || v["Generale.PendenzaMapEsterno"] != "500" {
				t.Fatal("missing reset")
			}
			for k, n := range documentValues(mustDoc(t, migrated)) {
				switch k {
				case "Generale.Flag1", "Generale.OffsetDiff", "Generale.PendenzaDiff", "Generale.OffsetMapEsterno", "Generale.PendenzaMapEsterno", "Generale.Ufficiale":
					continue
				}
				if v[k] != n {
					t.Fatal("unrelated change", code, k)
				}
			}
			same, err := editPressurePreset(target, code)
			if err != nil || !bytes.Equal(same, target) {
				t.Fatal("same preset reset", err)
			}
		}
	}
	for code := range pressurePresets {
		target, err := editPressurePreset(before.Data, code)
		if err != nil {
			t.Fatal(err)
		}
		plan, err := PlanRestore(before, target)
		if err != nil {
			t.Fatal(code, err)
		}
		source := restoreFixtureSource{}
		for _, r := range before.Reads {
			if r.Available {
				source[r.Query] = bytes.Clone(r.Data)
			}
		}
		for _, w := range plan.Writes {
			source[w.Query], err = w.ApplyToRead(source[w.Query])
			if err != nil {
				t.Fatal(err)
			}
		}
		after := restoreReadback(t, source)
		cmp, err := CompareRestoreConfigurations(after.Data, target, after.Reads)
		if err != nil || len(cmp.Differences) > 0 {
			t.Fatal(code, err, cmp)
		}
		back, err := PlanRestore(after, before.Data)
		if err != nil {
			cmp, _ := CompareRestoreConfigurations(after.Data, before.Data, after.Reads)
			t.Fatal("backup rejected", code, err, cmp.Differences)
		}
		for _, w := range back.Writes {
			source[w.Query], err = w.ApplyToRead(source[w.Query])
			if err != nil {
				t.Fatal(err)
			}
		}
		restored := restoreReadback(t, source)
		cmp, err = CompareRestoreConfigurations(restored.Data, before.Data, restored.Reads)
		if err != nil || len(cmp.Differences) > 0 {
			t.Fatal("backup not restored", code, err, cmp)
		}
	}
	for _, code := range []int{-1, 7, 255} {
		if _, err := editPressurePreset(before.Data, code); err == nil {
			t.Fatal("unsupported code", code)
		}
	}
	reads := append([]ReadResult(nil), before.Reads...)
	for i := range reads {
		if reads[i].Query.Record == 120 {
			reads[i].Available = false
		}
	}
	if _, err := ReadPressureSensor(mustDoc(t, before.Data), reads); err == nil {
		t.Fatal("missing calibration accepted")
	}
}

func TestPressureSensorInstalledChoicesAndFlagOnlyGuard(t *testing.T) {
	t.Parallel()
	before := pressureFixture(t)
	setup, err := ReadPressureSensor(mustDoc(t, before.Data), before.Reads)
	if err != nil || len(setup.Options) != 3 {
		t.Fatal("installed choices", err, setup)
	}
	other := mutateConfiguration(t, before.Data, "Generale", "Flag2", "1")
	otherSetup, err := ReadPressureSensor(mustDoc(t, other), nil)
	if err != nil || len(otherSetup.Options) != 0 {
		t.Fatal("unreviewed pressure preset profile exposed", err)
	}
	if _, err = EditPressureSensor(other, 0); err == nil {
		t.Fatal("unreviewed source profile accepted")
	}
	for _, code := range []int{3, 4, 5, 6} {
		if _, err := EditPressureSensor(before.Data, code); err == nil {
			t.Fatal("alternate product choice exposed", code)
		}
	}
	target, err := EditPressureSensor(before.Data, 0)
	if err != nil {
		t.Fatal(err)
	}
	// Full-file preset/custom restoration may change calibration and mode together.
	// It must not admit a contradictory flag-only MAP change on an unchanged pair.
	source := restoreFixtureSource{}
	for _, r := range before.Reads {
		if r.Available {
			source[r.Query] = bytes.Clone(r.Data)
		}
	}
	plan, err := PlanRestore(before, target)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range plan.Writes {
		source[w.Query], err = w.ApplyToRead(source[w.Query])
		if err != nil {
			t.Fatal(err)
		}
	}
	after := restoreReadback(t, source)
	wrong := mutateConfiguration(t, after.Data, "Generale", "Flag1", "9344")
	if _, err := PlanRestore(after, wrong); err == nil {
		t.Fatal("inconsistent flag-only MAP change accepted")
	}
}

func TestPressureSensorEvidenceMatchesEstablishedSchemas(t *testing.T) {
	t.Parallel()
	read := func(path string) map[string]json.RawMessage {
		t.Helper()
		raw, err := os.ReadFile("../../research/" + path)
		if err != nil {
			t.Fatal(err)
		}
		var result map[string]json.RawMessage
		if err = json.Unmarshal(raw, &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	established := read("map_profile_evidence.json")
	pressure := read("pressure_sensor_profiles_evidence.json")
	var profiles []map[string]json.RawMessage
	if err := json.Unmarshal(pressure["profiles"], &profiles); err != nil {
		t.Fatal(err)
	}
	for _, profile := range profiles {
		for current, original := range map[string]string{"reads_sha256": "read_descriptors_sha256", "bindings_sha256": "file_bindings_sha256", "layouts_sha256": "write_layouts_sha256"} {
			if !bytes.Equal(profile[current], established[original]) {
				t.Fatal("pressure schema differs from established core", current)
			}
		}
	}
	components := read("pressure_sensor_components_evidence.json")
	baseline := read("map_component_evidence.json")
	if !bytes.Equal(components["entries_sha256"], baseline["entries_sha256"]) {
		t.Fatal("pressure component conversions differ from established schema")
	}
}
