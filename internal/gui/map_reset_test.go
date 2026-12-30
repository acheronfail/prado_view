package gui

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestMapResetHTTPStagesReviewsLoadsAndRestoresOriginalBackup(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	session := waitLive(t, c).Session
	ctx := context.Background()
	before, e := c.InspectConfiguration(ctx, session)
	if e != nil {
		t.Fatal(e)
	}
	if before.Strategy == nil || !before.Strategy.CanEdit {
		t.Fatal("strategy controls unavailable", before.Strategy)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(path string, body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/"+path, bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	edit := config.StrategyEdit{ResetMap: true}
	w := post("strategy", map[string]any{"data": before.Data, "desired": edit})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var draft configurationView
	json.Unmarshal(w.Body.Bytes(), &draft)
	if draft.Strategy == nil || draft.Strategy.Code != before.Strategy.Code || draft.Strategy.Turbo != before.Strategy.Turbo || draft.Map == nil || !draft.Map.Editable {
		t.Fatal("draft/map projection", draft.Strategy)
	}
	fresh, e := c.InspectConfiguration(ctx, session)
	if e != nil || fresh.Strategy.Code != 0 || len(c.State().Actions) > 0 {
		t.Fatal("draft wrote ECU", e)
	}
	// Saved-file staging uses the same exact reset validation without an ECU read.
	offline := post("compare", map[string]any{"current": before.Data, "target": draft.Data, "strategy_edit": edit})
	var offlineReview configurationComparison
	if offline.Code != 200 {
		t.Fatal("offline review", offline.Code, offline.Body.String())
	}
	if err := json.Unmarshal(offline.Body.Bytes(), &offlineReview); err != nil || offlineReview.Strategy == nil || !offlineReview.Comparison.CanRestore || offlineReview.Source != "file" {
		t.Fatal("offline strategy review", err, offlineReview.Comparison)
	}
	w = post("compare", map[string]any{"session": session, "target": draft.Data, "strategy_edit": edit})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var cmp configurationComparison
	json.Unmarshal(w.Body.Bytes(), &cmp)
	if cmp.Strategy == nil || !cmp.Comparison.CanRestore {
		t.Fatal("strategy review", cmp.Comparison)
	}
	mixed := restoreFixture(t, draft.Data, "Accensione-Cambio", "RitardoMinimoCambio", "31")
	if w := post("restore", map[string]any{"session": session, "expected": cmp.Current.Data, "target": mixed, "strategy_edit": edit}); w.Code != 409 {
		t.Fatal("mixed operation accepted", w.Code)
	}
	w = post("restore", map[string]any{"session": session, "expected": cmp.Current.Data, "target": draft.Data, "strategy_edit": edit})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var applied changeoverApplied
	json.Unmarshal(w.Body.Bytes(), &applied)
	if applied.Configuration.Strategy.Code != before.Strategy.Code || applied.Configuration.Strategy.Turbo != before.Strategy.Turbo {
		t.Fatal("new settings not verified")
	}
	saved, e := os.ReadFile(filepath.Join(c.options.ExportDir, applied.Backup))
	if e != nil {
		t.Fatal(e)
	}
	diff, e := config.CompareConfigurations(before.Data, saved)
	if e != nil || len(diff.Differences) > 0 {
		t.Fatal("original backup was not preserved", e)
	}
	// Importing the original complete file restores its custom map, not a new
	// Sequential factory preset. This is required for a reversible car test.
	back, e := c.CompareConfiguration(ctx, session, saved)
	if e != nil || !back.Comparison.CanRestore {
		t.Fatal("baseline review", e, back.Comparison)
	}
	restored, e := c.RestoreConfiguration(ctx, session, back.Current.Data, saved)
	if e != nil {
		t.Fatal("baseline restore", e)
	}
	diff, e = config.CompareConfigurations(before.Data, restored.Configuration.Data)
	if e != nil || len(diff.Differences) > 0 {
		t.Fatal("original custom map/settings did not return", e, diff)
	}
	found := false
	for _, event := range c.State().Actions {
		b, _ := json.Marshal(event)
		if _, e = telemetry.RecordingAction(b); e != nil {
			t.Fatal("unreadable action", event.Operation, e)
		}
		if event.Operation == "reset_map" && event.Result == "verified" {
			found = true
		}
	}
	if !found {
		t.Fatal("map-reset action missing")
	}
	for _, desired := range []any{nil, map[string]any{}, map[string]any{"choice": 3}, map[string]any{"choice": 1.5}, map[string]any{"turbo": 1}, map[string]any{"unexpected": true}, map[string]any{"reset_map": true, "choice": 0}, map[string]any{"reset_map": true, "turbo": false}, map[string]any{"reset_map": "true"}} {
		if w := post("strategy", map[string]any{"data": before.Data, "desired": desired}); w.Code != 400 {
			t.Fatal("bad strategy draft accepted", desired, w.Code)
		}
	}
}
