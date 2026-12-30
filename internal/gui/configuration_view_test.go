package gui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/acheronfail/prado_view/internal/config"
)

func configurationFixture(t *testing.T) config.Readback {
	t.Helper()
	r, err := newDemo().InspectConfiguration(context.Background(), "demo.ml8")
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func fieldValue(v configurationView, label string) *string {
	for _, g := range v.Groups {
		for _, f := range g.Fields {
			if f.Label == label {
				return f.Value
			}
		}
	}
	return nil
}
func TestConfigurationProjectionAndUnavailableReads(t *testing.T) {
	r := configurationFixture(t)
	v, err := projectConfiguration(r.Data, "demo.ml8", "demo", "session", r.Reads)
	if err != nil {
		t.Fatal(err)
	}
	for label, want := range map[string]string{"Cylinders": "6", "Fuel": "LPG", "Engine speed": "1500", "Changeover mode": "Acceleration", "Petrol-to-gas delay": "20"} {
		if p := fieldValue(v, label); p == nil || *p != want {
			t.Fatal(label, p, want)
		}
	}
	if fieldValue(v, "Reducer temperature") == nil {
		t.Fatal("missing default temperature conversion")
	}
	for i := range r.Reads {
		if r.Reads[i].Record == 52 {
			r.Reads[i].Available = false
		}
	}
	v, err = projectConfiguration(r.Data, "demo.ml8", "ecu", "session", r.Reads)
	if err != nil || fieldValue(v, "Cylinders") != nil {
		t.Fatal("factory fallback presented as ECU value", err)
	}
}
func TestConfigurationModeDecodeAndFileIntegrity(t *testing.T) {
	r := configurationFixture(t)
	doc, err := config.OpenDocument(r.Data)
	if err != nil {
		t.Fatal(err)
	}
	for i := range doc {
		for j := range doc[i].Entries {
			if doc[i].Name == "Accensione-Cambio" && doc[i].Entries[j].Key == "GiriPerCambio" {
				doc[i].Entries[j].Value = "1501"
			}
		}
	}
	b, _ := config.EncodeDocument(doc)
	v, err := projectConfiguration(b, "file.ml8", "file", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if *fieldValue(v, "Changeover mode") != "Deceleration" || *fieldValue(v, "Engine speed") != "1500" {
		t.Fatal(v)
	}
	if v.Source != "demo" {
		t.Fatal("demo provenance lost on file reopen")
	}
	doc = doc[:1]
	b, _ = config.EncodeDocument(doc)
	if _, err = config.OpenDocument(b); err == nil {
		t.Fatal("partial configuration accepted")
	}
	if _, err = config.OpenDocument([]byte("bad file")); err == nil {
		t.Fatal("junk accepted")
	}
}
func TestConfigurationWorkspaceEndpointsAndSave(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	s := waitLive(t, c)
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(path string, data []byte) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration/"+path, bytes.NewReader(data))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	w := post("inspect", []byte(`{"session":"stale"}`))
	if w.Code != 409 {
		t.Fatal(w.Code)
	}
	w = post("inspect", []byte(`{"session":"`+s.Session+`"}`))
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var v configurationView
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	if v.Source != "demo" || c.State().Recording {
		t.Fatal(v.Source, c.State().Recording)
	}
	w = post("open", v.Data)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	raw, _ := json.Marshal(map[string]any{"data": v.Data, "demo": true})
	w = post("copy", raw)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var saved map[string]string
	json.Unmarshal(w.Body.Bytes(), &saved)
	if !strings.HasPrefix(saved["name"], "PradoView-demo-") {
		t.Fatal(saved)
	}
	b, err := os.ReadFile(saved["folder"] + string(os.PathSeparator) + saved["name"])
	if err != nil || !bytes.Equal(b, v.Data) {
		t.Fatal("configuration copy changed", err)
	}
	if w = post("copy", []byte(`{"data":"YmFk"}`)); w.Code != 400 {
		t.Fatal("bad copy accepted", w.Code)
	}
}

func TestConfigurationProjectsMeasuredStrategyWithoutFabricatedFlags(t *testing.T) {
	back := configurationFixture(t)
	view, e := projectConfiguration(back.Data, "demo.ml8", "demo", "session", back.Reads)
	if e != nil {
		t.Fatal(e)
	}
	if p := fieldValue(view, "Injection strategy"); p == nil || *p != "Sequential" {
		t.Fatal("strategy missing", p)
	}
	if p := fieldValue(view, "Turbo adaptation"); p == nil || *p != "Off" {
		t.Fatal("turbo flag missing", p)
	}
	for i := range back.Reads {
		if back.Reads[i].Record == 192 {
			back.Reads[i].Available = false
		}
	}
	view, e = projectConfiguration(back.Data, "demo.ml8", "demo", "session", back.Reads)
	if e != nil {
		t.Fatal(e)
	}
	if fieldValue(view, "Injection strategy") != nil || fieldValue(view, "Turbo adaptation") != nil {
		t.Fatal("file defaults presented as measured strategy")
	}
}
