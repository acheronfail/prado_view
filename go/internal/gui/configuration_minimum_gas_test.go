package gui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestMinimumGasFallbackHTTPStagesWithoutWriting(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	before, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || before.PetrolOperation.MinimumGas == nil || !before.PetrolOperation.MinimumGas.CanEdit {
		t.Fatal("missing fallback", e)
	}
	body, _ := json.Marshal(map[string]any{"data": before.Data, "desired": map[string]bool{"minimum_gas": true}})
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/petrol-operation", bytes.NewReader(body)))
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil || !candidate.PetrolOperation.MinimumGas.Enabled {
		t.Fatal("missing staged fallback", e)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.PetrolOperation.MinimumGas.Enabled || len(c.State().Actions) > 0 {
		t.Fatal("staging wrote to ECU", e)
	}
	cmp, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal("review failed", e)
	}
	loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, candidate.Data)
	if e != nil || !loaded.Configuration.PetrolOperation.MinimumGas.Enabled || loaded.Backup == "" {
		t.Fatal("load failed", e)
	}
}
