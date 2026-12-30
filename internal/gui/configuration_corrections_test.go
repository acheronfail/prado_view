package gui

import (
	"github.com/acheronfail/prado_view/internal/config"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCorrectionDraftReviewRestoreAndBackup(t *testing.T) {
	for _, kind := range []string{"gas_pressure", "gas_temperature", "reducer_temperature"} {
		t.Run(kind, func(t *testing.T) {
			c := testController(t)
			defer c.Close()
			if e := c.Connect("demo", ""); e != nil {
				t.Fatal(e)
			}
			state := waitLive(t, c)
			current, e := c.InspectConfiguration(context.Background(), state.Session)
			if e != nil || len(current.Corrections) != 3 {
				t.Fatal("demo correction tables missing", e)
			}
			h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
			post := func(body any) *httptest.ResponseRecorder {
				b, _ := json.Marshal(body)
				r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/corrections", bytes.NewReader(b))
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				return w
			}
			index := 0
			value := 0.0
			if kind != "gas_pressure" {
				value = -3
			}
			w := post(map[string]any{"data": current.Data, "kind": kind, "edits": []map[string]any{{"index": index, "value": value}}})
			if w.Code != 200 {
				t.Fatal(w.Code, w.Body.String())
			}
			var candidate configurationView
			if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil || candidate.Session != "" || len(candidate.Corrections) != 3 {
				t.Fatal("bad correction draft", e)
			}
			fresh, e := c.InspectConfiguration(context.Background(), state.Session)
			if e != nil || !reflect.DeepEqual(fresh.Corrections, current.Corrections) || len(c.State().Actions) != 0 {
				t.Fatal("draft mutated ECU", e)
			}
			comparison, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
			if e != nil || !comparison.Comparison.CanRestore {
				t.Fatal("correction review failed", e)
			}
			if len(comparison.Comparison.Differences) != 1 || comparison.Comparison.Differences[0].Label == comparison.Comparison.Differences[0].Key {
				t.Fatal("correction review lacks engineering label", comparison.Comparison)
			}
			result, e := c.RestoreConfiguration(context.Background(), state.Session, comparison.Current.Data, candidate.Data)
			if e != nil || !reflect.DeepEqual(result.Configuration.Corrections, candidate.Corrections) {
				t.Fatal("correction restore failed", e)
			}
			backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, result.Backup))
			if e != nil {
				t.Fatal(e)
			}
			doc, e := config.OpenDocument(backup)
			if e != nil {
				t.Fatal(e)
			}
			if !reflect.DeepEqual(config.ReadCorrectionCurves(doc, nil), current.Corrections) {
				t.Fatal("original curves not backed up")
			}
			for _, edits := range []any{[]map[string]any{{"index": 0}}, []map[string]any{{"value": 0}}, []map[string]any{{"index": 0, "value": nil}}, []map[string]any{{"index": 0, "value": 0, "unknown": true}}, []map[string]any{{"index": 999, "value": 0}}, []map[string]any{{"index": 0, "value": 101}}} {
				if w := post(map[string]any{"data": current.Data, "kind": kind, "edits": edits}); w.Code != 400 {
					t.Fatal("invalid correction request accepted", w.Code, w.Body.String())
				}
			}
		})
	}
}

func TestCorrectionWorkspaceAfterSensorMigration(t *testing.T) {
	for _, selection := range [][2]byte{{2, 1}, {6, 2}} {
		t.Run(fmt.Sprintf("%d_%d", selection[0], selection[1]), func(t *testing.T) {
			c := testController(t)
			defer c.Close()
			if e := c.Connect("demo", ""); e != nil {
				t.Fatal(e)
			}
			state := waitLive(t, c)
			original, e := c.InspectConfiguration(context.Background(), state.Session)
			if e != nil {
				t.Fatal(e)
			}
			target, e := config.EditSensors(original.Data, config.SensorEdit{Reducer: &selection[0], Gas: &selection[1]})
			if e != nil {
				t.Fatal(e)
			}
			comparison, e := c.CompareConfiguration(context.Background(), state.Session, target)
			if e != nil || !comparison.Comparison.CanRestore {
				t.Fatal(e, comparison.Comparison)
			}
			selected, e := c.RestoreConfiguration(context.Background(), state.Session, comparison.Current.Data, target)
			if e != nil || len(selected.Configuration.Corrections) != 3 {
				t.Fatal("correction charts disappeared after sensor change", e)
			}
			for _, kind := range []string{"gas_temperature", "reducer_temperature"} {
				before, e := c.InspectConfiguration(context.Background(), state.Session)
				if e != nil {
					t.Fatal(e)
				}
				candidate, e := config.EditCorrections(before.Data, kind, []config.CorrectionEdit{{Index: 0, Value: -3}})
				if e != nil {
					t.Fatal(e)
				}
				doc, _ := config.OpenDocument(candidate)
				expected := config.ReadCorrectionCurves(doc, nil)
				comparison, e = c.CompareConfiguration(context.Background(), state.Session, candidate)
				if e != nil || !comparison.Comparison.CanRestore {
					t.Fatal("selected-curve correction review failed", e)
				}
				loaded, e := c.RestoreConfiguration(context.Background(), state.Session, comparison.Current.Data, candidate)
				if e != nil || !reflect.DeepEqual(loaded.Configuration.Corrections, expected) {
					t.Fatal("selected-curve correction readback differs", e)
				}
				backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, loaded.Backup))
				if e != nil {
					t.Fatal(e)
				}
				backupDoc, e := config.OpenDocument(backup)
				if e != nil || !reflect.DeepEqual(config.ReadCorrectionCurves(backupDoc, nil), before.Corrections) {
					t.Fatal("backup lost original selected-curve tables", e)
				}
			}
			comparison, e = c.CompareConfiguration(context.Background(), state.Session, original.Data)
			if e != nil || !comparison.Comparison.CanRestore {
				t.Fatal("original configuration review failed", e)
			}
			restored, e := c.RestoreConfiguration(context.Background(), state.Session, comparison.Current.Data, original.Data)
			if e != nil || !reflect.DeepEqual(restored.Configuration.Corrections, original.Corrections) {
				t.Fatal("original correction tables not restored", e)
			}
		})
	}
}

