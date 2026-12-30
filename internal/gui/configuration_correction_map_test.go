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

func TestCorrectionMapProjectionRequiresEveryLiveRow(t *testing.T) {
	r := configurationFixture(t)
	live, e := projectConfiguration(r.Data, "live.ml8", "ecu", "test", r.Reads)
	if e != nil || live.CorrectionMap == nil {
		t.Fatal("missing supported correction view", e)
	}
	if live.CorrectionMap.Values[0][0] != -13 || live.CorrectionMap.RPM[0] != 750 {
		t.Fatal("synthetic signed map or paired headings lost", live.CorrectionMap)
	}
	for row := 0; row < 12; row++ {
		reads := append([]config.ReadResult(nil), r.Reads...)
		for i := range reads {
			if reads[i].Record == 235 && reads[i].Row == row {
				reads[i].Available = false
			}
		}
		got, e := projectConfiguration(r.Data, "live.ml8", "ecu", "test", reads)
		if e != nil || got.CorrectionMap != nil || got.Map == nil {
			t.Fatal("missing row appeared live or hid K map", row, e)
		}
	}
	file, e := projectConfiguration(r.Data, "saved.ml8", "file", "", nil)
	if e != nil || file.CorrectionMap == nil || file.CorrectionMap.Values[0][0] != -13 {
		t.Fatal("saved signed map lost", e)
	}
}

func TestCorrectionMapHTTPDraftReviewBackupAndReturn(t *testing.T) {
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
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(desired json.RawMessage) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]any{"data": before.Data, "desired": desired})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/correction-map", bytes.NewReader(body)))
		return w
	}
	for _, desired := range []string{`null`, `{}`, `{"0:0":null}`, `{"0:0":1.5}`, `{"0:0":51}`, `{"12:0":1}`} {
		if w := post(json.RawMessage(desired)); w.Code != 400 {
			t.Fatal("invalid correction draft accepted", desired, w.Code)
		}
	}
	w := post(json.RawMessage(`{"0:0":-7,"11:5":21}`))
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var candidate configurationView
	if e = json.Unmarshal(w.Body.Bytes(), &candidate); e != nil {
		t.Fatal(e)
	}
	fresh, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil || fresh.CorrectionMap.Values[0][0] != before.CorrectionMap.Values[0][0] || len(c.State().Actions) != 0 {
		t.Fatal("draft performed a write", e)
	}
	cmp, e := c.CompareConfiguration(context.Background(), state.Session, candidate.Data)
	if e != nil || !cmp.Comparison.CanRestore {
		t.Fatal("cannot review correction map", cmp.Comparison, e)
	}
	loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, candidate.Data)
	if e != nil || loaded.Configuration.CorrectionMap.Values[0][0] != -7 || loaded.Configuration.CorrectionMap.Values[11][5] != 21 {
		t.Fatal("correction map not loaded", e)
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
	if e != nil || returned.Configuration.CorrectionMap.Values[0][0] != before.CorrectionMap.Values[0][0] {
		t.Fatal("original correction map not restored", e)
	}
}
