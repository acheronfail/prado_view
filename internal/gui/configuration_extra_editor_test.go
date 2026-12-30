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

func TestExtraInjectionEditorDraftReviewBackupAndRestore(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	before, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || before.ExtraInjections == nil || before.ExtraInjections.GasTime == nil || before.ExtraInjections.Recognition == nil {
		t.Fatal("extra controls missing", e)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(data []byte, desired any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(map[string]any{"data": data, "desired": desired})
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/extra-injections", bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	w := post(before.Data, map[string]any{"enabled": true, "gas_time_ms": 1., "recognition_ms": 2.4})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil || candidate.ExtraInjections == nil || candidate.ExtraInjections.GasTime.Raw != 391 || candidate.ExtraInjections.Recognition.Milliseconds != 2.4 {
		t.Fatal("bad timings draft", e)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.ExtraInjections.GasTime.Raw != before.ExtraInjections.GasTime.Raw || len(c.State().Actions) != 0 {
		t.Fatal("staging wrote settings", e)
	}
	cmp, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal(e)
	}
	labels := map[string]bool{}
	for _, d := range cmp.Comparison.Differences {
		labels[d.Label] = true
	}
	if !labels["Gas extra-injection time"] || !labels["Extra-injection recognition"] {
		t.Fatal("timing review labels missing", labels)
	}
	loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, candidate.Data)
	if e != nil || loaded.Configuration.ExtraInjections.GasTime.Raw != 391 {
		t.Fatal("timing load", e)
	}
	backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, loaded.Backup))
	if e != nil {
		t.Fatal(e)
	}
	w = post(loaded.Configuration.Data, map[string]any{"cut": true})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil || candidate.ExtraInjections.Cut == nil || !*candidate.ExtraInjections.Cut || !candidate.ExtraInjections.Enabled || candidate.ExtraInjections.GasTime.Raw != 391 {
		t.Fatal("cut reset inactive state", e)
	}
	cmp, e = c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || len(cmp.Comparison.Differences) != 1 || cmp.Comparison.Differences[0].Label != "Cut extra injections" {
		t.Fatal("cut review", e)
	}
	if _, e = c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, candidate.Data); e != nil {
		t.Fatal(e)
	}
	cmp, e = c.CompareConfiguration(context.Background(), state.Session, backup)
	if e != nil {
		t.Fatal(e)
	}
	restored, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, backup)
	if e != nil || restored.Configuration.ExtraInjections.GasTime.Raw != before.ExtraInjections.GasTime.Raw || *restored.Configuration.ExtraInjections.Cut {
		t.Fatal("original settings not restored", e)
	}
	for _, bad := range []any{nil, map[string]any{}, map[string]any{"gas_time_ms": .1}, map[string]any{"recognition_ms": .01}, map[string]any{"recognition_ms": 20.02}, map[string]any{"cut": true, "gas_time_ms": 1.}, map[string]any{"enabled": false, "gas_time_ms": 1.}, map[string]any{"unknown": true}} {
		if w := post(before.Data, bad); w.Code != 400 {
			t.Fatal("invalid/suppressed editor input accepted", bad, w.Code, w.Body.String())
		}
	}
}
