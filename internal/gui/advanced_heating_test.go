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

func advancedHeatingDemoController(t *testing.T) *Controller {
	t.Helper()
	d := newDemo()
	q := func(r uint16) config.Query { return config.Query{Record: r, Row: -1, Column: -1, Vector: true} }
	caps, _ := (configurationDemoSource{}).ReadParameter(194, -1, -1, true)
	caps[10] |= 2
	d.configuration = map[config.Query][]byte{q(194): caps, q(74): {232, 3, 244, 1}, q(192): {64, 0, 0, 0}}
	for i, b := range map[int][]byte{0: {232, 3}, 1: {88, 27}, 3: {136, 19}, 4: {232, 3}, 11: {141, 0}} {
		d.configuration[config.Query{Record: 241, Row: i, Column: -1}] = b
	}
	c, e := New(Options{DataDir: t.TempDir(), Open: func(string) (reader, error) { return d, nil }, Ports: func() ([]string, error) { return []string{"synthetic"}, nil }})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(c.Close)
	if e = c.Connect("serial", "synthetic"); e != nil {
		t.Fatal(e)
	}
	waitLive(t, c)
	c.mu.Lock()
	c.state.Simulated = true
	c.state.Source = "demo"
	c.mu.Unlock()
	return c
}
func TestAdvancedHeatingHTTPDraftReviewBackupRestoreAndReturn(t *testing.T) {
	c := advancedHeatingDemoController(t)
	session := c.State().Session
	ctx := context.Background()
	before, e := c.InspectConfiguration(ctx, session)
	if e != nil || before.Heating == nil || before.Heating.Advanced == nil || !before.Heating.Advanced.CanEdit {
		t.Fatal("advanced controls", e, before.Heating)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(desired any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(map[string]any{"data": before.Data, "desired": desired})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/injector-heating", bytes.NewReader(b)))
		return w
	}
	edit := config.HeatingEdit{Advanced: map[string]float64{"peak_microseconds": 1200, "hold_milliseconds": 8.1, "gas_temperature_celsius": 24, "petrol_minimum_milliseconds": 6.1, "pressure_maximum_bar": 1.2}}
	w := post(edit)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil {
		t.Fatal(e)
	}
	fresh, e := c.InspectConfiguration(ctx, session)
	cmp, _ := config.CompareConfigurations(before.Data, fresh.Data)
	if e != nil || len(cmp.Differences) != 0 || len(c.State().Actions) != 0 {
		t.Fatal("draft wrote settings", e)
	}
	review, e := c.CompareHeating(ctx, session, candidate.Data, edit)
	if e != nil || !review.Comparison.CanRestore {
		t.Fatal("advanced review", e, review.Comparison)
	}
	mixed := restoreFixture(t, candidate.Data, "Accensione-Cambio", "RitardoMinimoCambio", "31")
	if _, e := c.RestoreHeating(ctx, session, review.Current.Data, mixed, edit); e == nil {
		t.Fatal("mixed target accepted")
	}
	loaded, e := c.RestoreHeating(ctx, session, review.Current.Data, candidate.Data, edit)
	if e != nil || loaded.Configuration.Heating.Advanced.Values["peak_microseconds"] != 1200 {
		t.Fatal("advanced load", e)
	}
	original, e := os.ReadFile(filepath.Join(c.options.ExportDir, loaded.Backup))
	if e != nil {
		t.Fatal(e)
	}
	review, e = c.CompareConfiguration(ctx, session, original)
	if e != nil {
		t.Fatal(e)
	}
	restored, e := c.RestoreConfiguration(ctx, session, review.Current.Data, original)
	if e != nil || restored.Configuration.Heating.Advanced.Values["peak_microseconds"] != 1000 {
		t.Fatal("original return", e)
	}
	for _, bad := range []any{map[string]any{"advanced": nil}, map[string]any{"advanced": map[string]any{"peak_microseconds": nil}}, map[string]any{"advanced": map[string]any{"unknown": 1}}, map[string]any{"advanced": map[string]any{"peak_microseconds": "1000"}}, map[string]any{"advanced": map[string]any{"pressure_maximum_bar": 1.7}}} {
		if w := post(bad); w.Code != 400 {
			t.Fatal("invalid draft accepted", w.Code)
		}
	}
}
