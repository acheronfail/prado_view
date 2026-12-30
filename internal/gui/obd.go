package gui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/acheronfail/prado_view/internal/obd"
	"github.com/acheronfail/prado_view/internal/obdble"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

type OBDState struct {
	Inspection        *obd.DiagnosticReport `json:"inspection,omitempty"`
	DiagnosticCommand string                `json:"diagnostic_command,omitempty"`
	CompressorEnabled bool                  `json:"compressor_enabled"`
	Diagnostics       bool                  `json:"diagnostics"`
	Status            string                `json:"status"`
	Device            string                `json:"device,omitempty"`
	Error             string                `json:"error,omitempty"`
	RateHz            float64               `json:"rate_hz,omitempty"`
	Sample            *obd.Sample           `json:"sample,omitempty"`
}

func (c *Controller) OBD() OBDState {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.obdState
	if state.Status == "" {
		state.Status = "disconnected"
	}
	return state
}

func (c *Controller) ConnectOBD(name string, diagnostics bool, compressor bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return fmt.Errorf("Prado View is closing")
	}
	if c.obdCancel != nil {
		return fmt.Errorf("disconnect the OBD adapter before reconnecting")
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.obdCancel = cancel
	c.obdDone = make(chan struct{})
	c.obdState = OBDState{Status: "connecting", Device: name, Diagnostics: diagnostics, CompressorEnabled: compressor}
	c.srsRequests = make(chan srsRequest)
	c.diagnosticRequests = make(chan diagnosticRequest)
	go c.runOBD(ctx, name, diagnostics, compressor, c.obdDone, c.srsRequests, c.diagnosticRequests)
	return nil
}

// A connected adapter still owns its side of the capture while it shuts down.
func (c *Controller) obdLiveLocked() bool {
	return c.obdCancel != nil && c.obdState.Sample != nil
}

func (c *Controller) DisconnectOBD() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.obdCancel != nil {
		c.obdState.Status = "stopping"
		c.obdCancel()
	}
}

func (c *Controller) openOBD(ctx context.Context, name string) (io.ReadWriteCloser, error) {
	if c.options.OpenOBD != nil {
		return c.options.OpenOBD(ctx, name)
	}
	return obdble.Open(ctx, name, 25*time.Second)
}

func (c *Controller) runOBD(ctx context.Context, name string, diagnostics bool, compressor bool, done chan struct{}, requests <-chan srsRequest, inspections <-chan diagnosticRequest) {
	var failure error
	defer func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.obdCancel = nil
		c.srsRequests = nil
		c.diagnosticRequests = nil
		c.obdState.Inspection = nil
		c.obdState.DiagnosticCommand = ""
		if c.cancel == nil && c.recording != nil {
			if err := c.finishRecordingLocked(); err != nil {
				c.state.Error = fmt.Sprintf("Save recording: %v", err)
			}
			c.sendLocked("state", c.state)
		}
		c.obdState.Status = "disconnected"
		if failure != nil && ctx.Err() == nil {
			c.obdState.Status = "error"
			c.obdState.Error = failure.Error()
		}
		close(done)
	}()
	port, err := c.openOBD(ctx, name)
	if err != nil {
		failure = err
		return
	}
	defer port.Close()
	stop := context.AfterFunc(ctx, func() { port.Close() })
	defer stop()
	traced := &diagnosticPort{ReadWriter: port, progress: func(command string) {
		c.mu.Lock()
		c.obdState.DiagnosticCommand = command
		c.mu.Unlock()
	}}
	client, err := obd.ConnectPrado(ctx, traced)
	if err != nil {
		failure = err
		return
	}
	client.SetDiagnostics(diagnostics)
	client.SetCompressor(compressor)
	var baseline srsBaseline
	firstSample := true
	var previous time.Time
	var average float64
	poll := func() error {
		sample, err := client.NextTrims(ctx)
		if err != nil {
			return err
		}
		c.mu.Lock()
		if ctx.Err() == nil {
			if firstSample && c.recording == nil {
				if c.cancel == nil {
					c.resetRecordingLocked()
					c.state = State{Status: "ready", Started: sample.Time, Session: fmt.Sprintf("obd-%d", sample.Time.UnixNano())}
				}
				if err := c.beginRecordingLocked(sample.Time); err != nil {
					c.obdState.Error = fmt.Sprintf("Start recording: %v", err)
				}
				c.sendLocked("state", c.state)
			}
			firstSample = false
			c.obdState.Status = "connected"
			c.obdState.Sample = &sample
			// Serial snapshots already carry the latest OBD cycle. Save OBD
			// on its own when those snapshots are unavailable. Demo history
			// is backfilled before adding any current OBD readings.
			gasSuppliesOBD := c.state.Source == "serial" && (c.state.Status == "live" || c.state.Status == "recording")
			fillingDemoHistory := c.state.Source == "demo" && c.state.Status == "connecting"
			if !gasSuppliesOBD && !fillingDemoHistory {
				s := telemetry.Snapshot{Time: sample.Time, Engine: &sample, EngineOnly: true}
				if err := c.captureSampleLocked(s, true); err != nil {
					c.obdState.Error = fmt.Sprintf("Save recording: %v", err)
				}
			}
			if !previous.IsZero() {
				seconds := sample.Time.Sub(previous).Seconds()
				if average == 0 {
					average = seconds
				} else {
					average = .8*average + .2*seconds
				}
				if average > 0 {
					c.obdState.RateHz = 1 / average
				}
			}
			previous = sample.Time
		}
		c.mu.Unlock()
		return nil
	}
	setTarget := func(status string) {
		c.mu.Lock()
		defer c.mu.Unlock()
		if ctx.Err() == nil {
			c.obdState.Status = status
			c.obdState.DiagnosticCommand = ""
			c.obdState.RateHz = 0
		}
	}
	for ctx.Err() == nil {
		// Only switch protocols between complete engine cycles. Keep the port,
		// recording and gas ECU running while engine data is unavailable.
		restore := false
		select {
		case req := <-inspections:
			if req.ctx.Err() != nil {
				continue
			}
			restore = req.plan.IsModule()
			if req.plan.Target() == "58" {
				baseline = srsBaseline{}
			}
			if restore {
				setTarget("module")
			}
			report, readErr := c.loggedDiagnostics(ctx, name, req, client, traced, poll)
			req.result <- diagnosticResult{report, readErr}
			if errors.Is(readErr, obd.ErrDiagnosticLink) {
				failure = readErr
				return
			}
		case req := <-requests:
			if req.ctx.Err() != nil {
				continue
			}
			if ctx.Err() != nil {
				req.result <- srsResult{err: ctx.Err()}
				return
			}
			restore = true
			setTarget("srs")
			report, readErr := c.loggedSRS(name, &baseline, req, client, traced)
			req.result <- srsResult{report, readErr}
		default:
		}
		if restore {
			setTarget("connecting")
			if err := client.ResumePrado(ctx, traced); err != nil {
				failure = fmt.Errorf("resume engine polling: %w", err)
				return
			}
			previous, average = time.Time{}, 0
		}
		if err := poll(); err != nil {
			failure = err
			return
		}

	}
}

