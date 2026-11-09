package gui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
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
