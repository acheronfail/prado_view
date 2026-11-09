package gui

import (
	"aeb.local/client/internal/config"
	"bytes"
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
	if applied.Configuration.Changeover == nil || *applied.Configuration.Changeover != (config.Changeover{Speed: 1651, Delay: 25}) {
		t.Fatal(applied)
	}
	if c.State().Recording {
		t.Fatal("configuration edit started recording")
	}
	backup, err := os.ReadFile(filepath.Join(c.options.ExportDir, applied.Backup))
	if err != nil {
		t.Fatal(err)
	}
	before, err := projectConfiguration(backup, "backup.ml8", "file", "", nil)
	if err != nil || *fieldValue(before, "Engine speed") != "1500" || *fieldValue(before, "Petrol-to-gas delay") != "20" || before.Changeover != nil {
		t.Fatal(before, err)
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
