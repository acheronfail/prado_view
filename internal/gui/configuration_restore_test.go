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

func restoreFixture(t *testing.T, b []byte, section, key, value string) []byte {
	t.Helper()
	doc, e := config.OpenDocument(b)
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for i := range doc {
		for j := range doc[i].Entries {
			if doc[i].Name == section && doc[i].Entries[j].Key == key {
				doc[i].Entries[j].Value = value
				found = true
			}
		}
	}
	if !found {
		t.Fatal(section, key)
	}
	data, e := config.EncodeDocument(doc)
	if e != nil {
		t.Fatal(e)
	}
	return data
}
func TestFileComparisonAndRestoreEndpoints(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	current, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil {
		t.Fatal(e)
	}
	target := restoreFixture(t, current.Data, "Accensione-Cambio", "RitardoMinimoCambio", "31")
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(path string, body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/"+path, bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	w := post("compare", map[string]any{"current": current.Data, "target": target})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var cmp configurationComparison
	if e = json.Unmarshal(w.Body.Bytes(), &cmp); e != nil || cmp.Source != "file" || len(cmp.Comparison.Differences) != 1 {
		t.Fatal(cmp, e)
	}
	if w = post("compare", map[string]any{"session": "stale", "target": target}); w.Code != 409 {
		t.Fatal(w.Code)
	}
	w = post("compare", map[string]any{"session": state.Session, "target": target})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	json.Unmarshal(w.Body.Bytes(), &cmp)
	if !cmp.Comparison.CanRestore || cmp.Session != state.Session {
		t.Fatal(cmp)
	}
	w = post("restore", map[string]any{"session": state.Session, "expected": cmp.Current.Data, "target": cmp.Target.Data})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var loaded changeoverApplied
	json.Unmarshal(w.Body.Bytes(), &loaded)
	if *fieldValue(loaded.Configuration, "Petrol-to-gas delay") != "31" {
		t.Fatal(loaded.Configuration)
	}
	backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, loaded.Backup))
	if e != nil {
		t.Fatal(e)
	}
	before, e := projectConfiguration(backup, "before.ml8", "file", "", nil)
	if e != nil || *fieldValue(before, "Petrol-to-gas delay") != "20" {
		t.Fatal(before, e)
	}
	if w = post("restore", map[string]any{"session": state.Session, "expected": cmp.Current.Data, "target": cmp.Target.Data}); w.Code != 409 {
		t.Fatal("stale restore accepted", w.Code)
	}
	blocked := restoreFixture(t, target, "Generale", "Flag2", "0")
	w = post("compare", map[string]any{"session": state.Session, "target": blocked})
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	json.Unmarshal(w.Body.Bytes(), &cmp)
	if cmp.Comparison.CanRestore || cmp.Comparison.Blocked != 1 {
		t.Fatal(cmp)
	}
	if w = post("restore", map[string]any{"session": state.Session, "expected": loaded.Configuration.Data, "target": blocked}); w.Code != 409 {
		t.Fatal(w.Code)
	}
}
