package gui

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func waitLive(t *testing.T, c *Controller) State {
	t.Helper()
	waitFor(t, func() bool { s := c.State(); return (s.Status == "live" || s.Status == "recording") && s.Count > 0 })
	return c.State()
}

func stopInitialRecording(t *testing.T, c *Controller) State {
	t.Helper()
	s := waitLive(t, c)
	if !s.Recording {
		t.Fatal("connection did not start recording automatically")
	}
	if err := c.SetRecording(context.Background(), s.Session, false); err != nil {
		t.Fatal(err)
	}
	return c.State()
}

func TestRecordingMarkersSurviveExportAndCanBeDeleted(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	s := waitLive(t, c)
	if err := c.SetRecording(context.Background(), s.Session, true); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return c.State().RecordingCount >= 2 })
	s = c.State()
	at := s.Timeline.Start.Add(s.Timeline.End.Sub(s.Timeline.Start) / 2)
	markers, err := c.ChangeMarker(s.Session, markerChange{Time: &at, Description: "  Switched to gas  "})
	if err != nil || len(markers) != 1 {
		t.Fatal(markers, err)
	}
	if err := c.SetRecording(context.Background(), s.Session, false); err != nil {
		t.Fatal(err)
	}
	path, err := c.Export("jsonl")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	other := testController(t)
	defer other.Close()
	if err := other.LoadNamed(strings.NewReader(string(raw)), "markers.jsonl"); err != nil {
		t.Fatal(err)
	}
	if got := other.State().Markers; len(got) != 1 || got[0].ID != markers[0].ID || !got[0].Time.Equal(at) || got[0].Description != "Switched to gas" {
		t.Fatal(got)
	}
	for _, note := range []string{"Updated note 🛠", ""} {
		updated, err := other.ChangeMarker(other.State().Session, markerChange{ID: markers[0].ID, Description: note})
		if err != nil || len(updated) != 1 || updated[0].Description != note {
			t.Fatal(updated, err)
		}
		// Edits to loaded recordings survive export and reopening.
		exported, err := other.Export("jsonl")
		if err != nil {
			t.Fatal(err)
		}
		saved, err := os.ReadFile(exported)
		if err != nil {
			t.Fatal(err)
		}
		reopened := testController(t)
		if err := reopened.LoadNamed(strings.NewReader(string(saved)), "updated.jsonl"); err != nil {
			t.Fatal(err)
		}
		got := reopened.State().Markers
		reopened.Close()
		if len(got) != 1 || got[0].Description != note {
			t.Fatal(got)
		}
	}
	before := other.State().Markers[0]
	for _, change := range []markerChange{
		{ID: before.ID, Description: strings.Repeat("é", 121)},
		{ID: "missing", Description: "note"},
		{ID: before.ID, Delete: before.ID},
		{},
	} {
		if _, err := other.ChangeMarker(other.State().Session, change); err == nil {
			t.Fatal("accepted invalid marker change", change)
		}
		if got := other.State().Markers; len(got) != 1 || got[0] != before {
			t.Fatal("invalid change modified markers", got)
		}
	}
	if _, err := other.ChangeMarker(other.State().Session, markerChange{Delete: markers[0].ID}); err != nil {
		t.Fatal(err)
	}
	path, err = other.Export("jsonl")
	if err != nil {
		t.Fatal(err)
	}
	raw, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	third := testController(t)
	defer third.Close()
	if err := third.LoadNamed(strings.NewReader(string(raw)), "deleted.jsonl"); err != nil {
		t.Fatal(err)
	}
	if len(third.State().Markers) != 0 {
		t.Fatal(third.State().Markers)
	}
}
func TestLiveConnectionAndOptionalRecordings(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	s := waitLive(t, c)
	id := s.Session
	files, _ := filepath.Glob(filepath.Join(c.options.DataDir, "sessions", "*.jsonl"))
	if len(files) != 0 || s.Recording || s.HasRecording {
		t.Fatal("live telemetry saved", files, s)
	}
	if err := c.SetRecording(context.Background(), "stale", true); err == nil {
		t.Fatal("accepted stale session")
	}
	// All controls work live; independent mask changes keep audit evidence.
	if err := c.SetChannelPetrol(context.Background(), id, "A", true); err != nil {
		t.Fatal(err)
	}
	audits, _ := filepath.Glob(filepath.Join(c.options.DataDir, "actions", "*.jsonl"))
	if len(audits) != 1 {
		t.Fatal(audits)
	}
	var previousRecording string
	for iteration := 0; iteration < 2; iteration++ {
		if err := c.SetRecording(context.Background(), id, true); err != nil {
			t.Fatal(err)
		}
		if !c.State().Recording || c.State().Session != id {
			t.Fatal(c.State())
		}
		waitFor(t, func() bool { return c.State().RecordingCount >= 2 })
		recorded := c.State()
		timeline := recorded.Timeline
		if timeline == nil || timeline.ID == previousRecording {
			t.Fatal("missing or reused recording timeline", timeline)
		}
		window, err := c.recordingWindow(context.Background(), timeline.ID, timeline.Start.UnixMilli(), timeline.End.UnixMilli())
		if err != nil || len(window.Samples) < 2 || !window.Samples[0].Time.Equal(timeline.Start) {
			t.Fatal("could not seek in the active recording", err)
		}
		if previousRecording != "" {
			if _, err := c.recordingWindow(context.Background(), previousRecording, timeline.Start.UnixMilli(), timeline.End.UnixMilli()); err == nil {
				t.Fatal("accepted a stale recording ID")
			}
		}
		previousRecording = timeline.ID
		before := recorded.Count
		if err := c.SetRecording(context.Background(), id, false); err != nil {
			t.Fatal(err)
		}
		waitFor(t, func() bool { return c.State().Count > before })
		s = c.State()
		if s.Status != "live" || s.Recording || s.Injector.Mask != 1 {
			t.Fatal("stopping recording disconnected/restored control", s)
		}
		path, err := c.Export("jsonl")
		if err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		other := testController(t)
		if err := other.LoadNamed(strings.NewReader(string(raw)), "optional.jsonl"); err != nil {
			t.Fatal(err)
		}
		if other.State().Count != s.RecordingCount || other.State().Count >= before {
			t.Fatal("recording includes unrecorded history", other.State().Count, before)
		}
		if other.State().History[0].Reducer == nil {
			t.Fatal("calibration lost on mid-session recording")
		}
		if s.Timeline == nil || s.Timeline.ID != timeline.ID || !s.Timeline.End.Equal(other.State().Timeline.End) {
			t.Fatal("completed timeline includes unrecorded history", s.Timeline, other.State().Timeline)
		}
	}
	c.Close()
	if c.State().Injector.Mask != 0 || c.State().Recording {
		t.Fatal("disconnect did not restore", c.State())
	}
	raw, _ := os.ReadFile(audits[0])
	if !strings.Contains(string(raw), `"operation":"close"`) {
		t.Fatal("missing restoration audit")
	}
	files, _ = filepath.Glob(filepath.Join(c.options.DataDir, "sessions", "session-*.jsonl"))
	if len(files) != 2 {
		t.Fatal(files)
	}
}
func TestLiveFaultClearPreservesAuditWithoutRecording(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	s := waitLive(t, c)
	if err := c.ClearFaults(context.Background(), s.Session); err != nil {
		t.Fatal(err)
	}
	audits, _ := filepath.Glob(filepath.Join(c.options.DataDir, "actions", "*.jsonl"))
	if len(audits) != 1 {
		t.Fatal(audits)
	}
	raw, _ := os.ReadFile(audits[0])
	var a struct {
		Result string
		Before any
	}
	if err := json.Unmarshal([]byte(strings.Split(string(raw), "\n")[0]), &a); err != nil || a.Result != "prepared" || a.Before == nil {
		t.Fatal(err, string(raw))
	}
	files, _ := filepath.Glob(filepath.Join(c.options.DataDir, "sessions", "*.jsonl"))
	if len(files) != 0 {
		t.Fatal("fault clearing started telemetry recording")
	}
}
func TestRecordingCreationFailureKeepsLiveConnection(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	s := waitLive(t, c)
	dir := filepath.Join(c.options.DataDir, "sessions")
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dir, []byte("occupied"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := c.SetRecording(context.Background(), s.Session, true); err == nil {
		t.Fatal("recording creation unexpectedly worked")
	}
	waitFor(t, func() bool { return c.State().Count > s.Count })
	if c.State().Status != "live" || c.State().Recording {
		t.Fatal(c.State())
	}
}

func TestLiveConfigurationDoesNotStartRecording(t *testing.T) {
	c := testController(t)
	defer c.Close()
	c.options.Open = func(string) (reader, error) {
		return &configReader{demo: newDemo(), data: []byte("complete backup")}, nil
	}
	if err := c.Connect("serial", "test-port"); err != nil {
		t.Fatal(err)
	}
	s := stopInitialRecording(t, c)
	if _, err := c.SaveConfiguration(context.Background(), s.Session); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(c.options.DataDir, "sessions", "*.jsonl"))
	if len(files) != 1 || c.State().Recording {
		t.Fatal("backup started telemetry recording")
	}
}

