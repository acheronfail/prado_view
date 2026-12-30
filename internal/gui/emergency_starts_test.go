package gui

import (
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmergencyStartsLiveResetAuditAndRecordingReplay(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	s := waitLive(t, c)
	if !s.CanResetEmergencyStarts || s.History[len(s.History)-1].Diagnosis.EmergencyStartsUsed == nil {
		t.Fatal("missing counter")
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(raw string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/emergency-starts/reset", strings.NewReader(raw))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, body := range []string{`{}`, `{"expected":null}`, `{"expected":256}`, `{"expected":-1}`, `{"expected":3,"unknown":1}`} {
		if w := post(body); w.Code != 400 {
			t.Fatal("invalid payload", w.Code, body)
		}
	}
	body, _ := json.Marshal(map[string]any{"session": s.Session, "expected": 3})
	if w := post(string(body)); w.Code != 202 {
		t.Fatal(w.Code, w.Body.String())
	}
	if c.State().Recording {
		t.Fatal("maintenance started recording")
	}
	audits, _ := filepath.Glob(filepath.Join(c.options.DataDir, "actions", "*.jsonl"))
	if len(audits) != 1 {
		t.Fatal(audits)
	}
	raw, e := os.ReadFile(audits[0])
	if e != nil {
		t.Fatal(e)
	}
	auditRaw := bytes.Clone(raw)
	lines := bytes.Split(bytes.TrimSpace(raw), []byte{'\n'})
	if len(lines) != 2 {
		t.Fatal("missing prepared/result audit", string(raw))
	}
	for i, line := range lines {
		a, e := telemetry.RecordingAction(line)
		if e != nil || a.Operation != "reset_emergency_starts" {
			t.Fatal(e)
		}
		if i == 0 && a.Result != "prepared" || i == 1 && a.Result != "verified" {
			t.Fatal(a)
		}
	}
	if e = c.SetRecording(context.Background(), s.Session, true); e != nil {
		t.Fatal(e)
	}
	waitFor(t, func() bool { return c.State().RecordingCount > 0 })
	// A repeat with the old count must fail; it cannot mutate the new baseline.
	if w := post(string(body)); w.Code != 409 {
		t.Fatal("stale reset accepted", w.Code)
	}
	if e = c.SetRecording(context.Background(), s.Session, false); e != nil {
		t.Fatal(e)
	}
	files, _ := filepath.Glob(filepath.Join(c.options.DataDir, "sessions", "*.jsonl"))
	if len(files) != 1 {
		t.Fatal(files)
	}
	raw, e = os.ReadFile(files[0])
	if e != nil {
		t.Fatal(e)
	}
	other := testController(t)
	defer other.Close()
	if e = other.LoadNamed(bytes.NewReader(append(auditRaw, raw...)), "reset.jsonl"); e != nil {
		t.Fatal("maintenance replay failed", e)
	}
}
