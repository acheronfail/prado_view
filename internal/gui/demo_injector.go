package gui

import (
	"context"
	"fmt"
	"time"

	"github.com/acheronfail/prado_view/internal/acquisition"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

func (d *demo) InjectorStatus() telemetry.InjectorStatus {
	v := d.check
	v.Supported = true
	if v.State == "" {
		v.State = "ready"
	}
	return v
}
func (d *demo) DrainInjectorActions() []telemetry.InjectorAction {
	a := d.actions
	d.actions = nil
	return a
}
func (d *demo) StartInjectorCheck(ctx context.Context, ch string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if d.check.State == "active" {
		return fmt.Errorf("restore the current check first")
	}
	if d.last == nil || d.last.Main.FuelMode != "gas" || d.last.Main.RPM == 0 {
		return fmt.Errorf("the engine must be running on gas")
	}
	for i, id := range telemetry.Channels {
		if id != ch {
			continue
		}
		if d.last.Gas[i].Milliseconds == nil || *d.last.Gas[i].Milliseconds <= 0 {
			return fmt.Errorf("no active timing signal for this ECU channel")
		}
		now := time.Now().UTC()
		mask := uint16(1 << uint(i))
		zero := uint16(0)
		d.check = telemetry.InjectorStatus{Kind: "channel", Mask: mask, Supported: true, State: "active", Channel: ch, Expires: now.Add(acquisition.InjectorCheckDuration)}
		d.actions = append(d.actions, telemetry.InjectorAction{Kind: "injector_action", Time: now, Operation: "start", Channel: ch, Mask: mask, Baseline: &zero, Readback: &mask, Result: "verified", Expires: d.check.Expires, Simulated: true})
		return nil
	}
	return fmt.Errorf("unknown ECU channel")
}
func (d *demo) RestoreInjectorCheck() error { d.restoreCheck("restore", time.Now().UTC()); return nil }
func (d *demo) restoreCheck(operation string, now time.Time) {
	if d.check.State != "active" {
		return
	}
	zero := uint16(0)
	kind := "injector_action"
	if d.check.Kind == "bank" {
		kind = "bank_action"
	}
	d.actions = append(d.actions, telemetry.InjectorAction{Kind: kind, Time: now, Operation: operation, Channel: d.check.Channel, Readback: &zero, Result: "verified", Simulated: true})
	d.check.Mask = 0
	d.check.State = "restored"
	d.check.Expires = time.Time{}
}
