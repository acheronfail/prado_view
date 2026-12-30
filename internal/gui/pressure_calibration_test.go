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

func TestCustomPressureCalibrationHTTPReviewLoadAndReturn(t *testing.T) {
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
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/pressure-sensor", bytes.NewReader(b)))
		return w
	}
	for _, desired := range []any{map[string]any{"offset_mbar": -109, "slope_mbar_v": 701, "map_offset_mbar": -91, "map_slope_mbar_v": 501}, map[string]any{"map_standard": true}} {
		current, e := c.InspectConfiguration(ctx, session)
		if e != nil {
			t.Fatal(e)
		}
		w := post(map[string]any{"data": current.Data, "desired": desired})
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
		var draft configurationView
		if e = json.Unmarshal(w.Body.Bytes(), &draft); e != nil {
			t.Fatal(e)
		}
		fresh, e := c.InspectConfiguration(ctx, session)
		diff, _ := config.CompareConfigurations(current.Data, fresh.Data)
		if e != nil || len(diff.Differences) > 0 {
			t.Fatal("draft wrote ECU", e)
		}
		cmp, e := c.CompareConfiguration(ctx, session, draft.Data)
		if e != nil || !cmp.Comparison.CanRestore {
			t.Fatal("review", e, cmp.Comparison)
		}
		result, e := c.RestoreConfiguration(ctx, session, cmp.Current.Data, draft.Data)
		if e != nil {
			t.Fatal("load", e)
		}
		sensor := result.Configuration.Pressure.Sensor
		if sensor.Offset != -108 || sensor.Slope != 701 {
			t.Fatal("custom calibration readback", sensor)
		}
		backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, result.Backup))
		if e != nil {
			t.Fatal(e)
		}
		diff, e = config.CompareConfigurations(current.Data, backup)
		if e != nil || len(diff.Differences) > 0 {
			t.Fatal("backup", e)
		}
	}
	final, e := c.InspectConfiguration(ctx, session)
	if e != nil {
		t.Fatal(e)
	}
	restored, e := c.RestoreConfiguration(ctx, session, final.Data, before.Data)
	if e != nil {
		t.Fatal(e)
	}
	diff, e := config.CompareConfigurations(restored.Configuration.Data, before.Data)
	if e != nil || len(diff.Differences) > 0 {
		t.Fatal("original not restored", e)
	}
	for _, body := range []any{map[string]any{"data": before.Data, "desired": map[string]any{}}, map[string]any{"data": before.Data, "code": 1, "desired": map[string]any{"map_standard": true}}, map[string]any{"data": before.Data, "desired": map[string]any{"offset_mbar": 1.5}}, map[string]any{"data": before.Data, "desired": map[string]any{"slope_mbar_v": 3001}}, map[string]any{"data": before.Data, "desired": map[string]any{"map_standard": true, "map_offset_mbar": 0}}, map[string]any{"data": before.Data, "desired": map[string]any{"unknown": true}}} {
		if w := post(body); w.Code != 400 {
			t.Fatal("bad request accepted", w.Code, w.Body.String())
		}
	}
}
