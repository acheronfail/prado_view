package gui

import (
	"context"
	"fmt"
	"time"

	"github.com/acheronfail/prado_view/internal/obd"
)

// ReadSRS reserves the same adapter as engine polling, but never starts a
// recording. Holding obdScan also excludes discovery during a one-shot read.
func (c *Controller) ReadSRS(parent context.Context, name string) (obd.SRSReport, error) {
	if !c.obdScan.TryLock() {
		return obd.SRSReport{}, fmt.Errorf("OBD adapter busy")
	}
	defer c.obdScan.Unlock()
	c.mu.Lock()
	if c.closed || c.obdCancel != nil || c.cancel != nil || c.recording != nil {
		c.mu.Unlock()
		return obd.SRSReport{}, fmt.Errorf("disconnect LPG and engine OBD before reading SRS")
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
