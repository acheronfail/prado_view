package gui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/acheronfail/prado_view/internal/config"
)

func TestSensorHTTPDraftDemoReviewRestoreBackupAndReturn(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	current, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || current.Sensors == nil || len(current.Sensors.ReducerOptions) != 7 || len(current.Sensors.GasOptions) != 3 {
		t.Fatal("sensor choices missing", e)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/sensors", bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	w := post(map[string]any{"data": current.Data, "desired": map[string]any{"reducer": 2, "gas": 1}})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil || candidate.Sensors == nil || candidate.Sensors.ReducerCode != 2 || candidate.Sensors.GasCode != 1 || candidate.Session != "" {
		t.Fatal("incorrect sensor draft", candidate.Sensors, e)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.Sensors.ReducerCode != 0 || fresh.Sensors.GasCode != 0 || len(c.State().Actions) != 0 {
		t.Fatal("draft wrote settings", e)
	}
	comparison, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !comparison.Comparison.CanRestore {
		t.Fatal("sensor review failed", comparison.Comparison, e)
	}
	result, e := c.RestoreConfiguration(context.Background(), state.Session, comparison.Current.Data, candidate.Data)
	if e != nil || result.Configuration.Sensors.ReducerCode != 2 || result.Configuration.Sensors.GasCode != 1 {
		t.Fatal("sensor restore failed", e)
	}
	backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, result.Backup))
	if e != nil {
		t.Fatal(e)
	}
	doc, e := config.OpenDocument(backup)
	if e != nil {
		t.Fatal(e)
	}
	original, e := config.ReadSensorSetup(doc, nil)
	if e != nil || original.ReducerCode != 0 || original.GasCode != 0 {
		t.Fatal("original sensors not backed up", original, e)
	}
	comparison, e = c.CompareConfiguration(context.Background(), state.Session, backup)
	if e != nil || !comparison.Comparison.CanRestore {
		t.Fatal("return-to-baseline review failed", e)
	}
	restored, e := c.RestoreConfiguration(context.Background(), state.Session, comparison.Current.Data, backup)
	if e != nil || restored.Configuration.Sensors.ReducerCode != 0 || restored.Configuration.Sensors.GasCode != 0 {
		t.Fatal("return to baseline failed", e)
	}
	for _, body := range []any{map[string]any{"data": current.Data}, map[string]any{"data": current.Data, "desired": nil}, map[string]any{"data": current.Data, "desired": map[string]any{}}, map[string]any{"data": current.Data, "desired": map[string]any{"reducer": 7}}, map[string]any{"data": current.Data, "desired": map[string]any{"gas": 3}}, map[string]any{"data": current.Data, "desired": map[string]any{"gas": 256}}, map[string]any{"data": current.Data, "desired": map[string]any{"reducer": -1}}, map[string]any{"data": current.Data, "desired": map[string]any{"gas": 1, "extra": true}}} {
		if w := post(body); w.Code != 400 {
			t.Fatal("invalid sensor request accepted", w.Code, w.Body.String())
		}
	}
}
