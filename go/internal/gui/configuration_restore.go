package gui

import (
	"aeb.local/client/internal/config"
	"aeb.local/client/internal/telemetry"
	"context"
	"fmt"
	"path/filepath"
)

type configurationRestore struct {
	Expected []byte `json:"expected"`
	Target   []byte `json:"target"`
}
type configurationComparison struct {
	Current    configurationView `json:"current"`
	Target     configurationView `json:"target"`
	Comparison config.Comparison `json:"comparison"`
	Source     string            `json:"source"`
	Session    string            `json:"session,omitempty"`
}

func compareConfigurationFiles(current, target []byte) (configurationComparison, error) {
	cmp, err := config.CompareConfigurations(current, target)
	if err != nil {
		return configurationComparison{}, err
	}
	a, err := projectConfiguration(current, "First file.ml8", "file", "", nil)
	if err != nil {
		return configurationComparison{}, err
	}
	b, err := projectConfiguration(target, "Second file.ml8", "file", "", nil)
	return configurationComparison{Current: a, Target: b, Comparison: cmp, Source: "file"}, err
}
func (c *Controller) CompareConfiguration(ctx context.Context, session string, target []byte) (configurationComparison, error) {
	if _, err := config.OpenDocument(target); err != nil {
		return configurationComparison{}, err
	}
	current, err := c.InspectConfiguration(ctx, session)
	if err != nil {
		return configurationComparison{}, err
	}
	cmp, err := config.CompareConfigurations(current.Data, target)
	if err != nil {
		return configurationComparison{}, err
	}
	file, err := projectConfiguration(target, "Configuration.ml8", "file", "", nil)
	if err != nil {
		return configurationComparison{}, err
	}
	if current.Source != "demo" && config.IsDemoConfiguration(target) {
		cmp.CanRestore = false
		cmp.Reason = "Demo settings cannot be loaded into a vehicle ECU."
	}
	for i := range cmp.Differences {
		d := &cmp.Differences[i]
		if d.Supported && (current.Changeover == nil || (d.Key == "TemperaturaCambio" && current.Changeover.Temperature == nil)) {
			d.Supported = false
			cmp.Blocked++
			cmp.CanRestore = false
			cmp.Reason = "Some saved settings are unavailable from this ECU and cannot be loaded."
		}
	}
	return configurationComparison{Current: current, Target: file, Comparison: cmp, Source: "ecu", Session: session}, nil
}
func (c *Controller) RestoreConfiguration(ctx context.Context, session string, expected, target []byte) (changeoverApplied, error) {
	if _, _, err := config.RestoreSettings(expected, target); err != nil {
		return changeoverApplied{}, err
	}
	result := &configurationResult{name: "GasScope-configuration.ml8", restore: &configurationRestore{Expected: expected, Target: target}}
	if err := c.queueAction(ctx, session, injectorRequest{ctx: ctx, configuration: result, reply: make(chan error, 1)}); err != nil {
		return changeoverApplied{}, err
	}
	source := "ecu"
	c.mu.Lock()
	if c.state.Simulated {
		source = "demo"
	}
	c.mu.Unlock()
	view, err := projectConfiguration(result.data, result.name, source, session, result.reads)
	return changeoverApplied{Configuration: view, Backup: filepath.Base(result.backup), Folder: c.options.ExportDir}, err
}
func (d *demo) RestoreConfiguration(ctx context.Context, expected, target []byte, preserve func(config.Readback, telemetry.ECUAction) (string, error)) (config.Readback, error) {
	if preserve == nil {
		return config.Readback{}, fmt.Errorf("configuration loading requires a saved backup")
	}
	old, desired, err := config.RestoreSettings(expected, target)
	if err != nil {
		return config.Readback{}, err
	}
	current, err := d.InspectConfiguration(ctx, "demo.ml8")
	if err != nil {
		return config.Readback{}, err
	}
	cmp, err := config.CompareConfigurations(expected, current.Data)
	if err != nil {
		return config.Readback{}, err
	}
	if len(cmp.Differences) > 0 {
		return config.Readback{}, fmt.Errorf("ECU configuration changed; compare the file again before loading")
	}
	first := len(d.actions)
	result, err := d.ApplyChangeover(ctx, old, desired, func(before config.Readback, event telemetry.ECUAction) (string, error) {
		event.Operation = "restore_configuration"
		return preserve(before, event)
	})
	for i := first; i < len(d.actions); i++ {
		d.actions[i].Operation = "restore_configuration"
	}
	return result, err
}
