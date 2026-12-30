package gui

import (
	"context"
	"fmt"
	"time"

	"github.com/acheronfail/prado_view/internal/obd"
)

type srsRequest struct {
	ctx    context.Context
	result chan srsResult
}
type srsResult struct {
	report obd.SRSReport
	err    error
}

// ReadSRS reserves the same adapter as engine polling, but never starts a
// recording. Holding obdScan also excludes discovery during a one-shot read.
func (c *Controller) ReadSRS(parent context.Context, name string) (obd.SRSReport, error) {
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
		req := srsRequest{ctx, make(chan srsResult, 1)}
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
	if c.closed || c.obdCancel != nil || c.cancel != nil || c.recording != nil {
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
	port, err := c.openOBD(ctx, name)
	if err != nil {
		return obd.SRSReport{}, err
	}
	defer port.Close()
	stop := context.AfterFunc(ctx, func() { port.Close() })
	defer stop()
	return obd.ReadPradoSRS(ctx, port)
}
