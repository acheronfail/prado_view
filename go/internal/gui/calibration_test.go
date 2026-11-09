package gui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aeb.local/client/internal/config"
	"aeb.local/client/internal/telemetry"
)

func awaitCalibration(t *testing.T, c *Controller, predicate func(*CalibrationState) bool) *CalibrationState {
	t.Helper()
	until := time.Now().Add(8 * time.Second)
	for time.Now().Before(until) {
		state := c.State().Calibration
		if state != nil && predicate(state) {
			return state
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("calibration did not reach expected state", c.State().Calibration)
	return nil
}

func TestCalibrationHTTPCompletesAndSavesBeforeAfter(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	state := waitLive(t, c)
	before, err := c.InspectConfiguration(context.Background(), state.Session)
	if err != nil {
		t.Fatal(err)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(path string, body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/calibration/"+path, bytes.NewReader(b))
		h.ServeHTTP(w, r)
		return w
	}
	if w := post("start", map[string]any{"session": "stale", "expected": before.Data}); w.Code != 409 {
		t.Fatal(w.Code)
	}
	if w := post("start", map[string]any{"session": state.Session, "expected": before.Data, "unknown": true}); w.Code != 400 {
		t.Fatal(w.Code)
	}
	if w := post("start", map[string]any{"session": state.Session, "expected": before.Data}); w.Code != 202 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := post("start", map[string]any{"session": state.Session, "expected": before.Data}); w.Code != 409 {
		t.Fatal("overlapping run", w.Code)
	}
	awaitCalibration(t, c, func(s *CalibrationState) bool { return s.Active && s.Backup != "" })
	if err := c.SetFuel(context.Background(), state.Session, "gas"); err == nil {
		t.Fatal("fuel action during calibration")
	}
	if _, err := c.InspectConfiguration(context.Background(), state.Session); err == nil {
		t.Fatal("ECU read during calibration")
	}
	if w := post("stop", map[string]any{"session": "stale"}); w.Code != 409 {
		t.Fatal(w.Code)
	}
	finished := awaitCalibration(t, c, func(s *CalibrationState) bool { return !s.Active })
	if finished.Result != "verified" || finished.Percent != 100 || finished.Backup == "" || finished.After == "" {
		t.Fatal(finished)
	}
	for _, name := range []string{finished.Backup, finished.After} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "http://127.0.0.1:1234/token/api/calibration/files/"+name, nil)
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
		if _, err := config.OpenDocument(w.Body.Bytes()); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.CalibrationFile("../private.ml8"); err == nil {
		t.Fatal("arbitrary file accepted")
	}
	after, err := c.CalibrationResult()
	if err != nil || after.Source != "demo" || after.Session != state.Session {
		t.Fatal(after.Source, err)
	}
	if _, err := config.CompareConfigurations(before.Data, after.Data); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, a := range c.State().Actions {
		if a.Kind == "calibration_action" && a.Result == "verified" {
			found = true
			b, _ := json.Marshal(a)
			if _, err := telemetry.RecordingAction(b); err != nil {
				t.Fatal(err)
			}
		}
	}
	if !found {
		t.Fatal("missing final calibration action")
	}
	if err := c.SetFuel(context.Background(), state.Session, "petrol"); err != nil {
		t.Fatal("controls remained locked", err)
	}
}

func TestCalibrationHTTPStopWaitsForReadback(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	session := waitLive(t, c).Session
	before, err := c.InspectConfiguration(context.Background(), session)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.StartCalibration(session, before.Data); err != nil {
		t.Fatal(err)
	}
	awaitCalibration(t, c, func(s *CalibrationState) bool { return s.Backup != "" })
	if err := c.StopCalibration(session); err != nil {
		t.Fatal(err)
	}
	final := awaitCalibration(t, c, func(s *CalibrationState) bool { return !s.Active })
	if final.Result != "cancelled" || final.Percent == 100 || final.After == "" {
		t.Fatal(final)
	}
	if err := c.SetFuel(context.Background(), session, "petrol"); err != nil {
		t.Fatal(err)
	}
}

func TestCalibrationBackupStorageFailureNeverStarts(t *testing.T) {
	c := testController(t)
	defer c.Close()
	c.options.ExportDir = filepath.Join(t.TempDir(), "blocked")
	if err := os.WriteFile(c.options.ExportDir, []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	session := waitLive(t, c).Session
	before, err := c.InspectConfiguration(context.Background(), session)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.StartCalibration(session, before.Data); err != nil {
		t.Fatal(err)
	}
	final := awaitCalibration(t, c, func(s *CalibrationState) bool { return !s.Active })
	if final.Result != "failed" || final.Backup != "" || final.After != "" || final.Percent == 100 {
		t.Fatal(final)
	}
	for _, a := range c.State().Actions {
		if a.Kind == "calibration_action" && (a.WriteAttempted || len(a.CalibrationCommands) > 0) {
			t.Fatal("command without saved backup")
		}
	}
}

func TestCalibrationImmediateCancellationUnlocksControls(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	session := waitLive(t, c).Session
	before, err := c.InspectConfiguration(context.Background(), session)
	if err != nil {
		t.Fatal(err)
	}
	capabilities := c.State()
	if err := c.StartCalibration(session, before.Data); err != nil {
		t.Fatal(err)
	}
	if err := c.StopCalibration(session); err != nil {
		t.Fatal(err)
	}
	final := awaitCalibration(t, c, func(s *CalibrationState) bool { return !s.Active })
	if final.Result != "cancelled" || c.State().CanSaveConfiguration != capabilities.CanSaveConfiguration || c.State().CanChangeFuel != capabilities.CanChangeFuel {
		t.Fatal(final, c.State().CanSaveConfiguration, c.State().CanChangeFuel)
	}
}

func TestCalibrationRPMInstructionRequiresFreshMatchingRead(t *testing.T) {
	base := configurationFixture(t)
	data := restoreFixture(t, base.Data, "AutoTaratura", "GiriAutotaratura", "2500")
	for _, kind := range []string{"available", "unavailable", "short", "mismatch", "file"} {
		reads := append([]config.ReadResult(nil), base.Reads...)
		for i := range reads {
			if reads[i].Query == (config.Query{Record: 150, Row: -1, Column: -1}) {
				reads[i].Available = kind != "unavailable"
				reads[i].Data = []byte{0xc4, 9}
				if kind == "short" {
					reads[i].Data = reads[i].Data[:1]
				}
				if kind == "mismatch" {
					reads[i].Data = []byte{0xb8, 0xb}
				}
			}
		}
		source := "ecu"
		if kind == "file" {
			source = "file"
		}
		view, err := projectConfiguration(data, "snapshot.ml8", source, "session", reads)
		if err != nil {
			t.Fatal(err)
		}
		if kind == "available" {
			if view.CalibrationRPM == nil || *view.CalibrationRPM != 2500 {
				t.Fatal("missing live target", view.CalibrationRPM)
			}
		} else if view.CalibrationRPM != nil {
			t.Fatal(kind, "promoted an unverified RPM target")
		}
	}
}

func TestCalibrationKeepsLiveTimingsAndOptionalRecording(t *testing.T) {
	for _, recording := range []bool{false, true} {
		c := testController(t)
		if err := c.Connect("demo", ""); err != nil {
			t.Fatal(err)
		}
		session := waitLive(t, c).Session
		before, err := c.InspectConfiguration(context.Background(), session)
		if err != nil {
			t.Fatal(err)
		}
		if recording {
			if err := c.SetRecording(context.Background(), session, true); err != nil {
				t.Fatal(err)
			}
		}
		initial := c.State()
		began := time.Now().UTC()
		if err := c.StartCalibration(session, before.Data); err != nil {
			t.Fatal(err)
		}
		awaitCalibration(t, c, func(s *CalibrationState) bool { return s.Active && s.Percent >= 15 && s.RPM != nil })
		live := c.State()
		if live.Count < initial.Count+3 || live.Calibration.RPM == nil || *live.Calibration.RPM == 0 {
			t.Fatal("live telemetry stalled", initial.Count, live.Count, live.Calibration)
		}
		if recording && live.RecordingCount < initial.RecordingCount+3 {
			t.Fatal("recording stalled", live.RecordingCount)
		}
		if err := c.StopCalibration(session); err != nil {
			t.Fatal(err)
		}
		awaitCalibration(t, c, func(s *CalibrationState) bool { return !s.Active })
		if recording {
			ended := time.Now().UTC()
			if err := c.SetRecording(context.Background(), session, false); err != nil {
				t.Fatal(err)
			}
			c.mu.Lock()
			path := c.file
			c.mu.Unlock()
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, line := range bytes.Split(b, []byte{'\n'}) {
				if len(line) == 0 {
					continue
				}
				action, err := telemetry.RecordingAction(line)
				if err != nil {
					t.Fatal(err)
				}
				if action != nil {
					continue
				}
				var sample telemetry.Snapshot
				if err := json.Unmarshal(line, &sample); err != nil {
					t.Fatal(err)
				}
				if sample.Time.After(began) && sample.Time.Before(ended) {
					if len(sample.Packets) != 3 || len(sample.Petrol) != 10 || len(sample.Gas) != 10 {
						t.Fatal("incomplete recorded sample")
					}
					count++
				}
			}
			if count < 3 {
				t.Fatal("calibration samples missing from recording", count)
			}
		} else {
			files, _ := filepath.Glob(filepath.Join(c.options.DataDir, "sessions", "*.jsonl"))
			if len(files) > 0 || c.State().HasRecording {
				t.Fatal("live-only calibration created a telemetry recording", files)
			}
		}
		c.Close()
	}
}

type calibrationSampleFailure struct{}

type calibrationSampleCancellation struct{ cancel context.CancelFunc }

func (w calibrationSampleCancellation) Write(b []byte) (int, error) {
	var tag struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(b, &tag); err != nil {
		return 0, err
	}
	if tag.Kind == "" && w.cancel != nil {
		w.cancel()
	}
	return len(b), nil
}

type calibrationAuditCapture struct {
	*demo
	events []telemetry.ECUAction
}

func (r *calibrationAuditCapture) DrainInjectorActions() []telemetry.InjectorAction {
	events := r.demo.DrainInjectorActions()
	r.events = append(r.events, events...)
	return events
}

func (calibrationSampleFailure) Write(b []byte) (int, error) {
	var tag struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(b, &tag); err != nil {
		return 0, err
	}
	if tag.Kind == "" {
		return 0, fmt.Errorf("sample disk full")
	}
	return len(b), nil
}

func TestCalibrationSampleStorageFailureCancelsBeforeFinalise(t *testing.T) {
	c := testController(t)
	d := &calibrationAuditCapture{demo: newDemo()}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	before, err := d.InspectConfiguration(ctx, "demo.ml8")
	if err != nil {
		t.Fatal(err)
	}
	job := &calibrationJob{id: "sample-failure", session: "test", expected: before.Data, cancel: cancel, simulated: true}
	c.state.Session = "test"
	c.state.Status = "live"
	c.state.Calibration = &CalibrationState{ID: job.id, Active: true, CanStop: true}
	c.calibrationJob = job
	q := injectorRequest{ctx: ctx, calibration: job, reply: make(chan error, 1)}
	err = c.runInjector(context.Background(), q, d, json.NewEncoder(calibrationSampleFailure{}), func() error { return nil })
	if err == nil || !strings.Contains(err.Error(), "sample disk full") || job.persistenceErr == nil {
		t.Fatal("sample failure lost", err, job.persistenceErr)
	}
	if reply := <-q.reply; reply == nil || !errors.Is(reply, context.Canceled) || !strings.Contains(reply.Error(), "sample disk full") {
		t.Fatal(reply)
	}
	if c.State().Count != 0 || c.State().Calibration.Percent >= 100 {
		t.Fatal("failed sample published")
	}
	found := false
	// Encoder errors are sticky: the final audit cannot be persisted or
	// published as successful. Inspect the owner's drained command evidence.
	for _, a := range d.events {
		if a.Kind == "calibration_action" {
			found = true
		}
		if a.Kind == "calibration_action" && (a.Finalized || a.Result == "verified" || len(a.CalibrationCommands) != 2 || a.CalibrationCommands[1].Operation != "stop") {
			t.Fatal("finalised after storage failure", a.Result)
		}
	}
	if !found {
		t.Fatal("missing calibration failure audit")
	}
}

func TestCalibrationFinalSyncFailureCannotPublishCompletionOrHideBehindCancel(t *testing.T) {
	for _, stop := range []bool{false, true} {
		c := testController(t)
		d := &calibrationAuditCapture{demo: newDemo()}
		ctx, cancel := context.WithCancel(context.Background())
		before, err := d.InspectConfiguration(ctx, "demo.ml8")
		if err != nil {
			t.Fatal(err)
		}
		job := &calibrationJob{id: fmt.Sprintf("sync-failure-%t", stop), session: "test", expected: before.Data, cancel: cancel, simulated: true}
		c.state.Session = "test"
		c.state.Status = "live"
		c.state.Calibration = &CalibrationState{ID: job.id, Active: true, CanStop: true}
		c.calibrationJob = job
		var onSample context.CancelFunc
		if stop {
			onSample = cancel
		}
		enc := json.NewEncoder(calibrationSampleCancellation{cancel: onSample})
		q := injectorRequest{ctx: ctx, calibration: job, reply: make(chan error, 1)}
		syncs := 0
		err = c.runInjector(context.Background(), q, d, enc, func() error {
			syncs++
			if syncs == 2 {
				return fmt.Errorf("final audit sync failed")
			}
			return nil
		})
		cancel()
		if err == nil || !strings.Contains(err.Error(), "final audit sync failed") || job.persistenceErr == nil || job.after == "" {
			t.Fatal(stop, err, job.persistenceErr, job.after)
		}
		if len(c.State().Actions) != 0 || c.State().Calibration.Percent >= 100 {
			t.Fatal("unsynced outcome published", stop)
		}
		if len(d.events) != 1 {
			t.Fatal("missing owner outcome", d.events)
		}
		if stop && d.events[0].Result != "cancelled" || !stop && d.events[0].Result != "verified" {
			t.Fatal(d.events[0].Result)
		}
		if reply := <-q.reply; reply == nil || !strings.Contains(reply.Error(), "final audit sync failed") {
			t.Fatal(reply)
		}
	}
}
