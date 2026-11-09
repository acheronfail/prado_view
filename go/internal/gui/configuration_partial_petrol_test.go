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

func TestPartialPetrolDraftReviewLoadAndOriginalReturn(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	s := waitLive(t, c)
	ctx := context.Background()
	before, e := c.InspectConfiguration(ctx, s.Session)
	if e != nil || before.PetrolOperation == nil || !before.PetrolOperation.Partial || !before.PetrolOperation.CanPartial {
		t.Fatal("partial control missing", e)
	}
	body, _ := json.Marshal(map[string]any{"data": before.Data, "desired": map[string]any{"partial": false}})
	r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/petrol-operation", bytes.NewReader(body))
	w := httptest.NewRecorder()
	(&Server{controller: c}).handler("/token/", "127.0.0.1:1234").ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil || candidate.PetrolOperation.Partial || candidate.PetrolOperation.HighMode != "gas" {
		t.Fatal(e)
	}
	fresh, e := c.InspectConfiguration(ctx, s.Session)
	if e != nil || !fresh.PetrolOperation.Partial || len(c.State().Actions) > 0 {
		t.Fatal("draft wrote ECU", e)
	}
	cmp, e := c.CompareConfiguration(ctx, s.Session, candidate.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal(cmp, e)
	}
	loaded, e := c.RestoreConfiguration(ctx, s.Session, cmp.Current.Data, candidate.Data)
	if e != nil || loaded.Configuration.PetrolOperation.Partial {
		t.Fatal("partial load", e)
	}
	backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, loaded.Backup))
	if e != nil {
		t.Fatal(e)
	}
	cmp, e = c.CompareConfiguration(ctx, s.Session, backup)
	if e != nil {
		t.Fatal(e)
	}
	restored, e := c.RestoreConfiguration(ctx, s.Session, cmp.Current.Data, backup)
	if e != nil || !restored.Configuration.PetrolOperation.Partial || restored.Configuration.PetrolOperation.Contribution.Raw != before.PetrolOperation.Contribution.Raw || restored.Configuration.PetrolOperation.HighMode != before.PetrolOperation.HighMode {
		t.Fatal("original backup not restored", e)
	}
}
