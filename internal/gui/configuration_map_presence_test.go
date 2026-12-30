package gui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/acheronfail/prado_view/internal/config"
)

func TestMAPPresenceHTTPReviewBackupLoadAndReturn(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	session := waitLive(t, c).Session
	original, err := c.InspectConfiguration(context.Background(), session)
	if err != nil || original.Pressure == nil || original.Pressure.MAP == nil || !original.Pressure.MAP.Present {
		t.Fatal("demo MAP control unavailable", err)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/pressure", bytes.NewReader(b)))
		return w
	}
	combined := post(map[string]any{"data": original.Data, "map_present": false, "working_mbar": 970})
	if combined.Code != 200 {
		t.Fatal(combined.Code, combined.Body.String())
	}
	var mixed configurationView
	if err = json.Unmarshal(combined.Body.Bytes(), &mixed); err != nil || mixed.Pressure.MAP.Present || mixed.Pressure.Working != 970 {
		t.Fatal("combined MAP/pressure draft", err)
	}
	for _, present := range []bool{false, true} {
		current, err := c.InspectConfiguration(context.Background(), session)
		if err != nil {
			t.Fatal(err)
		}
		count := len(c.State().Actions)
		w := post(map[string]any{"data": current.Data, "map_present": present})
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
		var draft configurationView
		if err = json.Unmarshal(w.Body.Bytes(), &draft); err != nil {
			t.Fatal(err)
		}
		fresh, err := c.InspectConfiguration(context.Background(), session)
		if err != nil || !bytes.Equal(fresh.Data, current.Data) || len(c.State().Actions) != count {
			t.Fatal("MAP staging mutated ECU", err)
		}
		review, err := c.CompareConfiguration(context.Background(), session, draft.Data)
		if err != nil || !review.Comparison.CanRestore || len(review.Comparison.Differences) != 1 || review.Comparison.Differences[0].Label != "MAP sensor" {
			t.Fatal("MAP comparison", review.Comparison, err)
		}
		result, err := c.RestoreConfiguration(context.Background(), session, review.Current.Data, draft.Data)
		if err != nil || result.Configuration.Pressure == nil || result.Configuration.Pressure.MAP == nil || result.Configuration.Pressure.MAP.Present != present {
			t.Fatal("MAP complete readback failed", err)
		}
		if result.Configuration.Injector == nil || result.Configuration.Engine == nil || result.Configuration.Map == nil || len(result.Configuration.Corrections) != mapCurveCount(present) || result.Configuration.Transients == nil {
			t.Fatal("MAP mode hid existing workspaces")
		}
		if (len(result.Configuration.Injector.Options) > 0) != present {
			t.Fatal("injector reset capability broadened without native evidence")
		}
		backup, err := os.ReadFile(filepath.Join(c.options.ExportDir, result.Backup))
		if err != nil {
			t.Fatal(err)
		}
		doc, _ := config.OpenDocument(backup)
		backed, err := config.ReadPressureSetup(doc, nil)
		if err != nil || !reflect.DeepEqual(backed, *current.Pressure) {
			t.Fatal("original MAP/pressure not backed up", err)
		}
	}
	final, err := c.InspectConfiguration(context.Background(), session)
	if err != nil || !reflect.DeepEqual(final.Pressure, original.Pressure) {
		t.Fatal("original MAP/pressure not restored", err)
	}
	for _, body := range []any{map[string]any{"data": original.Data, "map_present": nil}, map[string]any{"data": original.Data, "map_present": "yes"}, map[string]any{"data": original.Data, "map_present": false, "extra": true}} {
		if w := post(body); w.Code != 400 {
			t.Fatal("invalid MAP request accepted", w.Code)
		}
	}
}

func mapCurveCount(present bool) int {
	if present {
		return 3
	}
	return 4
}
