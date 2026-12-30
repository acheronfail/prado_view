package gui

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/acheronfail/prado_view/internal/telemetry"
)

func testController(t *testing.T) *Controller {
	t.Helper()
	c, err := New(Options{
		DataDir:    t.TempDir(),
		Ports:      func() ([]string, error) { return []string{"test-port"}, nil },
		testSource: func() reader { return newDemo() },
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	return c
}

func TestNoSimulationInDesktopController(t *testing.T) {
	c, err := New(Options{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	for _, start := range []func(string, string) error{c.Connect, c.Start} {
		if err := start("demo", ""); err == nil {
			t.Fatal("desktop controller accepted a simulated connection")
		}
	}
}

func TestCSVSensorEvidence(t *testing.T) {
	d := newDemo()
	s, err := d.at(context.Background(), d.started)
	if err != nil {
		t.Fatal(err)
	}
	reducer, battery := fmt.Sprint(*s.Main.ReducerTemperatureC), fmt.Sprint(*s.Main.BatteryV)
	s.Main.ManifoldPressureBar = 9
	fake := 999.0
	s.Main.ReducerTemperatureC = &fake
	var input, output bytes.Buffer
	if err := json.NewEncoder(&input).Encode(s); err != nil {
		t.Fatal(err)
	}
	b, _ := hex.DecodeString(s.Packets[0].Hex)
	b[11] = 0
	s.Packets[0].Hex = hex.EncodeToString(b)
	if err := json.NewEncoder(&input).Encode(s); err != nil {
		t.Fatal(err)
	}
	if err := exportCSV(&output, &input); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&output).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if rows[0][25] != "manifold_pressure_bar" || rows[1][25] != "0.42" || rows[1][26] != reducer || rows[1][28] != battery {
		t.Fatal("cached values or missing sensor columns", rows)
	}
	for _, value := range rows[2][25:] {
		if value != "" {
			t.Fatal("inactive sensor exported as a measurement", rows[2])
		}
	}
}

func TestReplayRecomputesDiagnosis(t *testing.T) {
	s, err := newDemo().Next(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	s.Diagnosis.Faults = []telemetry.Fault{{Index: 4, Name: "tampered cached fault"}}
	v, err := recompute(s)
	if err != nil || len(v.Diagnosis.Faults) != 0 {
		t.Fatal("cached diagnosis trusted", v.Diagnosis, err)
	}
	s.Diagnosis.Parameters[0].Hex = "0200000000"
	s.Diagnosis.Parameters = append(s.Diagnosis.Parameters, telemetry.Parameter{Record: 33, Hex: "10"})
	v, err = recompute(s)
	if err != nil || len(v.Diagnosis.Faults) != 1 || v.Diagnosis.PetrolFaultMask == nil || *v.Diagnosis.PetrolFaultMask != 16 {
		t.Fatal("diagnosis evidence lost", v.Diagnosis, err)
	}
	s.Diagnosis.Parameters[0].Hex = "00"
	if _, err = recompute(s); err == nil {
		t.Fatal("malformed diagnosis accepted")
	}
}
func waitFor(t *testing.T, condition func() bool) {
	t.Helper()
	limit := time.NewTimer(3 * time.Second)
	defer limit.Stop()
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for !condition() {
		select {
		case <-limit.C:
			t.Fatal("capture did not reach the expected state")
		case <-tick.C:
		}
	}
}

func TestDemoRecordStopExportAndReopen(t *testing.T) {
	c := testController(t)
	if err := c.Start("demo", ""); err != nil {
		t.Fatal(err)
	}
	if err := c.Start("demo", ""); err == nil {
		t.Fatal("second recording took over the active session")
	}
	waitFor(t, func() bool { return c.State().Count >= 3 })
	c.Stop()
	waitFor(t, func() bool { return c.State().Status == "stopped" })
	original := c.State()
	if original.Count < 3 || original.History[0].Channels[0].Petrol == nil {
		t.Fatal("missing chart data")
	}
	saved, err := c.Export("jsonl")
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(saved)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reopened := testController(t)
	if err := reopened.Load(f); err != nil {
		t.Fatal(err)
	}
	if reopened.State().Count != original.Count || reopened.State().History[0].Battery == nil || !reopened.State().Simulated {
		t.Fatal("reopen lost evidence or sensor conversions")
	}
	path, err := c.Export("csv")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(bytes.NewReader(b)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != original.Count+1 || rows[0][5] != "petrol_group1_A_ms" || rows[1][11] != "" || rows[1][2] != "true" {
		t.Fatal("CSV count, labels or unavailable channel conversion incorrect")
	}
	if _, err := c.Export("../csv"); err == nil {
		t.Fatal("invalid export format accepted")
	}
}

func TestRecordingExportLabel(t *testing.T) {
	c := testController(t)
	sample, err := newDemo().Next(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var recording bytes.Buffer
	if err := json.NewEncoder(&recording).Encode(sample); err != nil {
		t.Fatal(err)
	}
	if err := c.Load(&recording); err != nil {
		t.Fatal(err)
	}
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	for _, test := range []struct{ label, suffix string }{
		{"  Rough idle / after warm-up?  ", "-Rough-idle-after-warm-up"},
		{" \t ", ""},
		{`../\:*?`, ""},
		{strings.Repeat("🚗", 60), "-" + strings.Repeat("🚗", 48)},
	} {
		body, err := json.Marshal(map[string]string{"format": "jsonl", "label": test.label})
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/export", bytes.NewReader(body))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var saved struct{ Name, Folder string }
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &saved) != nil {
			t.Fatalf("export failed for %q: %d %s", test.label, w.Code, w.Body.String())
		}
		pattern := `^PradoView-demo-\d{4}-\d{2}-\d{2}_\d{2}-\d{2}-\d{2}` + regexp.QuoteMeta(test.suffix) + `(-\d+)?\.jsonl$`
		if !regexp.MustCompile(pattern).MatchString(saved.Name) || saved.Folder != c.options.ExportDir {
			t.Fatalf("unexpected export for %q: %+v", test.label, saved)
		}
		if _, err := os.Stat(filepath.Join(saved.Folder, saved.Name)); err != nil {
			t.Fatal(err)
		}
	}
}

type failingReader struct {
	sample telemetry.Snapshot
	calls  int
	closed bool
}

func (r *failingReader) Next(context.Context) (telemetry.Snapshot, error) {
	r.calls++
	if r.calls > 1 {
		return telemetry.Snapshot{}, errors.New("cable unplugged")
	}
	return r.sample, nil
}
func (r *failingReader) Close() error { r.closed = true; return nil }
func TestDisconnectPreservesLastGoodDataAndReleasesPort(t *testing.T) {
	c := testController(t)
	sample, err := newDemo().Next(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	r := &failingReader{sample: sample}
	c.options.Open = func(string) (reader, error) { return r, nil }
	if err := c.Start("serial", "other-port"); err == nil {
		t.Fatal("unlisted serial device accepted")
	}
	if err := c.Start("serial", "test-port"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return c.State().Status == "error" })
	if !r.closed || c.State().Count != 1 || len(c.State().History) != 1 {
		t.Fatal("disconnect lost the recording or leaked port ownership")
	}
	if _, err := c.Export("jsonl"); err != nil {
		t.Fatal(err)
	}
}

func TestReplayValidationDoesNotReplaceGoodRecording(t *testing.T) {
	c := testController(t)
	s, err := newDemo().Next(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.Encode(s)
	if err := c.Load(bytes.NewReader(buf.Bytes())); err != nil {
		t.Fatal(err)
	}
	session := c.State().Session
	for _, bad := range []string{"not json", buf.String() + buf.String(), ""} {
		if err := c.Load(strings.NewReader(bad)); err == nil {
			t.Fatal("invalid recording accepted")
		}
		if c.State().Session != session {
			t.Fatal("invalid import replaced the current recording")
		}
	}
}

func TestOpenRecordingKeepsOnlyCurrentReplay(t *testing.T) {
	c := testController(t)
	s, err := newDemo().Next(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	handler := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	open := func() string {
		t.Helper()
		req := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/open", bytes.NewReader(data))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("opening recording returned %d: %s", rec.Code, rec.Body.String())
		}
		return c.replay.Name()
	}
	checkRemoved := func(path string) {
		t.Helper()
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("replay file still exists at %s: %v", path, err)
		}
	}

	first := open()
	second := open()
	checkRemoved(first)
	sessions, err := os.ReadDir(filepath.Join(c.options.DataDir, "sessions"))
	if err != nil || len(sessions) != 0 {
		t.Fatalf("replay wrote to the sessions directory: %v, %v", sessions, err)
	}
	if _, err := c.Export("csv"); err != nil {
		t.Fatal(err)
	}
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	checkRemoved(second)
	c.Stop()
	waitFor(t, func() bool { return c.State().Status == "stopped" })
	third := open()
	c.Close()
	checkRemoved(third)
}

func TestSlowClientsAndHistoryAreBounded(t *testing.T) {
	c := testController(t)
	_, ch := c.Subscribe()
	c.mu.Lock()
	for i := 0; i < maxHistory+2; i++ {
		c.addLocked(Sample{Time: time.Unix(int64(i), 0)})
	}
	for i := 0; i < 100; i++ {
		c.sendLocked("sample", Sample{})
	}
	subscribers := len(c.subscribers)
	c.mu.Unlock()
	if subscribers != 0 {
		t.Fatal("slow client was not disconnected")
	}
	for range ch {
	} // queue drains and closes instead of blocking capture
	c.Unsubscribe(ch)
	s := c.State()
	if len(s.History) != maxHistory || s.Count != maxHistory+2 || s.History[0].Time.Unix() != 2 {
		t.Fatal("history bound or chronological order failed")
	}
}

func TestLoopbackAPIRequiresTokenHostAndSameOrigin(t *testing.T) {
	c := testController(t)
	h := (&Server{controller: c}).handler("/secret/", "127.0.0.1:1234")
	cases := []struct {
		path, host, origin, method, body string
		status                           int
	}{
		{"/secret/", "127.0.0.1:1234", "", "GET", "", 200},
		{"/", "127.0.0.1:1234", "", "GET", "", 404},
		{"/secret/", "evil.example", "", "GET", "", 404},
		{"/secret/api/start", "127.0.0.1:1234", "https://evil.example", "POST", `{"source":"demo"}`, 403},
		{"/secret/api/start", "127.0.0.1:1234", "", "GET", "", 404},
		{"/secret/api/start", "127.0.0.1:1234", "", "POST", `{"source":"invalid"}`, 409},
	}
	for _, test := range cases {
		r := httptest.NewRequest(test.method, "http://"+test.host+test.path, strings.NewReader(test.body))
		r.Header.Set("Origin", test.origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != test.status {
			t.Fatalf("%+v got %d: %s", test, w.Code, w.Body.String())
		}
	}
	if c.State().Status != "ready" {
		t.Fatal("rejected request started capture")
	}
}

func TestFullRecordingSurvivesHistoryLimit(t *testing.T) {
	c := testController(t)
	s, err := newDemo().Next(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	for i := 0; i < maxHistory+2; i++ {
		for j := range s.Packets {
			s.Packets[j].Time = time.Unix(int64(i+100), int64(j))
		}
		enc.Encode(s)
	}
	if err := c.Load(&buf); err != nil {
		t.Fatal(err)
	}
	out, err := c.Export("jsonl")
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(b, []byte{'\n'}) != maxHistory+2 {
		t.Fatal("export clipped to chart history")
	}
	if len(c.State().History) != maxHistory {
		t.Fatal("chart history was not bounded")
	}
	timeline := c.State().Timeline
	if timeline == nil || timeline.Start.Unix() != 100 || timeline.End.Unix() != maxHistory+101 {
		t.Fatal("timeline does not cover the recording", timeline)
	}
	for _, start := range []int64{100, 100 + checkpointInterval, 100 + maxHistory - 10} {
		window, err := c.recordingWindow(context.Background(), timeline.ID, start*1000, (start+3)*1000)
		if err != nil || len(window.Samples) < 4 {
			t.Fatal("recorded window unavailable", start, err)
		}
		if first := window.Samples[0].Time.Unix(); first != max(100, start-1) {
			t.Fatal("seek skipped the leading sample", start, first)
		}
		if last := window.Samples[len(window.Samples)-1].Time.Unix(); last != start+4 {
			t.Fatal("seek did not return the trailing sample", start, last)
		}
	}
	if filepath.Dir(out) != c.options.ExportDir {
		t.Fatal("export went outside selected folder")
	}
}
