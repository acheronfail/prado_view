package gui

import (
	"github.com/acheronfail/prado_view/internal/telemetry"
	"context"
	"fmt"
	"time"
)

func (d *demo) SetBankPetrol(ctx context.Context, bank int, enabled bool) error {
	return d.setPetrolOverride(ctx, bank, "", enabled)
}
func (d *demo) SetChannelPetrol(ctx context.Context, channel string, enabled bool) error {
	return d.setPetrolOverride(ctx, 0, channel, enabled)
}
func (d *demo) setPetrolOverride(ctx context.Context, bank int, channel string, enabled bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if channel == "" && bank != 1 && bank != 2 {
		return fmt.Errorf("choose bank 1 or bank 2")
	}
	if d.check.State == "active" && d.check.Kind != "bank" {
		return fmt.Errorf("restore the single injector check first")
	}
	if d.last == nil {
		return fmt.Errorf("no injector readings")
	}
	if enabled && (d.last.Main.FuelMode != "gas" || d.last.Main.RPM == 0) {
		return fmt.Errorf("the engine must be running on gas")
	}
	var mask uint16
	for i, c := range d.last.Petrol {
		if (channel == "" && c.DisplayGroup == bank || channel != "" && c.Channel == channel) && c.Milliseconds != nil {
			mask |= 1 << uint(i)
		}
	}
	if mask == 0 {
		return fmt.Errorf("no available channels for this ECU bank")
	}
	value := d.check.Mask & ^mask
	if enabled {
		value = d.check.Mask | mask
	}
	state := "active"
	if value == 0 {
		state = "restored"
	}
	d.check = telemetry.InjectorStatus{Kind: "bank", Mask: value, Supported: true, State: state}
	event := telemetry.ECUAction{Kind: "bank_action", Time: time.Now().UTC(), Operation: "bank_override", Bank: bank, Enabled: enabled, Mask: value, Readback: &value, Result: "verified", Simulated: true}
	if channel != "" {
		event.Operation = "channel_override"
		event.Channel = channel
	}
	d.actions = append(d.actions, event)
	return nil
}
