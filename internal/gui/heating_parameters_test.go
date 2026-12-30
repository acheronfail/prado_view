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

func TestHeatingParametersHTTPReviewBackupLoadAndReturn(t *testing.T) {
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
	if before.Heating == nil || !before.Heating.CanEditTemperature || !before.Heating.CanEditPulse {
		t.Fatal("demo parameter prerequisites", before.Heating)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(path string, body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/"+path, bytes.NewReader(b)))
		return w
	}
	enabled := true
	temp, peak, period := 25, 1600, 23
	edit := config.HeatingEdit{Enabled: &enabled, Temperature: &temp, Peak: &peak, Period: &period}
	w := post("injector-heating", map[string]any{"data": before.Data, "desired": edit})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var draft configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &draft); e != nil {
		t.Fatal(e)
	}
	fresh, e := c.InspectConfiguration(ctx, session)
	diff, _ := config.CompareConfigurations(fresh.Data, before.Data)
	if e != nil || len(diff.Differences) > 0 || len(c.State().Actions) > 0 {
		t.Fatal("draft wrote ECU", e)
	}
	w = post("compare", map[string]any{"session": session, "target": draft.Data, "heating_edit": edit})
	if w.Code != 200 {
		t.Fatal("review", w.Code, w.Body.String())
	}
	var cmp configurationComparison
	json.Unmarshal(w.Body.Bytes(), &cmp)
	if cmp.Heating == nil || !cmp.Comparison.CanRestore {
		t.Fatal("typed review missing", cmp.Comparison)
	}
	mixed := restoreFixture(t, draft.Data, "Accensione-Cambio", "RitardoMinimoCambio", "31")
	if w := post("restore", map[string]any{"session": session, "expected": cmp.Current.Data, "target": mixed, "heating_edit": edit}); w.Code != 409 {
		t.Fatal("mixed restore accepted", w.Code)
	}
	w = post("restore", map[string]any{"session": session, "expected": cmp.Current.Data, "target": draft.Data, "heating_edit": edit})
	if w.Code != 200 {
		t.Fatal("load", w.Code, w.Body.String())
	}
	var applied changeoverApplied
	json.Unmarshal(w.Body.Bytes(), &applied)
	if applied.Configuration.Heating == nil || !applied.Configuration.Heating.Enabled || *applied.Configuration.Heating.PeakMicroseconds != 1600 || *applied.Configuration.Heating.PeriodMilliseconds != 23 {
		t.Fatal("readback")
	}
	backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, applied.Backup))
	if e != nil {
		t.Fatal(e)
	}
	diff, e = config.CompareConfigurations(backup, before.Data)
	if e != nil || len(diff.Differences) > 0 {
		t.Fatal("backup differs", e)
	}
	back, e := c.RestoreConfiguration(ctx, session, applied.Configuration.Data, backup)
	if e != nil {
		t.Fatal("return original", e)
	}
	diff, e = config.CompareConfigurations(back.Configuration.Data, before.Data)
	if e != nil || len(diff.Differences) > 0 {
		t.Fatal("original differs", e)
	}
	for _, desired := range []any{map[string]any{}, map[string]any{"temperature_celsius": 51}, map[string]any{"peak_microseconds": 10001}, map[string]any{"period_milliseconds": 20}, map[string]any{"temperature_celsius": 1.5}, map[string]any{"unknown": true}} {
		if w := post("injector-heating", map[string]any{"data": before.Data, "desired": desired}); w.Code != 400 {
			t.Fatal("bad request accepted", desired, w.Code)
		}
	}
}
