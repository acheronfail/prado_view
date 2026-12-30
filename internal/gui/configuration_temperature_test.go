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
	"testing"
)

func TestTemperatureDraftReviewRestoreAndBackup(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	current, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || current.Temperature == nil || current.Temperature.Low == nil || current.Temperature.High == nil {
		t.Fatal("demo temperature missing", e)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/temperature", bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	on := true
	low := -10
	high := 129
	desired := config.TemperatureEdit{LowEnabled: &on, LowCelsius: &low, HighCelsius: &high}
	w := post(map[string]any{"data": current.Data, "desired": desired})
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil || candidate.Temperature == nil || candidate.Temperature.Low == nil || candidate.Temperature.High == nil {
		t.Fatal("bad draft", e)
	}
	if !candidate.Temperature.Low.Enabled || candidate.Temperature.High.Celsius != 130 || candidate.Session != "" {
		t.Fatal("incorrect draft quantisation", candidate.Temperature)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || !reflect.DeepEqual(fresh.Temperature, current.Temperature) || len(c.State().Actions) != 0 {
		t.Fatal("draft mutated ECU", e)
	}
	comparison, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !comparison.Comparison.CanRestore {
		t.Fatal("temperature review failed", e)
	}
	lowSeen, highSeen := false, false
	for _, d := range comparison.Comparison.Differences {
		if d.Label == "Petrol fallback · low gas temperature" {
			lowSeen = d.Before == "Off"
		}
		if d.Label == "High gas temperature diagnosis" {
			highSeen = d.Before == "140 °C" && d.After == "130 °C"
		}
	}
	if !lowSeen || !highSeen {
		t.Fatal("missing engineering comparison", comparison.Comparison)
	}
	result, e := c.RestoreConfiguration(context.Background(), state.Session, comparison.Current.Data, candidate.Data)
	if e != nil || !reflect.DeepEqual(result.Configuration.Temperature, candidate.Temperature) {
		t.Fatal("temperature restore failed", e)
	}
	backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, result.Backup))
	if e != nil {
		t.Fatal(e)
	}
	doc, e := config.OpenDocument(backup)
	if e != nil {
		t.Fatal(e)
	}
	original, e := config.ReadTemperatureSetup(doc, nil)
	if e != nil || !reflect.DeepEqual(original, *current.Temperature) {
		t.Fatal("original temperatures not backed up", e)
	}
	for _, body := range []any{map[string]any{"data": current.Data}, map[string]any{"data": current.Data, "desired": nil}, map[string]any{"data": current.Data, "desired": map[string]any{}}, map[string]any{"data": current.Data, "desired": map[string]any{"low_enabled": false, "low_celsius": 0}}, map[string]any{"data": current.Data, "desired": map[string]any{"high_celsius": 109}}, map[string]any{"data": current.Data, "desired": map[string]any{"high_celsius": 120, "unknown": true}}} {
		if w := post(body); w.Code != 400 {
			t.Fatal("invalid temperature request accepted", w.Code, w.Body.String())
		}
	}
}

func TestTemperatureControlsRemainAvailableAfterSensorMigration(t *testing.T) {
	for _, selection := range [][2]byte{{1, 0}, {2, 1}} {
		t.Run(fmt.Sprintf("%d_%d", selection[0], selection[1]), func(t *testing.T) {
			c := testController(t)
			defer c.Close()
			if e := c.Connect("demo", ""); e != nil {
				t.Fatal(e)
			}
			state := waitLive(t, c)
			before, e := c.InspectConfiguration(context.Background(), state.Session)
			if e != nil {
				t.Fatal(e)
			}
			sensors, e := config.EditSensors(before.Data, config.SensorEdit{Reducer: &selection[0], Gas: &selection[1]})
			if e != nil {
				t.Fatal(e)
			}
			comparison, e := c.CompareConfiguration(context.Background(), state.Session, sensors)
			if e != nil || !comparison.Comparison.CanRestore {
				t.Fatal(e, comparison.Comparison)
			}
			selected, e := c.RestoreConfiguration(context.Background(), state.Session, comparison.Current.Data, sensors)
			if e != nil || selected.Configuration.Temperature == nil || selected.Configuration.Temperature.Low == nil || selected.Configuration.Temperature.High == nil {
				t.Fatal("temperature controls disappeared after sensor change", e)
			}
			if selection[0] == 1 && (selected.Configuration.Temperature.Low.CanDisable || !selected.Configuration.Temperature.Low.Enabled || selected.Configuration.Temperature.Low.Celsius != -38) {
				t.Fatal("unrepresentable off state was misreported", selected.Configuration.Temperature.Low)
			}
			high := 129
			edit := config.TemperatureEdit{HighCelsius: &high}
			if selection[0] != 1 {
				low := -10
				on := true
				edit.LowEnabled = &on
				edit.LowCelsius = &low
			}
			target, e := config.EditTemperatureSetup(selected.Configuration.Data, edit)
			if e != nil {
				t.Fatal(e)
			}
			expectedDoc, _ := config.OpenDocument(target)
			expected, e := config.ReadTemperatureSetup(expectedDoc, nil)
			if e != nil {
				t.Fatal(e)
			}
			comparison, e = c.CompareConfiguration(context.Background(), state.Session, target)
			if e != nil || !comparison.Comparison.CanRestore {
				t.Fatal("selected-curve temperature review failed", e)
			}
			loaded, e := c.RestoreConfiguration(context.Background(), state.Session, comparison.Current.Data, target)
			if e != nil || !reflect.DeepEqual(loaded.Configuration.Temperature, &expected) {
				t.Fatal("selected-curve temperature load differs from draft", e)
			}
			comparison, e = c.CompareConfiguration(context.Background(), state.Session, before.Data)
			if e != nil || !comparison.Comparison.CanRestore {
				t.Fatal("baseline comparison failed", e)
			}
			original, e := c.RestoreConfiguration(context.Background(), state.Session, comparison.Current.Data, before.Data)
			if e != nil || !reflect.DeepEqual(original.Configuration.Temperature, before.Temperature) {
				t.Fatal("original sensor thresholds not restored", e)
			}
		})
	}
}
