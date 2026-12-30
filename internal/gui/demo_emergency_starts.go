package gui

import (
	"github.com/acheronfail/prado_view/internal/config"
	"context"
	"fmt"
	"time"

	"github.com/acheronfail/prado_view/internal/telemetry"
)

func (d *demo) CanResetEmergencyStarts() bool { return true }
func (d *demo) ResetEmergencyStarts(ctx context.Context, expected byte, preserve func(telemetry.ECUAction) error) (err error) {
	event := telemetry.ECUAction{Kind: "diagnosis_action", Time: time.Now().UTC(), Operation: "reset_emergency_starts", Result: "rejected", Simulated: true}
	defer func() {
		if err != nil {
			event.Error = err.Error()
		}
		d.actions = append(d.actions, event)
	}()
	if err = ctx.Err(); err != nil {
		return err
	}
	if d.check.State == "active" || d.check.Mask != 0 {
		return fmt.Errorf("restore injector overrides before resetting used starts")
	}
	if expected == 0 || d.emergencyStarts != expected {
		return fmt.Errorf("used-start count changed; refresh before resetting")
	}
	if preserve == nil {
		return fmt.Errorf("used-start reset requires saved evidence")
	}
	sample, e := d.at(ctx, time.Now().UTC())
	if e != nil {
		return e
	}
	event.Before = sample.Diagnosis
	prepared := event
	prepared.Result = "prepared"
	if err = preserve(prepared); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if d.emergencyStarts != expected || d.check.Mask != 0 {
		return fmt.Errorf("used-start evidence changed before reset")
	}
	if e = d.markUserConfiguration(); e != nil {
		return e
	}
	d.emergencyStarts = 0
	sample, e = d.at(context.Background(), time.Now().UTC())
	if e != nil {
		return e
	}
	event.After = sample.Diagnosis
	event.Result = "verified"
	completed := time.Now().UTC()
	event.CompletedAt = &completed
	return nil
}

func (d *demo) markUserConfiguration() error {
	metadata, e := (configurationDemoSource{settings: d.changeover, overrides: d.configuration}).ReadParameter(53, -1, -1, true)
	if e != nil {
		return e
	}
	metadata[0] &^= 128
	if d.configuration == nil {
		d.configuration = map[config.Query][]byte{}
	}
	d.configuration[config.Query{Record: 53, Row: -1, Column: -1, Vector: true}] = metadata

	return nil
}
