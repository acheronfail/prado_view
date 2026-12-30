package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestInjectorPresetStagesCompleteResetAndPreservesVehicleMetadata(t *testing.T) {
	t.Parallel()
	before := calibrationMapFixture(t)
	target, e := EditInjectorPreset(before.Data, 42)
	if e != nil {
		t.Fatal(e)
	}
	a, _ := OpenDocument(before.Data)
	b, _ := OpenDocument(target)
	av, bv := documentValues(a), documentValues(b)
	if bv["Iniezione.TipoIniettoreSoftware"] != "42" || bv["Arricchimento.CorrenteMantenimento"] != "12" {
		t.Fatal("native injector electrical parameters missing")
	}
	if bv["MappaCoefficientiK.MappaK0_0"] == av["MappaCoefficientiK.MappaK0_0"] {
		t.Fatal("preset did not reset map")
	}
	for _, key := range []string{"Generale.DescrizAuto", "Generale.NoteConfig", "Generale.CentCubici", "Generale.Flag1", "Generale.Flag2", "Generale.Centralina", "Accensione-Cambio.NumeroCilindri", "Arricchimento.TipoIniezione"} {
		if av[key] != bv[key] {
			t.Fatal("vehicle identity/engine setting changed", key, av[key], bv[key])
		}
	}
	m, e := injectorPresets()
	if e != nil {
		t.Fatal(e)
	}
	for key, value := range m.Common {
		if bv[key] != value {
			t.Fatal("shared preset value missing", key)
		}
	}
	for _, p := range m.Presets {
		if p.Code == 42 {
			for key, value := range p.Values {
				if bv[key] != value {
					t.Fatal("injector preset value missing", key)
				}
			}
		}
	}
	if _, e := PlanRestore(before, target); e != nil {
		cmp, _ := CompareRestoreConfigurations(before.Data, target, before.Reads)
		for _, d := range cmp.Differences {
			if !d.Supported && !d.Unavailable {
				t.Log("blocked", d.Section, d.Key, d.Before, d.After)
			}
		}
		t.Fatal(e)
	}
}
func TestInjectorPresetNativeMatrixEvidenceAndUnchangedSelection(t *testing.T) {
	t.Parallel()
	m, e := injectorPresets()
	if e != nil {
		t.Fatal(e)
	}
	evidence, e := os.ReadFile("../../research/injector_preset_matrix_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var j struct {
		Hash    string `json:"model_sha256"`
		Presets []struct {
			Code   int `json:"code"`
			Fields int `json:"reset_fields"`
		} `json:"presets"`
	}
	if e = json.Unmarshal(evidence, &j); e != nil || len(j.Presets) != 30 || fmt.Sprintf("%x", sha256.Sum256(injectorPresetsJSON)) != j.Hash {
		t.Fatal(e)
	}
	before := calibrationMapFixture(t)
	doc, _ := OpenDocument(before.Data)
	s, e := ReadInjectorSetup(doc, before.Reads)
	if e != nil {
		t.Fatal(e)
	}
	same, e := EditInjectorPreset(before.Data, s.Code)
	if e != nil || !bytes.Equal(same, before.Data) {
		t.Fatal("unchanged selection reset settings", e)
	}
	for _, p := range m.Presets {
		found := false
		for _, v := range j.Presets {
			if p.Code == v.Code {
				found = true
				if len(m.Common)+len(p.Values) != v.Fields {
					t.Fatal("native reset coverage changed", p.Code)
				}
			}
		}
		if !found {
			t.Fatal("missing native evidence", p.Code)
		}
	}
}
func TestInjectorPresetRejectsUnsupportedProfileGeometryAndRequest(t *testing.T) {
	t.Parallel()
	before := calibrationMapFixture(t)
	if _, e := EditInjectorPreset(before.Data, 255); e == nil {
		t.Fatal("unknown preset accepted")
	}
	for _, entry := range [][3]string{{"Generale", "Flag1", "1168"}, {"Generale", "Flag2", "0"}, {"MappaCoefficientiK", "NumeroRighe", "11"}, {"Temperatura", "TipoSensoreTemperaturaGas", "1"}} {
		data := mutateConfiguration(t, before.Data, entry[0], entry[1], entry[2])
		if _, e := EditInjectorPreset(data, 42); e == nil {
			t.Fatal("unsupported profile accepted", entry)
		}
	}
	legacy := mutateConfiguration(t, before.Data, "Generale", "OffsetDiff", "-108")
	legacy = mutateConfiguration(t, legacy, "Generale", "PendenzaDiff", "542")
	if _, e := EditInjectorPreset(legacy, 42); e == nil {
		t.Fatal("unreadable post-preset pressure profile accepted")
	}
	reads := append([]ReadResult(nil), before.Reads...)
	for i := range reads {
		if reads[i].Record == 148 {
			reads[i].Available = false
		}
	}
	doc, _ := OpenDocument(before.Data)
	if _, e := ReadInjectorSetup(doc, reads); e == nil {
		t.Fatal("missing live type presented as editable")
	}
}

func TestEveryInjectorPresetProducesACompleteRestorableCandidate(t *testing.T) {
	t.Parallel()
	base := calibrationMapFixture(t)
	m, e := injectorPresets()
	if e != nil {
		t.Fatal(e)
	}
	for _, preset := range m.Presets {
		t.Run(preset.Name, func(t *testing.T) {
			source := restoreFixtureSource{}
			for _, r := range base.Reads {
				if r.Available {
					source[r.Query] = append([]byte(nil), r.Data...)
				}
			}
			previous := byte(22)
			if preset.Code == 22 {
				previous = 42
			}
			source[Query{148, -1, -1, true}] = []byte{previous, previous}
			before := restoreReadback(t, source)
			target, e := EditInjectorPreset(before.Data, preset.Code)
			if e != nil {
				t.Fatal(e)
			}
			plan, e := PlanRestore(before, target)
			if e != nil {
				t.Fatal(e)
			}
			for _, w := range plan.Writes {
				if e = ValidateRestoreWrite(w.ConfigurationWrite); e != nil {
					t.Fatal(e)
				}
				source[w.Query], e = w.ApplyToRead(source[w.Query])
				if e != nil {
					t.Fatal(e)
				}
			}
			after := restoreReadback(t, source)
			cmp, e := CompareRestoreConfigurations(after.Data, target, after.Reads)
			if e != nil {
				t.Fatal(e)
			}
			for _, d := range cmp.Differences {
				if !d.Unavailable {
					t.Fatal("preset readback mismatch", d.Section, d.Key)
				}
			}
			if source[Query{148, -1, -1, true}][0] != byte(preset.Code) || source[Query{148, -1, -1, true}][1] != byte(preset.Code) {
				t.Fatal("hardware/software mismatch")
			}
		})
	}
}

func TestInjectorPresetRequiresMeasuredDependencyInputs(t *testing.T) {
	t.Parallel()
	before := calibrationMapFixture(t)
	doc, _ := OpenDocument(before.Data)
	for _, record := range []uint16{3, 52, 120, 134, 148} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Record == record {
				reads[i].Available = false
			}
		}
		if _, e := ReadInjectorSetup(doc, reads); e == nil {
			t.Fatal("unavailable dependency used as a default", record)
		}
	}
	legacy := mutateConfiguration(t, before.Data, "Generale", "OffsetDiff", "-0108")
	legacy = mutateConfiguration(t, legacy, "Generale", "PendenzaDiff", "0542")
	if _, e := EditInjectorPreset(legacy, 42); e == nil {
		t.Fatal("noncanonical legacy calibration bypassed dependency check")
	}
}
