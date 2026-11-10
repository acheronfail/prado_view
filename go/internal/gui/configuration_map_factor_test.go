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

func TestMapFactorHTTPReviewBackupAndReturn(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	before, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || before.MapFactor == nil {
		t.Fatal("missing live settings", e)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(body []byte) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/map-factor", bytes.NewReader(body)))
		return w
	}
	for _, desired := range []string{`null`, `-1`, `4`, `1.5`, `"1"`, `{}`} {
		body, _ := json.Marshal(map[string]any{"data": before.Data, "desired": json.RawMessage(desired)})
		if w := post(body); w.Code != 400 {
			t.Fatal("bad request accepted", desired, w.Code)
		}
	}
	body, _ := json.Marshal(map[string]any{"data": before.Data, "desired": 1})
	w := post(body)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil {
		t.Fatal(e)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.MapFactor.Raw != before.MapFactor.Raw || len(c.State().Actions) != 0 {
		t.Fatal("draft wrote to ECU", e)
	}
	cmp, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal(cmp.Comparison, e)
	}
	loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, candidate.Data)
	if e != nil || loaded.Configuration.MapFactor == nil || loaded.Configuration.MapFactor.Raw != 85 {
		t.Fatal("map K not loaded", e)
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
	if e != nil || returned.Configuration.MapFactor == nil || returned.Configuration.MapFactor.Raw != before.MapFactor.Raw {
		t.Fatal("original custom K not restored", e)
	}
}

func TestMapFactorProjectionDoesNotUseDefaultsAsLiveEvidence(t *testing.T) {
	r := configurationFixture(t)
	for i := range r.Reads {
		if r.Reads[i].Record == 188 {
			r.Reads[i].Available = false
		}
	}
	live, e := projectConfiguration(r.Data, "live.ml8", "ecu", "test", r.Reads)
	if e != nil || live.MapFactor != nil {
		t.Fatal("missing K read appeared live", e)
	}
	file, e := projectConfiguration(r.Data, "saved.ml8", "file", "", nil)
	if e != nil || file.MapFactor == nil || file.MapFactor.Raw != 129 || file.MapFactor.Choice != nil {
		t.Fatal("custom saved K lost", e)
	}
}
