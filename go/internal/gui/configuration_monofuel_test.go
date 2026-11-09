package gui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestMonofuelEditorDraftReviewBackupAndRestore(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	before, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || before.Monofuel == nil || !before.Monofuel.CanSelect || !before.Monofuel.CanEdit {
		t.Fatal("missing starting controls", e, before.Monofuel)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	body, _ := json.Marshal(map[string]any{"data": before.Data, "desired": map[string]any{"speed": before.Changeover.Speed, "delay": before.Changeover.Delay, "monofuel": true, "monofuel_parameters": map[string]any{"priming_seconds": 1.2, "minimum_injections": 7, "filter_time_ms": 6.25}}})
	r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/changeover", bytes.NewReader(body))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil || !candidate.Monofuel.Enabled {
		t.Fatal(e)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.Monofuel.Enabled || len(c.State().Actions) != 0 {
		t.Fatal("draft wrote starting controls", e)
	}
	cmp, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal(e, cmp.Comparison)
	}
	labels := map[string]bool{}
	for _, d := range cmp.Comparison.Differences {
		labels[d.Label] = true
	}
	for _, label := range []string{"Monofuel starting", "Priming time", "Minimum injection count", "Starting injection filter time"} {
		if !labels[label] {
			t.Fatal("missing review", label)
		}
	}
	loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, candidate.Data)
	if e != nil || !loaded.Configuration.Monofuel.Enabled || loaded.Configuration.Monofuel.Values["priming_seconds"] != 1.2 {
		t.Fatal("load failed", e)
	}
	backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, loaded.Backup))
	if e != nil {
		t.Fatal(e)
	}
	cmp, e = c.CompareConfiguration(context.Background(), state.Session, backup)
	if e != nil {
		t.Fatal(e)
	}
	restored, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, backup)
	if e != nil || restored.Configuration.Monofuel.Enabled || restored.Configuration.Changeover.Speed != before.Changeover.Speed {
		t.Fatal("original did not return", e)
	}
}
