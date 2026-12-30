package gui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/acheronfail/prado_view/internal/acquisition"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

type checkReader struct {
	*demo
	events   []telemetry.InjectorAction
	selected bool
	fail     bool
}

func (r *checkReader) InjectorStatus() telemetry.InjectorStatus {
	state := "ready"
	if r.selected {
		state = "active"
	}
	return telemetry.InjectorStatus{Supported: true, State: state}
}
func (r *checkReader) DrainInjectorActions() []telemetry.InjectorAction {
	a := r.events
	r.events = nil
	return a
}
func (r *checkReader) StartInjectorCheck(ctx context.Context, ch string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.selected = true
	r.events = append(r.events, telemetry.InjectorAction{Kind: "injector_action", Time: time.Now().UTC(), Operation: "start", Channel: ch, Result: "verified", Mask: 1, WriteAttempted: true, Acknowledged: true})
	if r.fail {
		return &acquisition.FatalError{Err: errors.New("timeout")}
	}
	return nil
}
func (r *checkReader) RestoreInjectorCheck() error { r.selected = false; return nil }
func (r *checkReader) Close() error {
	if !r.selected {
		return nil
	}
	result := "verified"
	if r.fail {
		result = "unverified"
	}
	r.events = append(r.events, telemetry.InjectorAction{Kind: "injector_action", Time: time.Now().UTC(), Operation: "close", Result: result})
	if r.fail {
		return acquisition.ErrRestorationUnverified
	}
	r.selected = false
	return nil
}
func waitRecording(t *testing.T, c *Controller) State {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		s := c.State()
		if s.Status == "recording" && s.Count > 0 {
			return s
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("recording did not start", c.State())
	return State{}
}
func TestControllerInjectorEvidenceAndReplay(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "restored", true: "lost-link"}[fail], func(t *testing.T) {
			c := testController(t)
			r := &checkReader{demo: newDemo(), fail: fail}
			c.options.Open = func(string) (reader, error) { return r, nil }
			if err := c.Start("serial", "test-port"); err != nil {
				t.Fatal(err)
			}
			s := waitRecording(t, c)
			if err := c.InjectorCheck(context.Background(), "old-session", "A", false); err == nil {
				t.Fatal("accepted stale session")
			}
			err := c.InjectorCheck(context.Background(), s.Session, "A", false)
			if (err != nil) != fail {
				t.Fatal(err)
			}
			c.Close()
			s = c.State()
			if len(s.Actions) != 2 || s.Actions[1].Operation != "close" {
				t.Fatal(s.Actions)
			}
			if fail && !strings.Contains(s.Error, "restoration could not be verified") {
				t.Fatal("restoration error hidden", s.Error)
			}
			path, err := c.Export("jsonl")
			if err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Count(raw, []byte(`"kind":"injector_action"`)) != 2 {
				t.Fatal(string(raw))
			}
			if err = c.Load(bytes.NewReader(raw)); err != nil {
				t.Fatal(err)
			}
			if len(c.State().Actions) != 2 {
				t.Fatal("action evidence lost on reopen")
			}
			var csv bytes.Buffer
			if err = exportCSV(&csv, bytes.NewReader(raw)); err != nil {
				t.Fatal(err)
			}
			s.Actions[0].Result = "tampered"
			if c.State().Actions[0].Result == "tampered" {
				t.Fatal("state action slice aliased")
			}
		})
	}
}
func TestActionOnlyRecording(t *testing.T) {
	c := testController(t)
	a := telemetry.InjectorAction{Kind: "injector_action", Time: time.Now().UTC(), Operation: "start", Result: "rejected"}
	raw, _ := json.Marshal(a)
	if err := c.Load(bytes.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
	if c.State().Count != 0 || len(c.State().Actions) != 1 {
		t.Fatal(c.State())
	}
	if _, err := c.Export("jsonl"); err != nil {
		t.Fatal(err)
	}
}

func TestDemoInjectorHTTPAndExpiry(t *testing.T) {
	c := testController(t)
	if err := c.Start("demo", ""); err != nil {
		t.Fatal(err)
	}
	s := waitRecording(t, c)
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	invoke := func(operation, session string) int {
		body, _ := json.Marshal(map[string]string{"operation": operation, "session": session, "channel": "E"})
		req := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/injector", bytes.NewReader(body))
		req.Header.Set("Origin", "http://127.0.0.1:1234")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Code
	}
	if got := invoke("bad", s.Session); got != 400 {
		t.Fatal(got)
	}
	if got := invoke("start", "old"); got != 409 {
		t.Fatal(got)
	}
	if got := invoke("start", s.Session); got != 202 {
		t.Fatal(got, c.State())
	}
	if c.State().Injector.State != "active" {
		t.Fatal(c.State().Injector)
	}
	if got := invoke("restore", s.Session); got != 202 {
		t.Fatal(got)
	}
	c.Close()
	if len(c.State().Actions) != 2 || !c.State().Actions[0].Simulated {
		t.Fatal(c.State().Actions)
	}
	d := newDemo()
	if _, err := d.Next(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := d.StartInjectorCheck(context.Background(), "E"); err != nil {
		t.Fatal(err)
	}
	snap, err := d.at(context.Background(), d.check.Expires.Add(-time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if *snap.Gas[4].Milliseconds != 0 || *snap.Diagnosis.GasOverrideMask != 16 {
		t.Fatal(snap.Gas[4], snap.Diagnosis)
	}
	snap, err = d.at(context.Background(), d.check.Expires)
	if err != nil {
		t.Fatal(err)
	}
	if *snap.Gas[4].Milliseconds <= 0 || *snap.Diagnosis.GasOverrideMask != 0 || d.check.State != "restored" {
		t.Fatal(d.check)
	}
	if len(d.actions) != 2 || d.actions[1].Operation != "timeout" {
		t.Fatal(d.actions)
	}
}

func TestControllerFaultClearEvidenceReplayAndCounters(t *testing.T) {
	c := testController(t)
	c.options.testSource = func() reader {
		d := newDemo()
		d.faults[0], d.faultSeeded = 1, true
		return d
	}
	if err := c.Start("demo", ""); err != nil {
		t.Fatal(err)
	}
	state := waitRecording(t, c)
	if len(state.History[len(state.History)-1].Diagnosis.Faults) != 1 {
		t.Fatal("demo did not seed a fault")
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	body, _ := json.Marshal(map[string]string{"session": state.Session})
	req := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/faults/clear", bytes.NewReader(body))
	req.Header.Set("Origin", "http://127.0.0.1:1234")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 202 {
		t.Fatal(w.Code, w.Body.String())
	}
	c.Close()
	state = c.State()
	if len(state.Actions) != 2 || state.Actions[0].Result != "prepared" || state.Actions[1].Result != "verified" {
		t.Fatal(state.Actions)
	}
	a := state.Actions[1]
	if len(a.Before.Faults) != 1 || len(a.After.Faults) != 0 || *a.Before.GasMinutes != *a.After.GasMinutes || *a.Before.PetrolMinutes != *a.After.PetrolMinutes {
		t.Fatal(a)
	}
	b, err := os.ReadFile(c.file)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(b, []byte(`"kind":"diagnosis_action"`)) != 2 {
		t.Fatal("action evidence absent")
	}
	if err = c.Load(bytes.NewReader(b)); err != nil {
		t.Fatal(err)
	}
	if len(c.State().Actions) != 2 || len(c.State().Actions[1].Before.Faults) != 1 {
		t.Fatal("before-clear evidence lost")
	}
	var csv bytes.Buffer
	if err = exportCSV(&csv, bytes.NewReader(b)); err != nil {
		t.Fatal(err)
	}
	if err = c.ClearFaults(context.Background(), state.Session); err == nil {
		t.Fatal("clear allowed during replay")
	}
}

func TestDemoFuelAndBankQueueRecording(t *testing.T) {
	c := testController(t)
	if err := c.Start("demo", ""); err != nil {
		t.Fatal(err)
	}
	state := waitRecording(t, c)
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(path string, body any) int {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/"+path, bytes.NewReader(raw))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Code
	}
	bank := func(number int, enabled bool) {
		if code := post("bank", map[string]any{"session": state.Session, "bank": number, "petrol": enabled}); code != 202 {
			t.Fatal("bank request failed", code)
		}
	}
	bank(1, true)
	if c.State().Injector.Mask != 7 {
		t.Fatal(c.State().Injector)
	}
	if code := post("fuel", map[string]string{"session": state.Session, "fuel": "petrol"}); code != 409 {
		t.Fatal("fuel switched during bank override", code)
	}
	bank(2, true)
	if c.State().Injector.Mask != 0x77 {
		t.Fatal(c.State().Injector)
	}
	bank(1, false)
	if c.State().Injector.Mask != 0x70 {
		t.Fatal(c.State().Injector)
	}
	bank(2, false)
	if code := post("fuel", map[string]string{"session": state.Session, "fuel": "petrol"}); code != 202 {
		t.Fatal(code)
	}
	c.Close()
	state = c.State()
	if len(state.Actions) != 5 || state.Actions[4].Kind != "fuel_action" {
		t.Fatal(state.Actions)
	}
	raw, err := os.ReadFile(c.file)
	if err != nil {
		t.Fatal(err)
	}
	if err = c.Load(bytes.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
	if len(c.State().Actions) != 5 {
		t.Fatal("bank/fuel action evidence was lost on reopen")
	}
}
