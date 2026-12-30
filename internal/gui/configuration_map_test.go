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

func TestMapDraftReviewRestoreAndBackup(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	current, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || current.Map == nil {
		t.Fatal("demo map missing", e)
	}
	original := current.Map.Values[3][4]
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(path string, body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/"+path, bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	w := post("map", map[string]any{"data": current.Data, "cells": []config.MapCellEdit{{Row: 3, Column: 4, Value: 177}}})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil {
		t.Fatal(e)
	}
	if candidate.Map == nil || candidate.Map.Values[3][4] != 177 || candidate.Session != "" {
		t.Fatal("bad candidate")
	}
	offline := post("compare", map[string]any{"current": current.Data, "target": candidate.Data})
	if offline.Code != 200 {
		t.Fatal(offline.Code, offline.Body.String())
	}
	var fileComparison configurationComparison
	if e = json.Unmarshal(offline.Body.Bytes(), &fileComparison); e != nil || fileComparison.Source != "file" || fileComparison.Current.Map.Values[3][4] != original || fileComparison.Target.Map.Values[3][4] != 177 {
		t.Fatal("saved-map comparison failed", e)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.Map.Values[3][4] != original {
		t.Fatal("draft changed ECU", e)
	}
	if len(c.State().Actions) != 0 {
		t.Fatal("draft produced ECU actions")
	}
	comparison, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !comparison.Comparison.CanRestore {
		t.Fatal("map could not be reviewed", e)
	}
	result, e := c.RestoreConfiguration(context.Background(), state.Session, comparison.Current.Data, candidate.Data)
	if e != nil || result.Configuration.Map.Values[3][4] != 177 {
		t.Fatal("map restore failed", e)
	}
	backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, result.Backup))
	if e != nil {
		t.Fatal(e)
	}
	doc, e := config.OpenDocument(backup)
	if e != nil {
		t.Fatal(e)
	}
	grid, e := config.ReadCalibrationMap(doc, nil)
	if e != nil || grid.Values[3][4] != original {
		t.Fatal("backup did not retain original map", e)
	}
	w = post("map", map[string]any{"data": current.Data, "cells": []config.MapCellEdit{{Row: 12, Column: 0, Value: 120}}})
	if w.Code != 400 {
		t.Fatal("stored padding row editable")
	}
	w = post("map", map[string]any{"data": current.Data, "cells": []config.MapCellEdit{{Row: 0, Column: 0, Value: 120}}, "unexpected": true})
	if w.Code != 400 {
		t.Fatal("unknown request fields accepted")
	}
}