func TestPressureAxisHTTPReviewLoadBackupAndReturn(t *testing.T) {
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
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(kind string, axes any, edits any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(map[string]any{"data": original.Data, "kind": kind, "axes": axes, "edits": edits})
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/corrections", bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	pressure := original.Corrections[0]
	first := int(*pressure.Points[0].X*1000) + 2
	working := int(*pressure.Points[11].X*1000) + 2
	axes := []map[string]any{{"index": 0, "mbar": first}, {"index": 11, "mbar": working}}
	w := post("gas_pressure", axes, []map[string]any{{"index": 0, "value": -2}})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var draft configurationView
	if err = json.Unmarshal(w.Body.Bytes(), &draft); err != nil {
		t.Fatal(err)
	}
	if draft.Session != "" || len(c.State().Actions) != 0 {
		t.Fatal("staging wrote to ECU")
	}
	fresh, err := c.InspectConfiguration(context.Background(), session)
	if err != nil || !bytes.Equal(fresh.Data, original.Data) {
		t.Fatal("draft mutated source", err)
	}
	review, err := c.CompareConfiguration(context.Background(), session, draft.Data)
	if err != nil || !review.Comparison.CanRestore || len(review.Comparison.Differences) != 3 {
		t.Fatal("combined review", review.Comparison, err)
	}
	loaded, err := c.RestoreConfiguration(context.Background(), session, review.Current.Data, draft.Data)
	if err != nil || !reflect.DeepEqual(loaded.Configuration.Corrections, draft.Corrections) {
		t.Fatal("axis readback", err)
	}
	backup, err := os.ReadFile(filepath.Join(c.options.ExportDir, loaded.Backup))
	if err != nil {
		t.Fatal(err)
	}
	backupDoc, _ := config.OpenDocument(backup)
	if !reflect.DeepEqual(config.ReadCorrectionCurves(backupDoc, nil), original.Corrections) {
		t.Fatal("original axes/coefficients not backed up")
	}
	for _, bad := range []any{[]map[string]any{{"index": 0}}, []map[string]any{{"mbar": 500}}, []map[string]any{{"index": 0, "mbar": nil}}, []map[string]any{{"index": 0, "mbar": 500.1}}, []map[string]any{{"index": 0, "mbar": 0}}, []map[string]any{{"index": 15, "mbar": 500}}, []map[string]any{{"index": 0, "mbar": 500, "extra": true}}} {
		if w := post("gas_pressure", bad, nil); w.Code != 400 {
			t.Fatal("malformed axis request accepted", w.Code, w.Body.String())
		}
	}
	if w := post("gas_temperature", axes, nil); w.Code != 400 {
		t.Fatal("unestablished temperature axis editing accepted")
	}
	review, err = c.CompareConfiguration(context.Background(), session, original.Data)
	if err != nil || !review.Comparison.CanRestore {
		t.Fatal("return review", err)
	}
	restored, err := c.RestoreConfiguration(context.Background(), session, review.Current.Data, original.Data)
	if err != nil || !reflect.DeepEqual(restored.Configuration.Corrections, original.Corrections) {
		t.Fatal("original axes not restored", err)
	}
}

func TestTemperatureAxisHTTPBackupReadbackAndReturn(t *testing.T) {
	for _, selector := range []byte{0, 70} {
		t.Run(fmt.Sprint(selector), func(t *testing.T) {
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
			baseline := original
			if selector != 0 {
				reducer, gas := selector&31, selector>>5
				target, err := config.EditSensors(original.Data, config.SensorEdit{Reducer: &reducer, Gas: &gas})
				if err != nil {
					t.Fatal(err)
				}
				review, err := c.CompareConfiguration(context.Background(), session, target)
				if err != nil {
					t.Fatal(err)
				}
				loaded, err := c.RestoreConfiguration(context.Background(), session, review.Current.Data, target)
				if err != nil {
					t.Fatal(err)
				}
				baseline = loaded.Configuration
			}
			for _, kind := range []string{"gas_temperature", "reducer_temperature"} {
				current, err := c.InspectConfiguration(context.Background(), session)
				if err != nil {
					t.Fatal(err)
				}
				var curve config.CorrectionCurve
				for _, v := range current.Corrections {
					if v.Kind == kind {
						curve = v
					}
				}
				requested := 0
				found := false
				for _, v := range curve.AxisValues {
					if v.Value > int(*curve.Points[3].X) && v.Value < int(*curve.Points[5].X) && v.Stored > int(*curve.Points[3].X) && v.Stored < int(*curve.Points[5].X) && v.Stored != int(*curve.Points[4].X) {
						requested = v.Value
						found = true
						break
					}
				}
				if !found {
					t.Fatal("no reversible interior axis edit")
				}
				h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
				post := func(body any) *httptest.ResponseRecorder {
					b, _ := json.Marshal(body)
					w := httptest.NewRecorder()
					h.ServeHTTP(w, httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/corrections", bytes.NewReader(b)))
					return w
				}
				w := post(map[string]any{"data": current.Data, "kind": kind, "temperature_axes": []map[string]any{{"index": 4, "celsius": requested}}, "edits": []map[string]any{{"index": 0, "value": -2}}})
				if w.Code != 200 {
					t.Fatal(w.Code, w.Body.String())
				}
				var draft configurationView
				if err = json.Unmarshal(w.Body.Bytes(), &draft); err != nil {
					t.Fatal(err)
				}
				fresh, err := c.InspectConfiguration(context.Background(), session)
				if err != nil || !bytes.Equal(fresh.Data, current.Data) {
					t.Fatal("staging changed ECU", err)
				}
				review, err := c.CompareConfiguration(context.Background(), session, draft.Data)
				if err != nil || !review.Comparison.CanRestore || len(review.Comparison.Differences) != 2 {
					t.Fatal("temperature-axis review", review.Comparison, err)
				}
				for _, difference := range review.Comparison.Differences {
					if difference.Label == difference.Key {
						t.Fatal("axis review uses an opaque file key", difference)
					}
					if strings.HasPrefix(difference.Key, "Rif") && (!strings.Contains(difference.Before, "°C") || !strings.Contains(difference.After, "°C")) {
						t.Fatal("axis review lacks engineering units", difference)
					}
				}
				loaded, err := c.RestoreConfiguration(context.Background(), session, review.Current.Data, draft.Data)
				if err != nil || !reflect.DeepEqual(loaded.Configuration.Corrections, draft.Corrections) {
					t.Fatal("axis preview/readback mismatch", err)
				}
				backup, err := os.ReadFile(filepath.Join(c.options.ExportDir, loaded.Backup))
				if err != nil {
					t.Fatal(err)
				}
				backupDoc, _ := config.OpenDocument(backup)
				if !reflect.DeepEqual(config.ReadCorrectionCurves(backupDoc, nil), current.Corrections) {
					t.Fatal("backup lost original temperature axes")
				}
				for _, axes := range []any{[]map[string]any{{"index": 4}}, []map[string]any{{"celsius": 20}}, []map[string]any{{"index": 4, "celsius": nil}}, []map[string]any{{"index": 4, "celsius": 20.5}}, []map[string]any{{"index": 0, "celsius": 20}}, []map[string]any{{"index": 9, "celsius": 20}}, []map[string]any{{"index": 4, "celsius": requested, "extra": true}}, []map[string]any{{"index": 4, "celsius": requested}, {"index": 4, "celsius": requested}}} {
					if w := post(map[string]any{"data": current.Data, "kind": kind, "temperature_axes": axes}); w.Code != 400 {
						t.Fatal("invalid temperature-axis request accepted", w.Code, w.Body.String())
					}
				}
			}
			review, err := c.CompareConfiguration(context.Background(), session, baseline.Data)
			if err != nil {
				t.Fatal(err)
			}
			restored, err := c.RestoreConfiguration(context.Background(), session, review.Current.Data, baseline.Data)
			if err != nil || !reflect.DeepEqual(restored.Configuration.Corrections, baseline.Corrections) {
				t.Fatal("original temperature axes not restored", err)
			}
		})
	}
}
