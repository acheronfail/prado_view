package gui

import (
	"github.com/acheronfail/prado_view/internal/config"
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPressureDraftReviewRestoreAndBackup(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	current, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || current.Pressure == nil {
		t.Fatal("demo pressure missing", e)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/pressure", bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	combined := post(map[string]any{"data": current.Data, "low_mbar": 505, "working_mbar": 970})
	if combined.Code != 200 {
		t.Fatal("combined pressure draft", combined.Code, combined.Body.String())
	}
	var both configurationView
	if e = json.Unmarshal(combined.Body.Bytes(), &both); e != nil || both.Pressure == nil || both.Pressure.Low != 505 || both.Pressure.Working != 970 {
		t.Fatal("combined draft values", e)
	}
	desired := 970
	w := post(map[string]any{"data": current.Data, "working_mbar": desired})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil || candidate.Pressure == nil || candidate.Pressure.Working != desired || candidate.Session != "" {
		t.Fatal("bad draft", e)
	}
	if !reflect.DeepEqual(candidate.Pressure.Corrections, current.Pressure.Corrections) {
		t.Fatal("working pressure reset coefficients")
	}
	for i, v := range current.Pressure.Axis {
		if i != 11 && candidate.Pressure.Axis[i] != v {
			t.Fatal("working pressure moved neighbouring point", i)
		}
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || !reflect.DeepEqual(fresh.Pressure, current.Pressure) || len(c.State().Actions) != 0 {
		t.Fatal("draft mutated ECU", e)
	}
	comparison, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !comparison.Comparison.CanRestore {
		t.Fatal("pressure review failed", e)
	}
	result, e := c.RestoreConfiguration(context.Background(), state.Session, comparison.Current.Data, candidate.Data)
	if e != nil || result.Configuration.Pressure == nil || !reflect.DeepEqual(result.Configuration.Pressure, candidate.Pressure) {
		t.Fatal("pressure restore failed", e)
	}
	backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, result.Backup))
	if e != nil {
		t.Fatal(e)
	}
	doc, e := config.OpenDocument(backup)
	if e != nil {
		t.Fatal(e)
	}
	original, e := config.ReadPressureSetup(doc, nil)
	if e != nil || !reflect.DeepEqual(original, *current.Pressure) {
		t.Fatal("original pressure not backed up", e)
	}
	for _, body := range []any{map[string]any{"data": current.Data}, map[string]any{"data": current.Data, "low_mbar": nil}, map[string]any{"data": current.Data, "low_mbar": 401}, map[string]any{"data": current.Data, "low_mbar": 950}, map[string]any{"data": current.Data, "low_mbar": 600.1}, map[string]any{"data": current.Data, "low_mbar": 600, "unknown": true}, map[string]any{"data": current.Data, "working_mbar": current.Pressure.Axis[10]}, map[string]any{"data": current.Data, "working_mbar": current.Pressure.Axis[12]}, map[string]any{"data": current.Data, "working_mbar": nil}} {
		if w := post(body); w.Code != 400 {
			t.Fatal("invalid pressure request accepted", w.Code, w.Body.String())
		}
	}
}
