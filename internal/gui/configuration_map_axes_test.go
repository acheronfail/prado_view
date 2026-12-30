package gui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestMapAxesHTTPReviewBackupAndReturn(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	before, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || before.Map == nil {
		t.Fatal("missing live settings", e)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(body []byte) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/map-axes", bytes.NewReader(body)))
		return w
	}
	for _, desired := range []string{`null`, `{}`, `{"rpm:0":null}`, `{"rpm:0":199}`, `{"time:0":2.001}`, `{"rpm:01":500}`, `{"unknown":1}`, `{"rpm_max":199}`, `{"rpm_max":6000.5}`, `{"time_max":4}`, `{"time_max":31}`, `{"time_max":null}`} {
		body, _ := json.Marshal(map[string]any{"data": before.Data, "desired": json.RawMessage(desired)})
		if w := post(body); w.Code != 400 {
			t.Fatal("bad request accepted", desired, w.Code)
		}
	}
	body, _ := json.Marshal(map[string]any{"data": before.Data, "desired": map[string]float64{"rpm:0": 400, "time:0": 0, "time:3": 3.51}})
	w := post(body)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil {
		t.Fatal(e)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.Map.RPM[0] != before.Map.RPM[0] || fresh.Map.PetrolRaw[0] != before.Map.PetrolRaw[0] || len(c.State().Actions) != 0 {
		t.Fatal("draft wrote to ECU", e)
	}
	cmp, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal(cmp.Comparison, e)
	}
	loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, candidate.Data)
	if e != nil || loaded.Configuration.Map == nil || loaded.Configuration.Map.RPM[0] != 400 || loaded.Configuration.Map.PetrolRaw[0] != 0 {
		t.Fatal("map axes not loaded", e)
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
	if e != nil || returned.Configuration.Map == nil || returned.Configuration.Map.RPM[0] != before.Map.RPM[0] || returned.Configuration.Map.PetrolRaw[0] != before.Map.PetrolRaw[0] {
		t.Fatal("original axes not restored", e)
	}
}

func TestMapAxisInterpolationHTTPStaging(t *testing.T) {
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
	body, _ := json.Marshal(map[string]any{"data": before.Data, "desired": map[string]float64{"rpm_max": 200, "time_max": 18, "time:0": 1.51}})
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/map-axes", bytes.NewReader(body)))
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil {
		t.Fatal(e)
	}
	if candidate.Map == nil || candidate.Map.RPM[0] != 16 || candidate.Map.RPM[11] != 200 || candidate.Map.PetrolRaw[0] != 590 {
		t.Fatal("generated draft mismatch", candidate.Map)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.Map.RPM[0] != before.Map.RPM[0] || len(c.State().Actions) != 0 {
		t.Fatal("interpolation staging wrote to ECU", e)
	}
	cmp, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal("generated axes cannot be reviewed", e, cmp.Comparison)
	}
}
