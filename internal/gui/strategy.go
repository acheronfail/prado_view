package gui

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"context"
	"fmt"
)

func (c *Controller) CompareStrategy(ctx context.Context, session string, target []byte, edit config.StrategyEdit) (configurationComparison, error) {
	current, e := c.InspectConfiguration(ctx, session)
	if e != nil {
		return configurationComparison{}, e
	}
	result, e := compareStrategyFiles(current.Data, target, current.reads, edit)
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
func compareStrategyFiles(before, target []byte, reads []config.ReadResult, edit config.StrategyEdit) (configurationComparison, error) {
	cmp, e := config.CompareStrategyConfigurations(before, target, reads, edit)
	if e != nil {
		return configurationComparison{}, e
	}
	a, e := projectConfiguration(before, "First file.ml8", "file", "", nil)
	if e != nil {
		return configurationComparison{}, e
	}
	b, e := projectConfiguration(target, "Edited configuration.ml8", "file", "", nil)
	return configurationComparison{Current: a, Target: b, Comparison: cmp, Source: "file", Strategy: &edit}, e
}
func (c *Controller) RestoreStrategy(ctx context.Context, session string, expected, target []byte, edit config.StrategyEdit) (changeoverApplied, error) {
	if e := config.ValidateStrategyTarget(expected, target, edit); e != nil {
		return changeoverApplied{}, e
	}
	return c.restoreConfiguration(ctx, session, expected, target, nil, &edit, nil)
}
func (d *demo) RestoreStrategy(ctx context.Context, expected, target []byte, edit config.StrategyEdit, preserve func(config.Readback, telemetry.ECUAction) (string, error)) (config.Readback, error) {
	if e := config.ValidateStrategyTarget(expected, target, edit); e != nil {
		return config.Readback{}, e
	}
	return d.restoreConfiguration(ctx, expected, target, preserve, nil, &edit, nil)
}

// Kept outside the serial-owner dispatch: a draft endpoint performs no ECU I/O.
func strategyDraft(data []byte, desired *config.StrategyEdit) (configurationView, error) {
	if desired == nil {
		return configurationView{}, fmt.Errorf("choose an engine strategy change")
	}
	target, e := config.EditStrategy(data, *desired)
	if e != nil {
		return configurationView{}, e
	}
	return projectConfiguration(target, "Edited configuration.ml8", "file", "", nil)
}
