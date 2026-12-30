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

func TestChangeoverEndpointSavesBackupAndRejectsStaleDraft(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	state := waitLive(t, c)
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(data string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/apply", bytes.NewBufferString(data))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, body := range []string{`{}`, `{"session":"` + state.Session + `","expected":{"speed":1500,"delay":20},"desired":{"speed":0,"delay":20}}`, `{"session":"` + state.Session + `","expected":{"speed":1500,"delay":20},"desired":{"speed":1500,"delay":20},"unknown":true}`} {
		if w := post(body); w.Code != 400 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	if w := post(`{"session":"stale","expected":{"speed":1500,"delay":20},"desired":{"speed":1651,"delay":25}}`); w.Code != 409 {
		t.Fatal(w.Code)
	}
	body := `{"session":"` + state.Session + `","expected":{"speed":1500,"delay":20},"desired":{"speed":1651,"delay":25}}`
	w := post(body)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var applied changeoverApplied
	if err := json.Unmarshal(w.Body.Bytes(), &applied); err != nil {
		t.Fatal(err)
	}
	if applied.Configuration.Changeover == nil || !(config.Changeover{Speed: 1651, Delay: 25}).Matches(*applied.Configuration.Changeover) {
		t.Fatal(applied.Configuration.Changeover)
	}
	if c.State().Recording {
		t.Fatal("configuration edit started recording")
	}
	backup, err := os.ReadFile(filepath.Join(c.options.ExportDir, applied.Backup))
	if err != nil {
		t.Fatal(err)
	}
	before, err := projectConfiguration(backup, "backup.ml8", "file", "", nil)
	if err != nil || *fieldValue(before, "Engine speed") != "1500" || *fieldValue(before, "Petrol-to-gas delay") != "20" || before.Changeover == nil || before.Changeover.Speed != 1500 || before.Changeover.Delay != 20 {
		t.Fatal(before.Changeover, err)
	}
	if w = post(body); w.Code != 409 {
		t.Fatal("stale edit accepted", w.Code)
	}
	for _, a := range c.State().Actions {
		if a.Kind == "configuration_action" && a.Result == "verified" && a.Backup != "" {
			return
		}
	}
	t.Fatal("missing durable configuration action")
}

func TestReducerTemperatureDemoApplyAndBackup(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	state := waitLive(t, c)
	view, err := c.InspectConfiguration(context.Background(), state.Session)
	if err != nil {
		t.Fatal(err)
	}
	if view.Changeover == nil || view.Changeover.Temperature == nil || *view.Changeover.Temperature != 117 || len(view.TemperatureOptions) != 161 {
		t.Fatal(view.Changeover, len(view.TemperatureOptions))
	}
	desired := *view.Changeover
	raw := uint16(110)
	desired.Temperature = &raw
	result, err := c.ApplyChangeover(context.Background(), state.Session, *view.Changeover, desired)
	if err != nil {
		t.Fatal(err)
	}
	if *fieldValue(result.Configuration, "Reducer temperature") != "31" || *result.Configuration.Changeover.Temperature != 110 {
		t.Fatal(result.Configuration)
	}
	data, err := os.ReadFile(filepath.Join(c.options.ExportDir, result.Backup))
	if err != nil {
		t.Fatal(err)
	}
	before, err := projectConfiguration(data, "backup.ml8", "file", "", nil)
	if err != nil || *fieldValue(before, "Reducer temperature") != "28" || len(before.TemperatureOptions) != 161 {
		t.Fatal(fieldValue(before, "Reducer temperature"), len(before.TemperatureOptions), err)
	}
	// An older client changing delay must preserve the newly applied temperature.
	older := config.Changeover{Speed: desired.Speed, Delay: desired.Delay}
	next := older
	next.Delay++
	result, err = c.ApplyChangeover(context.Background(), state.Session, older, next)
	if err != nil || *result.Configuration.Changeover.Temperature != 110 {
		t.Fatal(result.Configuration.Changeover, err)
	}
}
