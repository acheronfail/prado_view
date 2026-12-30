package gui

import (
	"github.com/acheronfail/prado_view/internal/config"
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestEngineDraftReviewRestoreAndBackup(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	current, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || current.Engine == nil {
		t.Fatal("demo engine missing", e)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/engine", bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	desired := config.EngineSetup{Cylinders: 4, RPMInput: "tachometer", Weak: false}
	w := post(map[string]any{"data": current.Data, "desired": desired})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil || candidate.Engine == nil || *candidate.Engine != desired || candidate.Session != "" {
		t.Fatal("bad draft", e)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || *fresh.Engine != *current.Engine || len(c.State().Actions) != 0 {
		t.Fatal("draft mutated ECU", e)
	}
	comparison, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !comparison.Comparison.CanRestore {
		t.Fatal("engine review failed", e)
	}
	result, e := c.RestoreConfiguration(context.Background(), state.Session, comparison.Current.Data, candidate.Data)
	if e != nil || result.Configuration.Engine == nil || *result.Configuration.Engine != desired {
		t.Fatal("engine restore failed", e)
	}
	backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, result.Backup))
	if e != nil {
		t.Fatal(e)
	}
	doc, e := config.OpenDocument(backup)
	if e != nil {
		t.Fatal(e)
	}
	original, e := config.ReadEngineSetup(doc, nil)
	if e != nil || original != *current.Engine {
		t.Fatal("original engine not backed up", e)
	}
	for _, body := range []any{map[string]any{"data": current.Data},
		map[string]any{"data": current.Data, "desired": map[string]any{"cylinders": 6, "rpm_input": "single_coil"}},
		map[string]any{"data": current.Data, "desired": map[string]any{"cylinders": 6, "rpm_input": "single_coil", "weak": nil}}, map[string]any{"data": current.Data, "desired": map[string]any{"cylinders": 7, "rpm_input": "tachometer", "weak": false}}, map[string]any{"data": current.Data, "desired": desired, "unknown": true}} {
		if w := post(body); w.Code != 400 {
			t.Fatal("invalid engine request accepted")
		}
	}
}
