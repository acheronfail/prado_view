package gui

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestChannelOverrideEndpointAndReplay(t *testing.T) {
	c := testController(t)
	if err := c.Start("demo", ""); err != nil {
		t.Fatal(err)
	}
	s := waitRecording(t, c)
	handler := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	for _, q := range []struct {
		channel, session string
		on               bool
		status           int
	}{{"A", "old", true, 409}, {"A", s.Session, true, 202}, {"E", s.Session, true, 202}, {"A", s.Session, false, 202}, {"Z", s.Session, true, 409}} {
		raw, _ := json.Marshal(map[string]any{"session": q.session, "channel": q.channel, "petrol": q.on})
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/channel", strings.NewReader(string(raw))))
		if w.Code != q.status {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	if c.State().Injector.Mask != 16 {
		t.Fatal(c.State().Injector)
	}
	c.Stop()
	c.Close()
	path, err := c.Export("jsonl")
	if err != nil {
		t.Fatal(err)
	}
	// Replay must retain the independent selections and verified close restoration.
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	other := testController(t)
	if err := other.LoadNamed(strings.NewReader(string(raw)), "test.jsonl"); err != nil {
		t.Fatal(err)
	}
	if len(other.State().Actions) != 4 {
		t.Fatal(other.State().Actions)
	}
}
