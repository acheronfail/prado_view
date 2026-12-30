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

func TestPetrolOperationEditorDraftReviewBackupAndRestore(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	before, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || before.PetrolOperation == nil || !before.PetrolOperation.CanIdle || !before.PetrolOperation.CanContribute {
		t.Fatal("petrol controls missing", e)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(data []byte, desired any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(map[string]any{"data": data, "desired": desired})
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/petrol-operation", bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	w := post(before.Data, map[string]any{"idle_mode": "petrol", "high_mode": "gas"})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil || candidate.PetrolOperation == nil || candidate.PetrolOperation.IdleMode != "petrol" || candidate.PetrolOperation.HighMode != "gas" {
		t.Fatal("mode draft", e, candidate.PetrolOperation)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.PetrolOperation.IdleMode != before.PetrolOperation.IdleMode || len(c.State().Actions) != 0 {
		t.Fatal("staging wrote settings", e)
	}
	cmp, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal("mode review", e, cmp.Comparison)
	}
	labels := map[string]bool{}
	for _, d := range cmp.Comparison.Differences {
		labels[d.Label] = true
	}
	if !labels["Petrol idle threshold"] || !labels["Petrol contribution time"] || !labels["Petrol injection threshold"] {
		t.Fatal("mode review labels", labels)
	}
	loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, candidate.Data)
	if e != nil || loaded.Configuration.PetrolOperation.IdleMode != "petrol" || loaded.Configuration.PetrolOperation.HighMode != "gas" {
		t.Fatal("mode load", e)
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
	if e != nil || restored.Configuration.PetrolOperation.IdleMode != before.PetrolOperation.IdleMode || restored.Configuration.PetrolOperation.HighMode != before.PetrolOperation.HighMode || restored.Configuration.PetrolOperation.Contribution.Raw != before.PetrolOperation.Contribution.Raw {
		t.Fatal("original mode backup not restored", e)
	}
	for _, bad := range []any{nil, map[string]any{}, map[string]any{"idle_mode": "other"}, map[string]any{"threshold_ms": 1.005}, map[string]any{"unknown": true}} {
		if w := post(before.Data, bad); w.Code != 400 {
			t.Fatal("invalid mode draft accepted", bad, w.Code)
		}
	}
}
