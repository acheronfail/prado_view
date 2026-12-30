package gui

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/acheronfail/prado_view/internal/obd"
)

type srsRequest struct {
	availability bool
	scanOnly     bool
	label        string
	clearID      string
	ctx          context.Context
	result       chan srsResult
}
type srsResult struct {
	report obd.SRSReport
	err    error
}

// ReadSRS reserves the same adapter as engine polling, but never starts a
// recording. Holding obdScan also excludes discovery during a one-shot read.
func (c *Controller) ReadSRS(parent context.Context, name string) (obd.SRSReport, error) {
	return c.srsSession(parent, name, "")
}

func (c *Controller) srsSession(parent context.Context, name, clearID string) (obd.SRSReport, error) {
	return c.runSRSSession(parent, name, srsRequest{clearID: clearID})
}

func (c *Controller) runSRSSession(parent context.Context, name string, req srsRequest) (obd.SRSReport, error) {
	if !c.obdScan.TryLock() {
		return obd.SRSReport{}, fmt.Errorf("OBD adapter busy")
	}
	defer c.obdScan.Unlock()
	c.mu.Lock()
	if !c.closed && c.obdState.Status == "connected" && c.obdState.Device == name && c.srsRequests != nil {
		requests, done := c.srsRequests, c.obdDone
		c.mu.Unlock()
		ctx, cancel := context.WithTimeout(parent, 45*time.Second)
		defer cancel()
		req.ctx = ctx
		req.result = make(chan srsResult, 1)
		select {
		case requests <- req:
		case <-ctx.Done():
			return obd.SRSReport{}, ctx.Err()
		case <-done:
			return obd.SRSReport{}, fmt.Errorf("OBD disconnected")
		}
		// The worker owns the port and restores the engine profile even if the
		// HTTP client leaves before the current adapter command completes.
		select {
		case res := <-req.result:
			return res.report, res.err
		case <-ctx.Done():
			return obd.SRSReport{}, ctx.Err()
		}
	}
	if req.availability || req.scanOnly || req.clearID != "" || c.closed || c.obdCancel != nil || c.cancel != nil || c.recording != nil {
		c.mu.Unlock()
		return obd.SRSReport{}, fmt.Errorf("OBD adapter unavailable for SRS")
	}
	ctx, cancel := context.WithTimeout(parent, 45*time.Second)
	c.obdCancel = cancel
	c.obdDone = make(chan struct{})
	c.obdState = OBDState{Status: "srs", Device: name}
	c.mu.Unlock()
	defer func() {
		cancel()
		c.mu.Lock()
		defer c.mu.Unlock()
		c.obdCancel = nil
		c.obdState = OBDState{Status: "disconnected"}
		close(c.obdDone)
	}()
	req.ctx = ctx
	log, err := c.startSRSLog(name, req)
	if err != nil {
		return obd.SRSReport{}, fmt.Errorf("start SRS log: %w", err)
	}
	var report obd.SRSReport
	port, err := c.openOBD(ctx, name)
	if err == nil {
		defer port.Close()
		stop := context.AfterFunc(ctx, func() { port.Close() })
		defer stop()
		report, err = obd.ReadPradoSRS(ctx, &diagnosticPort{ReadWriter: port, log: log})
	}
	err = c.finishSRSLog(log, req, obd.SRSReport{}, &report, err)
	return report, err
}

// Owned by one runOBD goroutine. A reconnect, new read or clear attempt
// invalidates any earlier confirmation, even if the adapter name is reused.
type srsBaseline struct {
	report   obd.SRSReport
	captured time.Time
}

func (c *Controller) loggedSRS(name string, b *srsBaseline, req srsRequest, engine *obd.Client, port *diagnosticPort) (obd.SRSReport, error) {
	log, err := c.startSRSLog(name, req)
	if err != nil {
		*b = srsBaseline{}
		return obd.SRSReport{}, fmt.Errorf("start SRS log: %w", err)
	}
	before := b.report
	port.log = log
	report, err := b.run(req, engine, port, c.options.DataDir)
	port.log = nil
	err = c.finishSRSLog(log, req, before, &report, err)
	if err != nil {
		*b = srsBaseline{}
	}
	return report, err
}

func (b *srsBaseline) run(req srsRequest, engine *obd.Client, port *diagnosticPort, dir string) (obd.SRSReport, error) {
	previous := *b
	*b = srsBaseline{}
	// A vehicle scan records the ordinary three queries in the journal.
	// It can neither use a previous clear ID nor mint a fresh one.
	if req.scanOnly {
		return obd.ReadPradoSRS(req.ctx, port)
	}
	if req.availability {
		return obd.ReadPradoSRSAvailability(req.ctx, port)
	}
	if req.clearID != "" {
		if req.clearID != previous.report.SnapshotID || time.Since(previous.captured) > 5*time.Minute {
			return obd.SRSReport{}, fmt.Errorf("take a fresh SRS snapshot before clearing")
		}
		return engine.ClearPradoSRS(req.ctx, port, previous.report)
	}
	report, err := obd.ReadPradoSRS(req.ctx, port)
	port.log.stamp(&report)
	if err != nil || len(report.Reads) != 3 || len(report.Reads[2].Candidates) == 0 {
		return report, err
	}
	for _, r := range report.Reads {
		if r.Negative != "" || len(r.Frames) != 1 {
			return report, nil
		}
	}
	// Only offer clearing when the original frames are safely on disk.
	now := time.Now().UTC()
	f, err := os.CreateTemp(filepath.Join(dir, "sessions"), "srs-"+now.Format("20060102T150405Z")+"-*.json")
	if err == nil {
		report.SnapshotID = filepath.Base(f.Name())
		err = json.NewEncoder(f).Encode(report)
		if err == nil {
			err = f.Sync()
		}
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
	}
	if err != nil {
		report.SnapshotID = ""
		report.Error = fmt.Sprintf("Could not save SRS snapshot. Clearing disabled: %v", err)
		return report, err
	}
	*b = srsBaseline{report, now}
	return report, nil
}
