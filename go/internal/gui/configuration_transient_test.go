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

	"aeb.local/client/internal/config"
)

func TestTransientHTTPReviewBackupAndSignedRestore(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	state := waitLive(t, c)
	before, err := c.InspectConfiguration(context.Background(), state.Session)
	if err != nil || before.Transients == nil || before.Transients.Acceleration == nil || before.Transients.IdleLeaning == nil {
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
	w := post(map[string]any{"acceleration_response": -10, "idle_leaning_enabled": true, "idle_leaning_percent": 12})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if err = json.Unmarshal(w.Body.Bytes(), &candidate); err != nil || candidate.Transients == nil || candidate.Session != "" || *candidate.Transients.Acceleration != -10 || *candidate.Transients.IdleLeaning != 12 {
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
	if !labels["Acceleration response"] || !labels["Idle-entry leaning"] {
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
	for _, bad := range []any{nil, map[string]any{}, map[string]any{"acceleration_response": -51}, map[string]any{"acceleration_response": 2.5}, map[string]any{"idle_leaning_enabled": false, "idle_leaning_percent": 6}, map[string]any{"idle_leaning_enabled": true, "idle_leaning_percent": 100}, map[string]any{"acceleration_response": 5, "unknown": true}} {
		if w := post(bad); w.Code != 400 {
			t.Fatal("invalid transient request accepted", w.Code)
		}
	}
}
