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

func TestFullTankHTTPReviewBackupLoadAndRestore(t *testing.T) {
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
	if before.LevelSensor == nil || before.LevelSensor.FullTank == nil || !before.LevelSensor.FullTank.CanEdit {
		t.Fatal("synthetic capability not exposed")
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(desired any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(map[string]any{"data": before.Data, "desired": desired})
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/level-sensor", bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	w := post(map[string]any{"full_tank": true})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var draft configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &draft); e != nil || draft.LevelSensor.FullTank == nil || !draft.LevelSensor.FullTank.Enabled {
		t.Fatal(e)
	}
	fresh, e := c.InspectConfiguration(ctx, session)
	if e != nil || fresh.LevelSensor.FullTank.Enabled || len(c.State().Actions) > 0 {
		t.Fatal("draft mutated ECU", e)
	}
	cmp, e := c.CompareConfiguration(ctx, session, draft.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal(cmp.Comparison, e)
	}
	found := false
	for _, d := range cmp.Comparison.Differences {
		if d.Label == "Full-tank recognition" {
			found = true
		}
	}
	if !found {
		t.Fatal("raw flags in review")
	}
	loaded, e := c.RestoreConfiguration(ctx, session, cmp.Current.Data, draft.Data)
	if e != nil || !loaded.Configuration.LevelSensor.FullTank.Enabled {
		t.Fatal("load", e)
	}
	if before.StartStop != nil && loaded.Configuration.StartStop.Enabled != before.StartStop.Enabled {
		t.Fatal("Start & Stop changed")
	}
	backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, loaded.Backup))
	if e != nil {
		t.Fatal(e)
	}
	cmp, e = c.CompareConfiguration(ctx, session, backup)
	if e != nil {
		t.Fatal(e)
	}
	restored, e := c.RestoreConfiguration(ctx, session, cmp.Current.Data, backup)
	if e != nil || restored.Configuration.LevelSensor.FullTank.Enabled {
		t.Fatal("baseline restore", e)
	}
	for _, bad := range []any{map[string]any{"full_tank": 1}, map[string]any{"full_tank": "true"}} {
		if w := post(bad); w.Code != 400 {
			t.Fatal("invalid boolean accepted")
		}
	}
	// The staged flag has its own vector and leaves the captured references alone.
	compare, e := config.CompareConfigurations(before.Data, restored.Configuration.Data)
	if e != nil || len(compare.Differences) != 0 {
		t.Fatal("unrelated settings changed", compare, e)
	}
}
