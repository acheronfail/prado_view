package gui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/acheronfail/prado_view/internal/config"
)

func TestTransientHTTPReviewBackupAndSignedRestore(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	state := waitLive(t, c)
	before, err := c.InspectConfiguration(context.Background(), state.Session)
	if err != nil || before.Transients == nil || before.Transients.Acceleration == nil || before.Transients.IdleLeaning == nil || before.Transients.CutoffPetrol == nil || before.Transients.MazdaLeaning == nil || before.Transients.CutoffCorrection == nil || before.Transients.CutoffCorrectionInjections == nil {
		t.Fatal("demo transient controls unavailable", err)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(desired any) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]any{"data": before.Data, "desired": desired})
		req := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/transients", bytes.NewReader(body))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	w := post(map[string]any{"cutoff_correction_percent": -7, "cutoff_correction_injections": 3, "mazda_leaning": 7, "acceleration_response": -10, "idle_leaning_enabled": true, "idle_leaning_percent": 12, "cutoff_petrol_enabled": true, "cutoff_petrol_injections": 7})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if err = json.Unmarshal(w.Body.Bytes(), &candidate); err != nil || candidate.Transients == nil || candidate.Transients.MazdaLeaning == nil || *candidate.Transients.MazdaLeaning != 7 || candidate.Session != "" || candidate.Transients.CutoffCorrection == nil || *candidate.Transients.CutoffCorrection != -7 || candidate.Transients.CutoffCorrectionInjections == nil || *candidate.Transients.CutoffCorrectionInjections != 3 || *candidate.Transients.Acceleration != -10 || *candidate.Transients.IdleLeaning != 12 || candidate.Transients.CutoffPetrol == nil || *candidate.Transients.CutoffPetrol != 7 {
		t.Fatal("invalid transient draft", err)
	}
	fresh, err := c.InspectConfiguration(context.Background(), state.Session)
	if err != nil || !reflect.DeepEqual(fresh.Transients, before.Transients) || len(c.State().Actions) != 0 {
		t.Fatal("draft changed ECU", err)
	}
	cmp, err := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if err != nil || !cmp.Comparison.CanRestore {
		t.Fatal("transient review rejected", err)
	}
	labels := map[string]bool{}
	for _, d := range cmp.Comparison.Differences {
		labels[d.Label] = true
	}
	if !labels["Cut-off return correction"] || !labels["Cut-off correction injections"] || !labels["Mazda leaning"] || !labels["Acceleration response"] || !labels["Idle-entry leaning"] || !labels["Petrol after cut-off"] {
		t.Fatal("review labels missing")
	}
	loaded, err := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, candidate.Data)
	if err != nil || !reflect.DeepEqual(loaded.Configuration.Transients, candidate.Transients) {
		t.Fatal("transient signed readback differs", err)
	}
	backup, err := os.ReadFile(filepath.Join(c.options.ExportDir, loaded.Backup))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := config.OpenDocument(backup)
	if err != nil {
		t.Fatal(err)
	}
	original, err := config.ReadTransientSetup(doc, nil)
	if err != nil || !reflect.DeepEqual(original, *before.Transients) {
		t.Fatal("original settings not backed up", err)
	}
	cmp, err = c.CompareConfiguration(context.Background(), state.Session, backup)
	if err != nil || !cmp.Comparison.CanRestore {
		t.Fatal(err)
	}
	result, err := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, backup)
	if err != nil || !reflect.DeepEqual(result.Configuration.Transients, before.Transients) {
		t.Fatal("transient baseline not restored", err)
	}
	for _, bad := range []any{map[string]any{"cutoff_correction_percent": -101}, map[string]any{"cutoff_correction_percent": 101}, map[string]any{"cutoff_correction_percent": 1.5}, map[string]any{"cutoff_correction_percent": nil}, map[string]any{"cutoff_correction_injections": -1}, map[string]any{"cutoff_correction_injections": 255}, map[string]any{"cutoff_correction_injections": 1.5}, map[string]any{"cutoff_correction_injections": nil}, map[string]any{"mazda_leaning": -1}, map[string]any{"mazda_leaning": 51}, map[string]any{"mazda_leaning": 1.5}, map[string]any{"mazda_leaning": nil}, nil, map[string]any{}, map[string]any{"acceleration_response": -51}, map[string]any{"acceleration_response": 2.5}, map[string]any{"idle_leaning_enabled": false, "idle_leaning_percent": 6}, map[string]any{"idle_leaning_enabled": true, "idle_leaning_percent": 100}, map[string]any{"acceleration_response": 5, "unknown": true}, map[string]any{"cutoff_petrol_enabled": false, "cutoff_petrol_injections": 1}, map[string]any{"cutoff_petrol_enabled": true, "cutoff_petrol_injections": 0}, map[string]any{"cutoff_petrol_enabled": true, "cutoff_petrol_injections": 256}, map[string]any{"cutoff_petrol_injections": 1.5}, map[string]any{"cutoff_petrol_enabled": nil}} {
		if w := post(bad); w.Code != 400 {
			t.Fatal("invalid transient request accepted", w.Code)
		}
	}
}

