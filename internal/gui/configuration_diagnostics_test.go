package gui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/acheronfail/prado_view/internal/config"
)

func TestDiagnosticStartupDraftReviewBackupAndRestore(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	state := waitLive(t, c)
	before, err := c.InspectConfiguration(context.Background(), state.Session)
	if err != nil || before.Diagnostics == nil {
		t.Fatal("demo diagnostic controls missing", err)
	}
	handler := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(body any) *httptest.ResponseRecorder {
		data, _ := json.Marshal(body)
		req := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/diagnostics", bytes.NewReader(data))
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w
	}
	w := post(map[string]any{"data": before.Data, "startup": !before.Diagnostics.Startup})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if err = json.Unmarshal(w.Body.Bytes(), &candidate); err != nil || candidate.Diagnostics == nil || candidate.Diagnostics.Startup == before.Diagnostics.Startup || candidate.Session != "" {
		t.Fatal("invalid startup draft", err)
	}
	fresh, err := c.InspectConfiguration(context.Background(), state.Session)
	if err != nil || fresh.Diagnostics.Startup != before.Diagnostics.Startup || len(c.State().Actions) != 0 {
		t.Fatal("draft changed ECU", err)
	}
	comparison, err := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if err != nil || !comparison.Comparison.CanRestore {
		t.Fatal("diagnostic review failed", err)
	}
	loaded, err := c.RestoreConfiguration(context.Background(), state.Session, comparison.Current.Data, candidate.Data)
	if err != nil || loaded.Configuration.Diagnostics == nil || loaded.Configuration.Diagnostics.Startup != candidate.Diagnostics.Startup {
		t.Fatal("diagnostic readback failed", err)
	}
	backup, err := os.ReadFile(filepath.Join(c.options.ExportDir, loaded.Backup))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := config.OpenDocument(backup)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := config.ReadDiagnosticSetup(doc, nil)
	if err != nil || saved.Startup != before.Diagnostics.Startup {
		t.Fatal("original diagnostics not backed up", err)
	}
	comparison, err = c.CompareConfiguration(context.Background(), state.Session, backup)
	if err != nil || !comparison.Comparison.CanRestore {
		t.Fatal(err)
	}
	returned, err := c.RestoreConfiguration(context.Background(), state.Session, comparison.Current.Data, backup)
	if err != nil || returned.Configuration.Diagnostics.Startup != before.Diagnostics.Startup {
		t.Fatal("baseline not restored", err)
	}
	for _, body := range []any{map[string]any{"data": before.Data}, map[string]any{"data": before.Data, "startup": nil}, map[string]any{"data": before.Data, "startup": 1}, map[string]any{"data": before.Data, "startup": true, "unknown": 1}} {
		if w := post(body); w.Code != 400 {
			t.Fatal("invalid diagnostic request accepted", w.Code)
		}
	}
}

func TestMasterDiagnosticsDemoRoundTripRetainsEditorsAndMasks(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	state := waitLive(t, c)
	before, err := c.InspectConfiguration(context.Background(), state.Session)
	if err != nil || before.Diagnostics == nil || before.Diagnostics.Master == nil {
		t.Fatal("master controls unavailable", err)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(data []byte, enabled bool) configurationView {
		t.Helper()
		body, _ := json.Marshal(map[string]any{"data": data, "enabled": enabled})
		req := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/diagnostics", bytes.NewReader(body))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatal("master draft rejected", w.Code, w.Body.String())
		}
		var candidate configurationView
		if err := json.Unmarshal(w.Body.Bytes(), &candidate); err != nil {
			t.Fatal(err)
		}
		return candidate
	}
	candidate := post(before.Data, false)
	fresh, err := c.InspectConfiguration(context.Background(), state.Session)
	if err != nil || !fresh.Diagnostics.Master.Enabled || len(c.State().Actions) != 0 {
		t.Fatal("draft changed master", err)
	}
	cmp, err := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if err != nil || !cmp.Comparison.CanRestore {
		t.Fatal("master review rejected", err)
	}
	loaded, err := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, candidate.Data)
	if err != nil {
		t.Fatal("disable restore failed", err)
	}
	disabled := loaded.Configuration
	if disabled.Diagnostics == nil || disabled.Diagnostics.Master == nil || disabled.Diagnostics.Master.Enabled || disabled.Map == nil || !disabled.Map.Editable || disabled.Engine == nil || disabled.Sensors == nil || disabled.Changeover == nil || disabled.Pressure == nil {
		t.Fatal("disabled configuration lost editors")
	}
	backup, err := os.ReadFile(filepath.Join(c.options.ExportDir, loaded.Backup))
	if err != nil {
		t.Fatal(err)
	}
	// Enabling stages the installed defaults; loading the original file preserves
	// its custom masks instead. Both operations must remain available when off.
	enabled := post(disabled.Data, true)
	if enabled.Diagnostics == nil || enabled.Diagnostics.Master == nil || !enabled.Diagnostics.Master.Enabled {
		t.Fatal("reenable unavailable")
	}
	cmp, err = c.CompareConfiguration(context.Background(), state.Session, enabled.Data)
	if err != nil || !cmp.Comparison.CanRestore {
		t.Fatal("reenable review rejected", err)
	}
	if _, err = c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, enabled.Data); err != nil {
		t.Fatal("reenable failed", err)
	}
	cmp, err = c.CompareConfiguration(context.Background(), state.Session, backup)
	if err != nil || !cmp.Comparison.CanRestore {
		t.Fatal("original backup review failed", err)
	}
	returned, err := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, backup)
	if err != nil || returned.Configuration.Diagnostics == nil || !returned.Configuration.Diagnostics.Master.Enabled {
		t.Fatal("baseline restore failed", err)
	}
	final, err := c.CompareConfiguration(context.Background(), state.Session, before.Data)
	if err != nil || len(final.Comparison.Differences) != 0 {
		t.Fatal("original custom masks not restored", err)
	}
}
