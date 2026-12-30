package gui

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"context"
)

func (c *Controller) CompareHeating(ctx context.Context, session string, target []byte, edit config.HeatingEdit) (configurationComparison, error) {
	current, e := c.InspectConfiguration(ctx, session)
	if e != nil {
		return configurationComparison{}, e
	}
	result, e := compareHeatingFiles(current.Data, target, current.reads, edit)
	if e != nil {
		return result, e
	}
	result.Current = current
	result.Source = "ecu"
	result.Session = session
	if current.Source != "demo" && config.IsDemoConfiguration(target) {
		result.Comparison.CanRestore = false
		result.Comparison.Reason = "Demo settings cannot be loaded into a vehicle ECU."
	}
	return result, nil
}
func compareHeatingFiles(before, target []byte, reads []config.ReadResult, edit config.HeatingEdit) (configurationComparison, error) {
	cmp, e := config.CompareHeatingConfigurations(before, target, reads, edit)
	if e != nil {
		return configurationComparison{}, e
	}
	a, e := projectConfiguration(before, "First file.ml8", "file", "", nil)
	if e != nil {
		return configurationComparison{}, e
	}
	b, e := projectConfiguration(target, "Edited configuration.ml8", "file", "", nil)
	return configurationComparison{Current: a, Target: b, Comparison: cmp, Source: "file", Heating: &edit}, e
}
func (c *Controller) RestoreHeating(ctx context.Context, session string, expected, target []byte, edit config.HeatingEdit) (changeoverApplied, error) {
	if e := config.ValidateHeatingTarget(expected, target, edit); e != nil {
		return changeoverApplied{}, e
	}
	return c.restoreConfiguration(ctx, session, expected, target, nil, nil, &edit)
}
func (d *demo) RestoreHeating(ctx context.Context, expected, target []byte, edit config.HeatingEdit, preserve func(config.Readback, telemetry.ECUAction) (string, error)) (config.Readback, error) {
	if e := config.ValidateHeatingTarget(expected, target, edit); e != nil {
		return config.Readback{}, e
	}
	return d.restoreConfiguration(ctx, expected, target, preserve, nil, nil, &edit)
}
