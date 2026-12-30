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

func TestInjectorPresetDraftReviewLoadAndBackup(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	current, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || current.Injector == nil {
		t.Fatal("demo injector settings missing", e, current.InjectorError)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/injector", bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	w := post(map[string]any{"data": current.Data, "code": 42})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var target configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &target); e != nil || target.Injector == nil || target.Injector.Code != 42 {
		t.Fatal("bad injector candidate", e, target.InjectorError)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.Injector.Code != current.Injector.Code || len(c.State().Actions) != 0 {
		t.Fatal("draft changed ECU", e)
	}
	if target.Map.Values[0][0] == current.Map.Values[0][0] {
		t.Fatal("preset did not reset map")
	}
	comparison, e := c.CompareConfiguration(context.Background(), state.Session, target.Data)
	if e != nil || !comparison.Comparison.CanRestore {
		t.Fatal("preset review failed", e, comparison.Comparison.Reason)
	}
	result, e := c.RestoreConfiguration(context.Background(), state.Session, comparison.Current.Data, target.Data)
	if e != nil {
		t.Fatal(e)
	}
	if result.Configuration.Injector == nil || result.Configuration.Injector.Code != 42 || result.Configuration.Map.Values[0][0] != target.Map.Values[0][0] {
		t.Fatal("incomplete preset readback")
	}
	backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, result.Backup))
	if e != nil {
		t.Fatal(e)
	}
	doc, e := config.OpenDocument(backup)
	if e != nil {
		t.Fatal(e)
	}
	original, e := config.ReadInjectorSetup(doc, nil)
	if e != nil || original.Code != current.Injector.Code {
		t.Fatal("backup did not retain injector", e)
	}
	grid, e := config.ReadCalibrationMap(doc, nil)
	if e != nil || grid.Values[0][0] != current.Map.Values[0][0] {
		t.Fatal("backup did not retain map", e)
	}
	for _, body := range []any{map[string]any{"data": current.Data}, map[string]any{"data": current.Data, "code": nil}, map[string]any{"data": current.Data, "code": 255}, map[string]any{"data": current.Data, "code": 42, "unexpected": true}} {
		if w := post(body); w.Code != 400 {
			t.Fatal("invalid preset request accepted")
		}
	}
}
