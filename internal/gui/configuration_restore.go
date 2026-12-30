package gui

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"context"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"time"
)

type configurationRestore struct {
	Heating    *config.HeatingEdit  `json:"heating_edit,omitempty"`
	Strategy   *config.StrategyEdit `json:"strategy_edit,omitempty"`
	LevelRange *config.LevelRange   `json:"level_range,omitempty"`
	Expected   []byte               `json:"expected"`
	Target     []byte               `json:"target"`
}
type configurationComparison struct {
	Heating    *config.HeatingEdit  `json:"heating_edit,omitempty"`
	Strategy   *config.StrategyEdit `json:"strategy_edit,omitempty"`
	LevelRange *config.LevelRange   `json:"level_range,omitempty"`
	Current    configurationView    `json:"current"`
	Target     configurationView    `json:"target"`
	Comparison config.Comparison    `json:"comparison"`
	Source     string               `json:"source"`
	Session    string               `json:"session,omitempty"`
}

func compareConfigurationFiles(current, target []byte) (configurationComparison, error) {
	cmp, err := config.CompareRestoreConfigurations(current, target, nil)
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
	cmp, err := config.CompareRestoreConfigurations(current.Data, target, current.reads)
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

	return configurationComparison{Current: current, Target: file, Comparison: cmp, Source: "ecu", Session: session}, nil
}
func (c *Controller) RestoreConfiguration(ctx context.Context, session string, expected, target []byte) (changeoverApplied, error) {
	return c.restoreConfiguration(ctx, session, expected, target, nil, nil, nil)
}
func (c *Controller) RestoreLevelRange(ctx context.Context, session string, expected, target []byte, refs config.LevelRange) (changeoverApplied, error) {
	if e := config.ValidateLevelRangeTarget(expected, target, refs); e != nil {
		return changeoverApplied{}, e
	}
	return c.restoreConfiguration(ctx, session, expected, target, &refs, nil, nil)
}
func (c *Controller) restoreConfiguration(ctx context.Context, session string, expected, target []byte, refs *config.LevelRange, strategy *config.StrategyEdit, heating *config.HeatingEdit) (changeoverApplied, error) {
	if _, err := config.OpenDocument(expected); err != nil {
		return changeoverApplied{}, err
	}
	result := &configurationResult{name: "PradoView-configuration.ml8", restore: &configurationRestore{Expected: expected, Target: target, LevelRange: refs, Strategy: strategy, Heating: heating}}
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
	return d.restoreConfiguration(ctx, expected, target, preserve, nil, nil, nil)
}
func (d *demo) RestoreLevelRange(ctx context.Context, expected, target []byte, refs config.LevelRange, preserve func(config.Readback, telemetry.ECUAction) (string, error)) (config.Readback, error) {
	if e := config.ValidateLevelRangeTarget(expected, target, refs); e != nil {
		return config.Readback{}, e
	}
	return d.restoreConfiguration(ctx, expected, target, preserve, &refs, nil, nil)
}
func (d *demo) restoreConfiguration(ctx context.Context, expected, target []byte, preserve func(config.Readback, telemetry.ECUAction) (string, error), refs *config.LevelRange, strategy *config.StrategyEdit, heating *config.HeatingEdit) (result config.Readback, err error) {
	event := telemetry.ECUAction{Kind: "configuration_action", Operation: "restore_configuration", Time: time.Now().UTC(), Result: "rejected", Simulated: true, CompleteConfiguration: true}
	if strategy != nil {
		event.Operation = "change_strategy"
		if strategy.ResetMap {
			event.Operation = "reset_map"
		}
	}
	if refs != nil {
		event.Operation = "calibrate_level"
	}
	defer func() {
		if err != nil {
			event.Error = err.Error()
		}
		d.actions = append(d.actions, event)
	}()
	if preserve == nil {
		return result, fmt.Errorf("configuration loading requires a saved backup")
	}
	if err = ctx.Err(); err != nil {
		return
	}
	if d.check.Mask != 0 {
		return result, fmt.Errorf("restore injector overrides before loading")
	}
	current, e := d.InspectConfiguration(ctx, "demo.ml8")
	if e != nil {
		return result, e
	}
	cmp, e := config.CompareConfigurations(expected, current.Data)
	if e != nil {
		return result, e
	}
	if len(cmp.Differences) > 0 {
		return result, fmt.Errorf("ECU configuration changed; compare the file again before loading")
	}
	if refs != nil {
		if e = checkLevelReadback(current, *refs); e != nil {
			return result, e
		}
		raw, _ := refs.Bytes()
		event.Parameters = append(event.Parameters, telemetry.Parameter{Record: 18, Hex: hex.EncodeToString(raw), Time: time.Now().UTC()})
	}
	var plan config.RestorePlan
	if heating != nil {
		plan, e = config.PlanHeatingRestore(current, target, *heating)
	} else if strategy != nil {
		plan, e = config.PlanStrategyRestore(current, target, *strategy)
	} else if refs == nil {
		plan, e = config.PlanRestore(current, target)
	} else {
		plan, e = config.PlanLevelRangeRestore(current, target, *refs)
	}
	if e != nil {
		return result, e
	}
	prepared := event
	prepared.Result = "prepared"
	for _, w := range plan.Writes {
		a := telemetry.ActionWrite{Record: w.Record, Vector: w.Vector, Hex: hex.EncodeToString(w.Data), Time: time.Now().UTC()}
		if w.Row >= 0 {
			row := uint16(w.Row)
			a.Index = &row
		}
		if w.Column >= 0 {
			col := uint16(w.Column)
			a.Column = &col
		}
		prepared.Writes = append(prepared.Writes, a)
	}
	if refs != nil {
		prepared.Writes = append(prepared.Writes, telemetry.ActionWrite{Record: 18, Hex: "0000", Time: time.Now().UTC()})
	}

	event.Backup, err = preserve(current, prepared)
	if err != nil {
		return
	}
	if err = ctx.Err(); err != nil {
		return
	}
	if refs != nil {
		fresh, e := d.InspectConfiguration(ctx, "demo.ml8")
		if e != nil {
			return result, e
		}
		if e = checkLevelReadback(fresh, *refs); e != nil {
			return result, e
		}
		cmp, e := config.CompareConfigurations(current.Data, fresh.Data)
		if e != nil || len(cmp.Differences) != 0 {
			return result, fmt.Errorf("demo configuration changed during backup")
		}
	}
	if heating != nil {
		fresh, e := d.InspectConfiguration(ctx, "demo.ml8")
		if e != nil {
			return result, e
		}
		same, e := config.CompareConfigurations(current.Data, fresh.Data)
		if e != nil || len(same.Differences) > 0 {
			return result, fmt.Errorf("demo configuration changed during backup")
		}
		if _, e = config.PlanHeatingRestore(fresh, target, *heating); e != nil {
			return result, e
		}
	}
	if strategy != nil {
		fresh, e := d.InspectConfiguration(ctx, "demo.ml8")
		if e != nil {
			return result, e
		}
		same, e := config.CompareConfigurations(current.Data, fresh.Data)
		if e != nil || len(same.Differences) > 0 {
			return result, fmt.Errorf("demo configuration changed during backup")
		}
		if _, e = config.PlanStrategyRestore(fresh, target, *strategy); e != nil {
			return result, e
		}
	}
	if d.configuration == nil {
		d.configuration = map[config.Query][]byte{}
	}
	event.Result = "unverified"
	event.WriteAttempted = true
	for i, w := range plan.Writes {
		back := d.configuration[w.Query]
		if back == nil {
			for _, r := range current.Reads {
				if r.Query == w.Query {
					back = r.Data
					break
				}
			}
		}
		data, e := w.ApplyToRead(back)
		if e != nil {
			return result, e
		}
		d.configuration[w.Query] = data
		a := prepared.Writes[i]
		a.Acknowledged = true
		event.Writes = append(event.Writes, a)
	}
	event.Acknowledged = true
	event.Finalized = true
	event.Started = true
	event.Reconnected = true
	result, err = d.InspectConfiguration(context.WithoutCancel(ctx), "demo.ml8")
	if err != nil {
		return
	}
	cmp, err = config.CompareRestoreConfigurations(result.Data, target, result.Reads)
	if err != nil {
		return
	}
	for _, diff := range cmp.Differences {
		if !diff.Unavailable {
			return result, fmt.Errorf("demo readback did not match target")
		}
	}
	if refs != nil {
		if err = checkLevelReadback(result, *refs); err != nil {
			return
		}
		d.configuration[config.Query{Record: 18, Row: -1, Column: -1}] = []byte{0, 0}
		event.Writes = append(event.Writes, telemetry.ActionWrite{Record: 18, Hex: "0000", Time: time.Now().UTC(), Acknowledged: true})
		result, err = d.InspectConfiguration(context.WithoutCancel(ctx), "demo.ml8")
		if err != nil {
			return
		}
		if err = checkLevelReadback(result, config.LevelRange{}); err != nil {
			return
		}
	}

	if d.profile != nil {
		profile := *d.profile
		profile.Parameters = append([]telemetry.Parameter(nil), d.profile.Parameters...)
		for i, parameter := range profile.Parameters {
			for _, read := range result.Reads {
				if read.Available && read.Record == parameter.Record && read.Vector == parameter.Vector && read.Row == -1 && read.Column == -1 {
					profile.Parameters[i].Hex = hex.EncodeToString(read.Data)
				}
			}
		}
		d.profile = &profile
	}
	event.Result = "verified"
	return
}
