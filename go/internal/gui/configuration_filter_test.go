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

func TestInjectionFilterProjectionRequiresMatchingLiveEvidence(t *testing.T) {
	d := newDemo()
	defer d.Close()
	before, e := d.InspectConfiguration(context.Background(), "filter.ml8")
	if e != nil {
		t.Fatal(e)
	}
	file, e := projectConfiguration(before.Data, "filter.ml8", "file", "", nil)
	if e != nil || file.InjectionFilter == nil {
		t.Fatal("saved filter omitted", e)
	}
	live, e := projectConfiguration(before.Data, "filter.ml8", "ecu", "session", before.Reads)
	if e != nil || live.InjectionFilter == nil || live.InjectionFilter.Values[11][11] != 8.6 || live.InjectionFilter.TimeMS[11] != 2.4 || live.InjectionFilter.MaximumMS != 10 {
		t.Fatal("live filter missing or mis-scaled", live.InjectionFilter, e)
	}
	for i := range before.Reads {
		if before.Reads[i].Record == 113 && before.Reads[i].Row == 11 {
			before.Reads[i].Available = false
		}
	}
	missing, e := projectConfiguration(before.Data, "filter.ml8", "ecu", "session", before.Reads)
	if e != nil || missing.InjectionFilter != nil {
		t.Fatal("file fallback exposed as live filter", e)
	}
}

func TestInjectionFilterEditorReviewBackupAndRestore(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	before, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil {
		t.Fatal(e)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(body []byte) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/injection-filter", bytes.NewReader(body))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, desired := range []string{`null`, `{}`, `{"cell:0:0":null}`, `{"cell:0:0":"1"}`, `{"cell:12:0":1}`, `{"maximum_ms":30.02}`} {
		raw, _ := json.Marshal(map[string]any{"data": before.Data, "desired": json.RawMessage(desired)})
		if w := post(raw); w.Code != 400 {
			t.Fatal("bad request accepted", desired, w.Code, w.Body.String())
		}
	}
	body, _ := json.Marshal(map[string]any{"data": before.Data, "desired": map[string]float64{"cell:0:0": 12.4, "time:1": .401, "release:5": 77, "maximum_ms": 12.34}})
	w := post(body)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil {
		t.Fatal(e)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.InjectionFilter.Values[0][0] != before.InjectionFilter.Values[0][0] || len(c.State().Actions) != 0 {
		t.Fatal("draft touched ECU", e)
	}
	cmp, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal(e, cmp.Comparison)
	}
	loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, candidate.Data)
	if e != nil || loaded.Configuration.InjectionFilter.Values[0][0] != 12.4 || loaded.Configuration.InjectionFilter.Release[5] != 77 {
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
	if e != nil || restored.Configuration.InjectionFilter.Values[0][0] != before.InjectionFilter.Values[0][0] || restored.Configuration.InjectionFilter.MaximumMS != before.InjectionFilter.MaximumMS {
		t.Fatal("original did not return", e)
	}
}
