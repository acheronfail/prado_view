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

func TestValvePreactivationDraftReviewBackupAndRestore(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	before, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || before.ValvePreactivation == nil || !before.ValvePreactivation.CanEdit {
		t.Fatal("valve preactivation controls missing", e)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(data []byte, desired any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(map[string]any{"data": data, "desired": desired})
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/valve-preactivation", bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	w := post(before.Data, !before.ValvePreactivation.Enabled)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil || candidate.ValvePreactivation == nil || candidate.ValvePreactivation.Enabled == before.ValvePreactivation.Enabled {
		t.Fatal("valve preactivation draft", e)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.ValvePreactivation.Enabled != before.ValvePreactivation.Enabled || len(c.State().Actions) != 0 {
		t.Fatal("staging wrote valve preactivation settings", e)
	}
	cmp, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal("valve preactivation review", e, cmp.Comparison)
	}
	labels := map[string]bool{}
	for _, d := range cmp.Comparison.Differences {
		labels[d.Label] = true
	}
	if !labels["Valve preactivation"] {
		t.Fatal("valve preactivation review labels", labels)
	}
	loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, candidate.Data)
	if e != nil || loaded.Configuration.ValvePreactivation == nil || loaded.Configuration.ValvePreactivation.Enabled == before.ValvePreactivation.Enabled {
		t.Fatal("valve preactivation load", e)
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
	if e != nil || restored.Configuration.ValvePreactivation.Enabled != before.ValvePreactivation.Enabled {
		t.Fatal("valve preactivation baseline not restored", e)
	}
	for _, bad := range []any{nil, 1, "true", map[string]any{}, map[string]any{"enabled": true}} {
		if w := post(before.Data, bad); w.Code != 400 {
			t.Fatal("invalid valve preactivation draft accepted", bad, w.Code)
		}
	}
}
