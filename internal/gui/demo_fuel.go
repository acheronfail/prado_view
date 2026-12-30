package gui

import (
	"github.com/acheronfail/prado_view/internal/telemetry"
	"context"
	"fmt"
	"time"
)

func (d *demo) CanChangeFuel() bool { return true }
func (d *demo) SetFuel(ctx context.Context, target string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if target != "gas" && target != "petrol" {
		return fmt.Errorf("choose gas or petrol")
	}
	if d.check.State == "active" {
		return fmt.Errorf("restore injector overrides before changing fuel")
	}
	d.fuelSelection = target
	d.actions = append(d.actions, telemetry.ECUAction{Kind: "fuel_action", Time: time.Now().UTC(), Operation: "fuel_select", Fuel: target, ObservedMode: target, Result: "verified", Simulated: true})
	return nil
}
