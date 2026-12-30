package gui

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/acheronfail/prado_view/internal/config"
)

func TestStagedChangeoverHTTPSelectedCurveAndSavedFileEditing(t *testing.T) {
	for _, gas := range []byte{0, 1, 2} {
		t.Run(fmt.Sprint(gas), func(t *testing.T) {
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
			sensorData, e := config.EditSensorSetup(before.Data, "gas", gas)
			if e != nil {
				t.Fatal(e)
			}
			if gas != 0 {
				cmp, e := c.CompareConfiguration(context.Background(), state.Session, sensorData)
				if e != nil || !cmp.Comparison.CanRestore {
					t.Fatal(e)
				}
				loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, sensorData)
				if e != nil {
					t.Fatal(e)
				}
				before = loaded.Configuration
			}
			if before.CylinderTransition == nil || before.Changeover == nil || before.Changeover.Temperature == nil || len(before.TemperatureOptions) != 161 || fieldValue(before, "Reducer temperature") == nil {
				t.Fatal("selected-curve changeover controls missing")
			}
			h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
			post := func(body any) *httptest.ResponseRecorder {
				b, _ := json.Marshal(body)
				r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/changeover", bytes.NewReader(b))
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				return w
			}
			w := post(map[string]any{"data": before.Data, "desired": map[string]any{"speed": before.Changeover.Speed, "delay": before.Changeover.Delay, "temperature_celsius": 80, "transition_injections": 9, "overlap_milliseconds": 2000, "start_stop": true, "warm_start": map[string]any{"enabled": true, "temperature_celsius": 47}}})
			if w.Code != 200 {
				t.Fatal(w.Code, w.Body.String())
			}
			var candidate configurationView
			if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil || candidate.StartStop == nil || !candidate.StartStop.Enabled || candidate.Overlap == nil || candidate.Overlap.Milliseconds != 2000 || candidate.CylinderTransition == nil || candidate.CylinderTransition.Injections != 9 || candidate.Changeover == nil || candidate.Changeover.Temperature == nil || candidate.Session != "" || candidate.WarmStart == nil || !candidate.WarmStart.Enabled {
				t.Fatal("saved-file changeover editor missing", e)
			}
			fresh, e := c.InspectConfiguration(context.Background(), state.Session)
			if e != nil || fresh.StartStop == nil || fresh.StartStop.Enabled != before.StartStop.Enabled || fresh.CylinderTransition == nil || fresh.CylinderTransition.Injections != before.CylinderTransition.Injections || *fresh.Changeover.Temperature != *before.Changeover.Temperature || fresh.WarmStart == nil || fresh.WarmStart.Enabled != before.WarmStart.Enabled {
				t.Fatal("staging changed live settings", e)
			}
			cmp, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
			if e != nil || !cmp.Comparison.CanRestore {
				t.Fatal("selected changeover review failed", e)
			}
			labels := map[string]bool{}
			for _, d := range cmp.Comparison.Differences {
				labels[d.Label] = true
				if d.Label == "Vehicle options" && (!strings.Contains(d.Before, "Warm start: Off") || !strings.Contains(d.Before, "Start & Stop: Off") || !strings.Contains(d.After, "Warm start: On") || !strings.Contains(d.After, "Start & Stop: On")) {
					t.Fatal("combined flags lost their meaning", d)
				}
			}
			if !labels["Petrol/gas overlap"] || !labels["Injections between cylinders"] || !labels["Vehicle options"] || !labels["Warm-start temperature"] {
				t.Fatal("changeover review labels missing", labels, before.Overlap)
			}
			loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, candidate.Data)
			if e != nil || loaded.Configuration.StartStop == nil || !loaded.Configuration.StartStop.Enabled || loaded.Configuration.Overlap == nil || loaded.Configuration.Overlap.Milliseconds != 2000 || loaded.Configuration.CylinderTransition == nil || loaded.Configuration.CylinderTransition.Injections != 9 || fieldValue(loaded.Configuration, "Reducer temperature") == nil || *loaded.Configuration.Changeover.Temperature != *candidate.Changeover.Temperature || loaded.Configuration.WarmStart == nil || loaded.Configuration.WarmStart.Temperature.Raw != candidate.WarmStart.Temperature.Raw || !loaded.Configuration.WarmStart.Enabled {
				t.Fatal("selected changeover readback differs", e)
			}
			backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, loaded.Backup))
			if e != nil {
				t.Fatal(e)
			}
			cmp, e = c.CompareConfiguration(context.Background(), state.Session, backup)
			if e != nil || !cmp.Comparison.CanRestore {
				t.Fatal(e)
			}
			if _, e = c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, backup); e != nil {
				t.Fatal("baseline not restored", e)
			}
			for _, desired := range []any{map[string]any{"speed": 1600, "delay": 30, "start_stop": 1}, map[string]any{"speed": 1600, "delay": 30, "overlap_milliseconds": -20}, map[string]any{"speed": 1600, "delay": 30, "overlap_milliseconds": 1}, map[string]any{"speed": 1600, "delay": 30, "overlap_milliseconds": 2020}, map[string]any{"speed": 1600, "delay": 30, "overlap_milliseconds": 20.5}, map[string]any{"speed": 1600, "delay": 30, "transition_injections": -1}, map[string]any{"speed": 1600, "delay": 30, "transition_injections": 16}, map[string]any{"speed": 1600, "delay": 30, "transition_injections": 1.5}, map[string]any{"speed": 1600, "delay": 30, "warm_start": map[string]any{"enabled": true, "temperature_celsius": 71}}, map[string]any{"speed": 1600, "delay": 30, "warm_start": map[string]any{"enabled": false, "temperature_celsius": 47}}, map[string]any{"speed": 1600, "delay": 30, "warm_start": map[string]any{}}, nil, map[string]any{}, map[string]any{"speed": 1600, "delay": 30, "temperature_celsius": 121}, map[string]any{"speed": 1600, "delay": 30, "temperature_celsius": -41}, map[string]any{"speed": 1600, "delay": 30, "temperature_celsius": 80, "unknown": true}} {
				if w := post(map[string]any{"data": before.Data, "desired": desired}); w.Code != 400 {
					t.Fatal("invalid staged changeover accepted", w.Code, w.Body.String())
				}
			}
		})
	}
}
