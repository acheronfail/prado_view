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

func TestStartingEditorDraftReviewBackupAndRestore(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	before, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || before.EmergencyStarts == nil || !before.EmergencyStarts.CanEdit {
		t.Fatal("starting controls missing", e)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(data []byte, desired any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(map[string]any{"data": data, "desired": desired})
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/changeover", bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	w := post(before.Data, map[string]any{"speed": 0, "delay": before.Changeover.Delay, "emergency_starts": 24})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil || candidate.Changeover == nil || candidate.Changeover.Speed != 0 || candidate.EmergencyStarts.Allowed != 24 {
		t.Fatal("starting draft", e, candidate.Changeover)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.Changeover.Speed != before.Changeover.Speed || fresh.EmergencyStarts.Allowed != before.EmergencyStarts.Allowed || len(c.State().Actions) != 0 {
		t.Fatal("staging wrote starting settings", e)
	}
	cmp, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal("starting review", e, cmp.Comparison)
	}
	labels := map[string]bool{}
	for _, d := range cmp.Comparison.Differences {
		labels[d.Label] = true
	}
	if !labels["Emergency starts allowed"] || !labels["Changeover mode and speed"] {
		t.Fatal("starting review labels", labels)
	}
	loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, candidate.Data)
	if e != nil || loaded.Configuration.Changeover == nil || loaded.Configuration.Changeover.Speed != 0 || loaded.Configuration.EmergencyStarts.Allowed != 24 {
		t.Fatal("starting load", e)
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
	if e != nil || restored.Configuration.Changeover.Speed != before.Changeover.Speed || restored.Configuration.Changeover.Delay != before.Changeover.Delay || restored.Configuration.EmergencyStarts.Allowed != before.EmergencyStarts.Allowed {
		t.Fatal("starting baseline not restored", e)
	}
	for _, bad := range []any{map[string]any{"speed": 1500, "delay": 20, "emergency_starts": 256}, map[string]any{"speed": 0, "delay": 21}, map[string]any{"speed": 1500, "delay": 20, "unknown": true}} {
		if w := post(before.Data, bad); w.Code != 400 {
			t.Fatal("invalid starting draft accepted", bad, w.Code)
		}
	}
}