func obdRoutes(mux *http.ServeMux, c *Controller) {
	mux.HandleFunc("POST /api/obd/diagnostics", c.handleDiagnosticRead)
	mux.HandleFunc("POST /api/obd/srs", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Device       string `json:"device"`
			Label        string `json:"label"`
			Availability bool   `json:"availability"`
			ScanOnly     bool   `json:"scan_only"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body); err != nil || body.Device == "" || len(body.Device) > 100 {
			fail(w, 400, fmt.Errorf("choose an OBD Bluetooth adapter"))
			return
		}
		if len([]rune(body.Label)) > 100 {
			fail(w, 400, fmt.Errorf("capture label is too long"))
			return
		}
		report, err := c.runSRSSession(r.Context(), body.Device, srsRequest{label: body.Label, availability: body.Availability, scanOnly: body.ScanOnly})
		if err != nil && report.Error == "" {
			fail(w, 409, err)
			return
		}
		// Preserve partial replies if a later read failed.
		jsonOut(w, report)
	})
	mux.HandleFunc("POST /api/obd/srs/clear", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Device       string `json:"device"`
			SnapshotID   string `json:"snapshot_id"`
			Confirmation string `json:"confirmation"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body); err != nil || body.Device == "" || body.SnapshotID == "" || body.Confirmation != "CLEAR SRS" {
			fail(w, 400, fmt.Errorf("confirm clearing all SRS codes for the latest snapshot"))
			return
		}
		report, err := c.srsSession(r.Context(), body.Device, body.SnapshotID)
		if err != nil && report.Error == "" {
			fail(w, 409, err)
			return
		}
		jsonOut(w, report)
	})
	mux.HandleFunc("POST /api/obd/scan", func(w http.ResponseWriter, r *http.Request) {
		if !c.obdScan.TryLock() {
			fail(w, 409, fmt.Errorf("Bluetooth scan already in progress"))
			return
		}
		defer c.obdScan.Unlock()
		state := c.OBD()
		if state.Status == "connecting" || state.Status == "connected" || state.Status == "srs" || state.Status == "module" || state.Status == "stopping" {
			fail(w, 409, fmt.Errorf("disconnect OBD before scanning"))
			return
		}
		scan := c.options.ScanOBD
		if scan == nil {
			scan = obdble.Scan
		}
		devices, err := scan(r.Context(), 5*time.Second)
		if err != nil {
			fail(w, 500, err)
			return
		}
		if devices == nil {
			devices = []obdble.Device{}
		}
		jsonOut(w, devices)
	})
	mux.HandleFunc("GET /api/obd", func(w http.ResponseWriter, r *http.Request) { jsonOut(w, c.OBD()) })
	mux.HandleFunc("POST /api/obd/connect", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Device      string `json:"device"`
			Diagnostics *bool  `json:"diagnostics"`
			Compressor  *bool  `json:"compressor"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body); err != nil || body.Device == "" || len(body.Device) > 100 {
			fail(w, 400, fmt.Errorf("choose an OBD Bluetooth adapter"))
			return
		}
		diagnostics := body.Diagnostics == nil || *body.Diagnostics
		compressor := body.Compressor == nil || *body.Compressor
		if err := c.ConnectOBD(body.Device, diagnostics, compressor); err != nil {
			fail(w, 409, err)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("POST /api/obd/disconnect", func(w http.ResponseWriter, r *http.Request) { c.DisconnectOBD(); w.WriteHeader(http.StatusAccepted) })
}
