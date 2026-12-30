package gui

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type srsPort struct {
	io.Reader
	tx     bytes.Buffer
	closed bool
}

func (p *srsPort) Write(b []byte) (int, error) { return p.tx.Write(b) }
func (p *srsPort) Close() error                { p.closed = true; return nil }

func TestSRSRoute(t *testing.T) {
	c := testController(t)
	mux := http.NewServeMux()
	obdRoutes(mux, c)
	post := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("POST", "/api/obd/"+path, strings.NewReader(`{"device":"OBD-AUS"}`)))
		return w
	}
	p := &srsPort{Reader: strings.NewReader("ELM327 v1.5\r>" + strings.Repeat("OK\r>", 9) + "84F05861E1010110\r>84F05861E2010111\r>83F05853915302\r>OK\r>")}
	c.options.OpenOBD = func(ctx context.Context, name string) (io.ReadWriteCloser, error) {
		if name != "OBD-AUS" || c.OBD().Status != "srs" {
			t.Fatal("missing reservation")
		}
		for _, other := range []string{"connect", "srs", "scan"} {
			if w := post(other); w.Code != 409 {
				t.Errorf("overlap %s got %d", other, w.Code)
			}
		}
		return p, nil
	}
	w := post("srs")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "B1153") || strings.Count(w.Body.String(), `"local_data":["01 01"]`) != 2 {
		t.Fatal(w.Code, w.Body.String())
	}
	if !p.closed || c.OBD().Status != "disconnected" || c.recording != nil || c.obdCancel != nil {
		t.Fatal("left a live session")
	}
	if !strings.HasSuffix(p.tx.String(), "21E1\r21E2\r13\rATPC\r") {
		t.Fatal(p.tx.String())
	}
}

func TestSRSBusy(t *testing.T) {
	c := testController(t)
	c.mu.Lock()
	c.obdCancel = func() {}
	c.mu.Unlock()
	defer func() { c.obdCancel = nil }()
	c.options.OpenOBD = func(context.Context, string) (io.ReadWriteCloser, error) {
		t.Fatal("adapter already in use")
		return nil, nil
	}
	if _, err := c.ReadSRS(t.Context(), "OBD-AUS"); err == nil {
		t.Fatal("expected busy")
	}
}

func TestDisconnectCancelsSRSAndReleasesAdapter(t *testing.T) {
	c := testController(t)
	opened := make(chan struct{})
	c.options.OpenOBD = func(ctx context.Context, _ string) (io.ReadWriteCloser, error) {
		close(opened)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	done := make(chan error, 1)
	go func() { _, err := c.ReadSRS(t.Context(), "OBD-AUS"); done <- err }()
	<-opened
	if err := c.Connect("demo", ""); err == nil {
		t.Fatal("demo started during SRS")
	}
	if err := c.Disconnect(); err != nil {
		t.Fatal(err)
	}
	if c.OBD().Status != "disconnected" {
		t.Fatal("still reserved")
	}
	if err := <-done; err != context.Canceled {
		t.Fatalf("got %v", err)
	}
	if err := c.Connect("demo", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ReadSRS(t.Context(), "OBD-AUS"); err == nil {
		t.Fatal("SRS started during LPG")
	}
	if err := c.Disconnect(); err != nil {
		t.Fatal(err)
	}
	if active(c.State().Status) {
		t.Fatal("still connected")
	}
}

func TestDisconnectPreservesReplay(t *testing.T) {
	c := testController(t)
	const replay = `{"time":"2026-01-02T03:04:05Z","engine_only":true,"engine":{"time":"2026-01-02T03:04:05Z"}}`
	if err := c.Load(strings.NewReader(replay)); err != nil {
		t.Fatal(err)
	}
	if err := c.Disconnect(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Export("jsonl"); err != nil {
		t.Fatal(err)
	}
}

func TestDisconnectFinishesRecordingBeforeDiagnostics(t *testing.T) {
	c := testController(t)
	if err := c.Start("demo", ""); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return c.State().RecordingCount > 0 })
	c.mu.Lock()
	c.state.Calibration = &CalibrationState{Active: true}
	c.mu.Unlock()
	if err := c.Disconnect(); err == nil {
		t.Fatal("disconnected during calibration")
	}
	c.mu.Lock()
	c.state.Calibration = nil
	c.mu.Unlock()
	if err := c.Disconnect(); err != nil {
		t.Fatal(err)
	}
	state := c.State()
	if active(state.Status) || state.Recording || !state.HasRecording {
		t.Fatalf("incomplete disconnect: %s", state.Status)
	}
	if _, err := c.Export("jsonl"); err != nil {
		t.Fatal(err)
	}
}

func TestSRSClearRequiresLiveSnapshot(t *testing.T) {
	c := testController(t)
	c.options.OpenOBD = func(context.Context, string) (io.ReadWriteCloser, error) { t.Fatal("unexpected open"); return nil, nil }
	mux := http.NewServeMux()
	obdRoutes(mux, c)
	for _, test := range []struct {
		body   string
		status int
	}{
		{`{"device":"OBD-AUS","snapshot_id":"id"}`, 400},
		{`{"device":"OBD-AUS","confirmation":"CLEAR SRS"}`, 400},
		{`{"device":"OBD-AUS","snapshot_id":"id","confirmation":"CLEAR SRS"}`, 409},
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("POST", "/api/obd/srs/clear", strings.NewReader(test.body)))
		if w.Code != test.status {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}
