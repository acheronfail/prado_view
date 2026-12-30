package gui

import (
	"context"
	"fmt"
	"time"

	"github.com/acheronfail/prado_view/internal/telemetry"
)

func (d *demo) CanClearFaults() bool { return true }
func (d *demo) ClearFaults(ctx context.Context, preserve func(telemetry.ECUAction) error) (err error) {
	event := telemetry.ECUAction{Kind: "diagnosis_action", Time: time.Now().UTC(), Operation: "clear_faults", Result: "rejected", Simulated: true}
	defer func() {
		if err != nil {
			event.Error = err.Error()
		}
		d.actions = append(d.actions, event)
	}()
	if err = ctx.Err(); err != nil {
		return err
	}
	if d.check.State == "active" {
		return fmt.Errorf("restore the injector check before clearing faults")
	}
	if d.last == nil || d.last.Diagnosis == nil || preserve == nil {
		return fmt.Errorf("fault clearing requires saved diagnosis evidence")
	}
	event.Before = d.last.Diagnosis
	prepared := event
	prepared.Result = "prepared"
	if err = preserve(prepared); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if d.emergencyStarts > 0 {
		if e := d.markUserConfiguration(); e != nil {
			return e
		}
	}
	d.faults = [5]byte{}
	d.emergencyStarts = 0
	d.faultSeeded = true
	sample, e := d.at(ctx, time.Now().UTC())
	if e != nil {
		return e
	}
	event.After = sample.Diagnosis
	event.Result = "verified"
	return nil
}