func TestCutoffPetrolDefaultCountOffAndOriginalBackup(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	session := waitLive(t, c).Session
	original, err := c.InspectConfiguration(context.Background(), session)
	if err != nil {
		t.Fatal(err)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	for _, step := range []struct {
		desired  any
		expected int
	}{
		{map[string]any{"cutoff_petrol_enabled": true}, 1},
		{map[string]any{"cutoff_petrol_injections": 255}, 255},
		{map[string]any{"cutoff_petrol_enabled": false}, 0},
	} {
		current, err := c.InspectConfiguration(context.Background(), session)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := json.Marshal(map[string]any{"data": current.Data, "desired": step.desired})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/transients", bytes.NewReader(body)))
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
		var draft configurationView
		if err = json.Unmarshal(w.Body.Bytes(), &draft); err != nil {
			t.Fatal(err)
		}
		fresh, err := c.InspectConfiguration(context.Background(), session)
		if err != nil || !reflect.DeepEqual(fresh.Transients, current.Transients) {
			t.Fatal("staging changed ECU", err)
		}
		comparison, err := c.CompareConfiguration(context.Background(), session, draft.Data)
		if err != nil || !comparison.Comparison.CanRestore || len(comparison.Comparison.Differences) != 1 {
			t.Fatal("cutoff comparison", err)
		}
		difference := comparison.Comparison.Differences[0]
		expected := "Off"
		if step.expected == 1 {
			expected = "1 injection"
		}
		if step.expected == 255 {
			expected = "255 injections"
		}
		if difference.Label != "Petrol after cut-off" || difference.After != expected {
			t.Fatal("cutoff review has wrong units", difference)
		}
		result, err := c.RestoreConfiguration(context.Background(), session, comparison.Current.Data, draft.Data)
		if err != nil || result.Configuration.Transients == nil || result.Configuration.Transients.CutoffPetrol == nil || *result.Configuration.Transients.CutoffPetrol != step.expected {
			t.Fatal("cutoff readback", err)
		}
		backup, err := os.ReadFile(filepath.Join(c.options.ExportDir, result.Backup))
		if err != nil {
			t.Fatal(err)
		}
		doc, _ := config.OpenDocument(backup)
		backedUp, err := config.ReadTransientSetup(doc, nil)
		if err != nil || !reflect.DeepEqual(backedUp, *current.Transients) {
			t.Fatal("cutoff count not backed up", err)
		}
	}
	final, err := c.InspectConfiguration(context.Background(), session)
	if err != nil || !reflect.DeepEqual(final.Transients, original.Transients) {
		t.Fatal("original transient settings not restored", err)
	}
}
