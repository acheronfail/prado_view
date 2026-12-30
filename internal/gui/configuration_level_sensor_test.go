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

func TestLevelSensorEditorDraftReviewBackupAndRestore(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	before, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || before.LevelSensor == nil || !before.LevelSensor.CanEdit {
		t.Fatal("level sensor controls missing", e)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(data []byte, desired any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(map[string]any{"data": data, "desired": desired})
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/level-sensor", bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	w := post(before.Data, map[string]any{"sensor": 131, "thresholds": []int{220, 180, 110, 30}})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil || candidate.LevelSensor == nil || candidate.LevelSensor.Code == before.LevelSensor.Code {
		t.Fatal("level sensor draft", e)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.LevelSensor.Code != before.LevelSensor.Code || len(c.State().Actions) != 0 {
		t.Fatal("staging wrote level sensor settings", e)
	}
	cmp, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal("level sensor review", e, cmp.Comparison)
	}
	labels := map[string]bool{}
	for _, d := range cmp.Comparison.Differences {
		labels[d.Label] = true
	}
	if !labels["Gas-level sensor"] {
		t.Fatal("level sensor review labels", labels)
	}
	loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, candidate.Data)
	if e != nil || loaded.Configuration.LevelSensor == nil || loaded.Configuration.LevelSensor.Code == before.LevelSensor.Code {
		t.Fatal("level sensor load", e)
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
	if e != nil || restored.Configuration.LevelSensor.Code != before.LevelSensor.Code {
		t.Fatal("level sensor baseline not restored", e)
	}
	for _, bad := range []any{nil, 1, "true", map[string]any{}, map[string]any{"sensor": 999}, map[string]any{"unknown": true}} {
		if w := post(before.Data, bad); w.Code != 400 {
			t.Fatal("invalid level sensor draft accepted", bad, w.Code)
		}
	}
}
