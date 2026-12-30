package gui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/acheronfail/prado_view/internal/config"
)

func TestRailPressureHTTPReviewBackupReadbackAndReturn(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	session := waitLive(t, c).Session
	original, err := c.InspectConfiguration(context.Background(), session)
	if err != nil {
		t.Fatal(err)
	}
	target, err := config.EditMAPPresence(original.Data, false)
	if err != nil {
		t.Fatal(err)
	}
	review, err := c.CompareConfiguration(context.Background(), session, target)
	if err != nil {
		t.Fatal(err)
	}
	absent, err := c.RestoreConfiguration(context.Background(), session, review.Current.Data, target)
	if err != nil {
		t.Fatal(err)
	}
	find := func(curves []config.CorrectionCurve) *config.CorrectionCurve {
		for _, curve := range curves {
			if curve.Kind == "rail_pressure" {
				return &curve
			}
		}
		return nil
	}
	baseline := find(absent.Configuration.Corrections)
	if baseline == nil || len(baseline.Points) != 12 || baseline.ValueUnit != "bar" || baseline.Unit != "ms" {
		t.Fatal("demo rail table unavailable")
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(data []byte, edits any) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]any{"data": data, "kind": "rail_pressure", "edits": edits})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/corrections", bytes.NewReader(body)))
		return w
	}
	w := post(absent.Configuration.Data, []map[string]any{{"index": 0, "value": 0}, {"index": 11, "value": 1.001}})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var draft configurationView
	if err = json.Unmarshal(w.Body.Bytes(), &draft); err != nil {
		t.Fatal(err)
	}
	if curve := find(draft.Corrections); curve == nil || curve.Points[0].Value != 0 || curve.Points[11].Value != 1 {
		t.Fatal("rail draft scale/zero mismatch", curve)
	}
	fresh, err := c.InspectConfiguration(context.Background(), session)
	if err != nil || !reflect.DeepEqual(find(fresh.Corrections), baseline) {
		t.Fatal("threshold staging wrote to ECU", err)
	}
	review, err = c.CompareConfiguration(context.Background(), session, draft.Data)
	if err != nil || !review.Comparison.CanRestore || len(review.Comparison.Differences) != 2 {
		t.Fatal("rail threshold review", review.Comparison, err)
	}
	for _, difference := range review.Comparison.Differences {
		if !strings.HasPrefix(difference.Label, "Low rail pressure · ") || !strings.Contains(difference.After, "bar") {
			t.Fatal("threshold review lacks units", difference)
		}
	}
	result, err := c.RestoreConfiguration(context.Background(), session, review.Current.Data, draft.Data)
	if err != nil || !reflect.DeepEqual(result.Configuration.Corrections, draft.Corrections) {
		t.Fatal("threshold readback", err)
	}
	backup, err := os.ReadFile(filepath.Join(c.options.ExportDir, result.Backup))
	if err != nil {
		t.Fatal(err)
	}
	doc, _ := config.OpenDocument(backup)
	if !reflect.DeepEqual(find(config.ReadCorrectionCurves(doc, nil)), baseline) {
		t.Fatal("original thresholds not backed up")
	}
	for _, edits := range []any{[]map[string]any{{"index": 0, "value": -1}}, []map[string]any{{"index": 0, "value": 12.001}}, []map[string]any{{"index": 12, "value": 1}}, []map[string]any{{"index": 0, "value": nil}}} {
		if w := post(absent.Configuration.Data, edits); w.Code != 400 {
			t.Fatal("invalid threshold request accepted", w.Code)
		}
	}
	review, err = c.CompareConfiguration(context.Background(), session, backup)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := c.RestoreConfiguration(context.Background(), session, review.Current.Data, backup)
	if err != nil || !reflect.DeepEqual(find(restored.Configuration.Corrections), baseline) {
		t.Fatal("original threshold table not restored", err)
	}
	review, err = c.CompareConfiguration(context.Background(), session, original.Data)
	if err != nil {
		t.Fatal(err)
	}
	fitted, err := c.RestoreConfiguration(context.Background(), session, review.Current.Data, original.Data)
	if err != nil || find(fitted.Configuration.Corrections) != nil {
		t.Fatal("inactive rail table exposed with fitted MAP", err)
	}
}