func TestMarkerNotesAPI(t *testing.T) {
	c := testController(t)
	defer c.Close()
	start := time.Now().UTC()
	c.state.Session = "notes"
	c.state.HasRecording = true
	c.state.Timeline = &recordingRange{Start: start, End: start.Add(time.Minute)}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	post := func(body string) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/markers", strings.NewReader(body)))
		return w
	}
	raw, _ := json.Marshal(map[string]any{"session": "notes", "time": start, "description": "A note"})
	w := post(string(raw))
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var markers []recordingMarker
	if err := json.Unmarshal(w.Body.Bytes(), &markers); err != nil {
		t.Fatal(err)
	}
	if len(markers) != 1 || markers[0].Description != "A note" {
		t.Fatal(markers)
	}
	raw, _ = json.Marshal(map[string]any{"session": "notes", "id": markers[0].ID, "description": "Edited"})
	w = post(string(raw))
	if w.Code != 200 || c.State().Markers[0].Description != "Edited" {
		t.Fatal(w.Code, w.Body.String())
	}
	raw, _ = json.Marshal(map[string]any{"session": "stale", "id": markers[0].ID, "description": "Wrong session"})
	if w := post(string(raw)); w.Code != 409 {
		t.Fatal(w.Code, w.Body.String())
	}
}
