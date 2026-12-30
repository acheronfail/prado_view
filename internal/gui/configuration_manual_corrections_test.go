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

func TestManualCorrectionsHTTPReviewBackupAndReturn(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	before, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || before.ManualCorrections == nil {
		t.Fatal("missing live settings", e)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(body []byte) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/manual-corrections", bytes.NewReader(body)))
		return w
	}
	for _, desired := range []string{`null`, `{}`, `{"values":{"0:0":null}}`, `{"values":{"0:0":51}}`, `{"values":{"0:2":1}}`, `{"step":0}`, `{"step":5,"values":{"0:0":1}}`, `{"unknown":1}`} {
		body, _ := json.Marshal(map[string]any{"data": before.Data, "desired": json.RawMessage(desired)})
		if w := post(body); w.Code != 400 {
			t.Fatal("bad request accepted", desired, w.Code)
		}
	}
	body, _ := json.Marshal(map[string]any{"data": before.Data, "desired": map[string]any{"values": map[string]int{"3:1": -5}}})
	w := post(body)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil {
		t.Fatal(e)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.ManualCorrections.Levels != before.ManualCorrections.Levels || len(c.State().Actions) != 0 {
		t.Fatal("draft wrote to ECU", e)
	}
	cmp, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal(cmp.Comparison, e)
	}
	loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, candidate.Data)
	if e != nil || loaded.Configuration.ManualCorrections == nil || loaded.Configuration.ManualCorrections.Levels[3][1] != -5 {
		t.Fatal("manual corrections not loaded", e)
	}
	backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, loaded.Backup))
	if e != nil {
		t.Fatal(e)
	}
	cmp, e = c.CompareConfiguration(context.Background(), state.Session, backup)
	if e != nil {
		t.Fatal(e)
	}
	returned, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, backup)
	if e != nil || returned.Configuration.ManualCorrections == nil || returned.Configuration.ManualCorrections.Levels != before.ManualCorrections.Levels {
		t.Fatal("original corrections not restored", e)
	}
}
