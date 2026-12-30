package gui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/acheronfail/prado_view/internal/obd"
)

type diagnosticRequest struct {
	ctx    context.Context
	plan   obd.DiagnosticPlan
	result chan diagnosticResult
}
type diagnosticResult struct {
	report obd.DiagnosticReport
	err    error
}

func (c *Controller) handleDiagnosticRead(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Device string `json:"device"`
		obd.DiagnosticPlan
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil || dec.Decode(new(any)) != io.EOF || body.Device == "" || len(body.Device) > 100 {
		fail(w, 400, errors.New("invalid OBD diagnostic request"))
		return
	}
	if err := body.Validate(); err != nil {
		fail(w, 400, err)
		return
	}
	report, err := c.readDiagnostics(r.Context(), body.Device, body.DiagnosticPlan)
	if err != nil && report.OperationID == "" {
		fail(w, 409, err)
		return
	}
	jsonOut(w, report)
}

func (c *Controller) readDiagnostics(parent context.Context, device string, plan obd.DiagnosticPlan) (obd.DiagnosticReport, error) {
	if !c.obdScan.TryLock() {
		return obd.DiagnosticReport{}, errors.New("OBD adapter busy")
	}
	defer c.obdScan.Unlock()
	c.mu.Lock()
	state, requests, done, closed := c.obdState, c.diagnosticRequests, c.obdDone, c.closed
	c.mu.Unlock()
	if closed || requests == nil || state.Status != "connected" || state.Device != device || state.Inspection != nil || state.Sample == nil || time.Since(state.Sample.Time) > 5*time.Second {
		return obd.DiagnosticReport{}, errors.New("connect the selected OBD adapter and wait for live data")
	}
	ctx, cancel := context.WithTimeout(parent, 3*time.Minute)
	defer cancel()
	req := diagnosticRequest{ctx: ctx, plan: plan, result: make(chan diagnosticResult, 1)}
	select {
	case requests <- req:
	case <-done:
		return obd.DiagnosticReport{}, errors.New("OBD disconnected")
	case <-ctx.Done():
		return obd.DiagnosticReport{}, ctx.Err()
	}
	// The adapter owner is responsible for draining the in-flight response
	// and finalising its journal, even after the browser navigates away.
	select {
	case result := <-req.result:
		return result.report, result.err
	case <-ctx.Done():
		return obd.DiagnosticReport{}, ctx.Err()
	}
}

func (c *Controller) setInspection(report *obd.DiagnosticReport) {
	c.mu.Lock()
	c.obdState.Inspection = report
	if report == nil {
		c.obdState.DiagnosticCommand = ""
	}
	c.mu.Unlock()
}

func (c *Controller) loggedDiagnostics(link context.Context, name string, req diagnosticRequest, client *obd.Client, port *diagnosticPort, poll func() error) (obd.DiagnosticReport, error) {
	if err := link.Err(); err != nil {
		return obd.DiagnosticReport{}, err
	}
	log, err := c.startDiagnosticLog(name, "obd", req.plan.Label, map[string]any{"action": "read", "target": req.plan.Target(), "scope": req.plan.Scope, "pids": req.plan.PIDs})
	if err != nil {
		return obd.DiagnosticReport{}, fmt.Errorf("start diagnostic log: %w", err)
	}
	port.log = log
	defer func() { port.log = nil; c.setInspection(nil) }()
	partial := obd.DiagnosticReport{DiagnosticPlan: req.plan, Target: req.plan.Target(), Started: time.Now().UTC(), Device: name, LogFile: log.name, OperationID: log.id, Reads: []obd.DiagnosticRead{}}
	publish := func() { snapshot := partial; c.setInspection(&snapshot) }
	publish()
	lastPoll := time.Now()
	report, opErr := client.ReadDiagnostics(req.ctx, req.plan, func(read obd.DiagnosticRead) error {
		partial.Reads = append(partial.Reads, read)
		publish()
		if err := link.Err(); err != nil {
			return err
		}
		if err := req.ctx.Err(); err != nil {
			return err
		}
		if log.err != nil {
			return fmt.Errorf("writing diagnostic journal: %w", log.err)
		}
		// The K-line is serial. Give the normal sampler a turn between
		// requests so combined gas and engine recordings still get fresh data.
		if !req.plan.IsModule() && time.Since(lastPoll) >= 500*time.Millisecond {
			port.sampling = true
			err := poll()
			port.sampling = false
			if err != nil {
				return fmt.Errorf("%w: %w", obd.ErrDiagnosticLink, err)
			}
			lastPoll = time.Now()
		}
		return nil
	})
	report.OperationID, report.Device, report.LogFile = log.id, name, log.name
	if report.Finished.IsZero() {
		report.Finished = time.Now().UTC()
	}
	if opErr != nil {
		report.Error = opErr.Error()
	}
	summary := []string{req.plan.Scope, req.plan.Label}
	for _, read := range report.Reads {
		for _, code := range read.Codes {
			summary = append(summary, read.Request+" "+code.Code)
		}
		if read.Status != "ok" && read.Status != "raw" {
			summary = append(summary, read.Request+" "+read.Status)
		}
	}
	log.event("result", map[string]any{"report": report, "summary": strings.Join(summary, " · ")})
	report.Trace = log.trace
	log.sync()
	if err := errors.Join(log.err, log.file.Close()); err != nil {
		opErr = errors.Join(opErr, fmt.Errorf("incomplete diagnostic journal: %w", err))
		report.Error = opErr.Error()
	}
	return report, opErr
}
