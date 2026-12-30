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

func TestGasTemperatureHTTPChangeoverReviewAndReturn(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	before, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || before.GasTemperatureChangeover == nil {
		t.Fatal("gas setting missing", e)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	enabled := true
	threshold := 21
	body, _ := json.Marshal(map[string]any{"data": before.Data, "desired": config.ChangeoverEdit{Speed: before.Changeover.Speed, Delay: before.Changeover.Delay, GasTemperatureEnabled: &enabled, GasTemperatureCelsius: &threshold}})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/changeover", bytes.NewReader(body)))
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var target configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &target); e != nil {
		t.Fatal(e)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.GasTemperatureChangeover.Enabled || len(c.State().Actions) != 0 {
		t.Fatal("draft wrote ECU", e)
	}
	cmp, e := c.CompareConfiguration(context.Background(), state.Session, target.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal(cmp.Comparison, e)
	}
	loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, target.Data)
	if e != nil || !loaded.Configuration.GasTemperatureChangeover.Enabled {
		t.Fatal("mode did not load", e)
	}
	backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, loaded.Backup))
	if e != nil {
		t.Fatal(e)
	}
	cmp, e = c.CompareConfiguration(context.Background(), state.Session, backup)
	if e != nil {
		t.Fatal(e)
	}
	returned, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, backup)
	if e != nil || returned.Configuration.GasTemperatureChangeover.Enabled {
		t.Fatal("original not restored", e)
	}
}
