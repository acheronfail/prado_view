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

func TestHeatingEditorDraftReviewBackupAndRestore(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	before, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || before.Heating == nil || !before.Heating.CanEdit {
		t.Fatal("heating controls missing", e)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(data []byte, desired any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(map[string]any{"data": data, "enabled": desired})
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/injector-heating", bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	w := post(before.Data, !before.Heating.Enabled)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil || candidate.Heating == nil || candidate.Heating.Enabled == before.Heating.Enabled {
		t.Fatal("heating draft", e)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.Heating.Enabled != before.Heating.Enabled || len(c.State().Actions) != 0 {
		t.Fatal("staging wrote heating settings", e)
	}
	cmp, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal("heating review", e, cmp.Comparison)
	}
	labels := map[string]bool{}
	for _, d := range cmp.Comparison.Differences {
		labels[d.Label] = true
	}
	if !labels["Injector heating"] {
		t.Fatal("heating review labels", labels)
	}
	loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, candidate.Data)
	if e != nil || loaded.Configuration.Heating == nil || loaded.Configuration.Heating.Enabled == before.Heating.Enabled {
		t.Fatal("heating load", e)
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
	if e != nil || restored.Configuration.Heating.Enabled != before.Heating.Enabled {
		t.Fatal("heating baseline not restored", e)
	}
	for _, bad := range []any{nil, 1, "true", map[string]any{"enabled": true}} {
		if w := post(before.Data, bad); w.Code != 400 {
			t.Fatal("invalid heating draft accepted", bad, w.Code)
		}
	}
}
