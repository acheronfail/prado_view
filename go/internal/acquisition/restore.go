package acquisition

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"aeb.local/client/internal/config"
	"aeb.local/client/internal/protocol"
	"aeb.local/client/internal/telemetry"
)

// RestoreConfiguration owns a complete reviewed-file transaction. File-backed
// settings are planned from fresh reads; runtime-only state is never sourced
// from a file or a factory default. No operation is sent until the full plan
// passes and the complete backup/prepared audit are durable.
func (s *Session) RestoreConfiguration(ctx context.Context, expected, target []byte, preserve func(config.Readback, telemetry.ECUAction) (string, error)) (config.Readback, error) {
	return s.restoreConfiguration(ctx, expected, target, preserve, nil, nil, nil)
}
func (s *Session) RestoreLevelRange(ctx context.Context, expected, target []byte, refs config.LevelRange, preserve func(config.Readback, telemetry.ECUAction) (string, error)) (config.Readback, error) {
	if e := config.ValidateLevelRangeTarget(expected, target, refs); e != nil {
		return config.Readback{}, e
	}
	return s.restoreConfiguration(ctx, expected, target, preserve, &refs, nil, nil)
}
func (s *Session) RestoreStrategy(ctx context.Context, expected, target []byte, edit config.StrategyEdit, preserve func(config.Readback, telemetry.ECUAction) (string, error)) (config.Readback, error) {
	if e := config.ValidateStrategyTarget(expected, target, edit); e != nil {
		return config.Readback{}, e
	}
	return s.restoreConfiguration(ctx, expected, target, preserve, nil, &edit, nil)
}
func (s *Session) RestoreHeating(ctx context.Context, expected, target []byte, edit config.HeatingEdit, preserve func(config.Readback, telemetry.ECUAction) (string, error)) (config.Readback, error) {
	if e := config.ValidateHeatingTarget(expected, target, edit); e != nil {
		return config.Readback{}, e
	}
	return s.restoreConfiguration(ctx, expected, target, preserve, nil, nil, &edit)
}
func (s *Session) restoreConfiguration(ctx context.Context, expected, target []byte, preserve func(config.Readback, telemetry.ECUAction) (string, error), levelRange *config.LevelRange, strategy *config.StrategyEdit, heating *config.HeatingEdit) (result config.Readback, err error) {
	event := telemetry.ECUAction{Kind: "configuration_action", Operation: "restore_configuration", Time: s.clock(), Result: "rejected", CompleteConfiguration: true}
	if strategy != nil {
		event.Operation = "change_strategy"
		if strategy.ResetMap {
			event.Operation = "reset_map"
		}
	}
	if levelRange != nil {
		event.Operation = "calibrate_level"
	}
	defer func() {
		if err != nil {
			if event.WriteAttempted {
				var fatal *FatalError
				if !errors.As(err, &fatal) {
					err = s.failControl(err)
				}
			}
			event.Error = err.Error()
		}
		s.actions = append(s.actions, event)
	}()
	if config.IsDemoConfiguration(target) {
		return result, fmt.Errorf("demo settings cannot be loaded into a vehicle ECU")
	}
	if _, err = config.OpenDocument(expected); err != nil {
		return
	}
	if _, err = config.OpenDocument(target); err != nil {
		return
	}
	if !s.CanSaveConfiguration() {
		return result, fmt.Errorf("finish any fuel or injector override before loading configuration")
	}
	if preserve == nil {
		return result, fmt.Errorf("configuration loading requires a saved backup")
	}
	before, e := s.InspectConfiguration(config.WithProgressStage(ctx, "Backing up configuration"), "GasScope-before-restore.ml8")
	if e != nil {
		return result, e
	}
	if err = unchangedConfiguration(expected, before.Data); err != nil {
		return
	}
	if levelRange != nil {
		if e = s.checkLevelRange(before, *levelRange); e != nil {
			return result, e
		}
		event.Parameters = append(event.Parameters, telemetry.Parameter{Record: 18, Time: s.clock(), Hex: hex.EncodeToString(mustLevelBytes(*levelRange))})
	}
	var plan config.RestorePlan
	if levelRange != nil {
		plan, e = config.PlanLevelRangeRestore(before, target, *levelRange)
	} else if heating != nil {
		plan, e = config.PlanHeatingRestore(before, target, *heating)
	} else if strategy != nil {
		plan, e = config.PlanStrategyRestore(before, target, *strategy)
	} else {
		plan, e = config.PlanRestore(before, target)
	}
	if e != nil {
		return result, e
	}
	if err = s.configurationPreflight(ctx, &event, true); err != nil {
		return
	}
	serial, e := s.client.ReadParameter(0, -1, -1, true)
	if e != nil {
		return result, s.failControl(e)
	}
	if len(serial) == 0 {
		return result, fmt.Errorf("cannot verify ECU serial number")
	}
	event.Parameters = append(event.Parameters, telemetry.Parameter{Record: 0, Vector: true, Hex: hex.EncodeToString(serial), Time: s.clock()})
	dateBefore, e := s.controlRead(ctx, 30, false, 2, &event)
	if e != nil {
		return result, e
	}
	date, e := config.RestoreDate(s.clock().In(time.Local))
	if e != nil {
		return result, e
	}
	plan.Writes = append(plan.Writes, config.RestoreWrite{ConfigurationWrite: protocol.ConfigurationWrite{Record: 30, Row: -1, Column: -1, Data: date}, Query: config.Query{Record: 30, Row: -1, Column: -1}, Before: dateBefore})
	prepared := event
	prepared.Result = "prepared"
	for _, w := range plan.Writes {
		prepared.Writes = append(prepared.Writes, restoreWriteEvent(w, s.clock()))
	}
	if levelRange != nil {
		prepared.Writes = append(prepared.Writes, telemetry.ActionWrite{Record: 18, Hex: "0000", Time: s.clock()})
	}

	event.Backup, err = preserve(before, prepared)
	if err != nil {
		return result, fmt.Errorf("save configuration backup: %w", err)
	}
	// Re-read the WHOLE reviewed baseline after backup/sync, including fields
	// outside this plan. A slow disk or another ECU client must invalidate it.
	fresh, e := s.InspectConfiguration(config.WithProgressStage(ctx, "Checking ECU settings"), "GasScope-current.ml8")
	if e != nil {
		return result, e
	}
	if err = unchangedConfiguration(before.Data, fresh.Data); err != nil {
		return
	}
	// Capabilities are runtime evidence, outside the saved file. Revalidate
	// them after backup as well as the file, before entering programming mode.
	var freshComparison config.Comparison
	if heating != nil {
		freshComparison, e = config.CompareHeatingConfigurations(fresh.Data, target, fresh.Reads, *heating)
	} else if strategy != nil {
		freshComparison, e = config.CompareStrategyConfigurations(fresh.Data, target, fresh.Reads, *strategy)
	} else {
		freshComparison, e = config.CompareRestoreConfigurations(fresh.Data, target, fresh.Reads)
	}
	if e != nil {
		return result, e
	}
	if freshComparison.Blocked > 0 {
		return result, fmt.Errorf("ECU capabilities changed during backup; compare again")
	}
	freshReads := map[config.Query]config.ReadResult{}
	for _, read := range fresh.Reads {
		freshReads[read.Query] = read
	}
	for _, w := range plan.Writes {
		if w.Record == 30 {
			continue
		} // Separate native programming-date read.
		read := freshReads[w.Query]
		value, e := w.ReadValue(read.Data)
		if !read.Available || e != nil || !bytes.Equal(value, w.Before) {
			return result, fmt.Errorf("configuration record %d changed or became unavailable during backup", w.Record)
		}
	}
	if levelRange != nil {
		if err = s.checkLevelRange(fresh, *levelRange); err != nil {
			return
		}
	}
	if err = s.configurationPreflight(ctx, &event, true); err != nil {
		return
	}
	config.ReportProgress(ctx, config.Progress{Stage: "Loading configuration", Total: len(plan.Writes)})
	if err = ctx.Err(); err != nil {
		return
	}
	event.Result = "unverified"
	event.WriteAttempted = true
	event.Time = s.clock()
	if err = s.client.BeginConfiguration(); err != nil {
		return
	}
	event.Started = true
	for i, w := range plan.Writes {
		if i == 0 && levelRange != nil {
			reference, e := s.ReadLevelReferences(ctx)
			if e != nil {
				return result, e
			}
			if !bytes.Equal(reference.Data, mustLevelBytes(*levelRange)) {
				return result, fmt.Errorf("level references changed before loading")
			}
		}
		if err = ctx.Err(); err != nil {
			return
		}
		back, e := s.client.ReadParameter(w.Query.Record, w.Query.Row, w.Query.Column, w.Query.Vector)
		if e != nil {
			return result, s.failControl(e)
		}
		value, e := w.ReadValue(back)
		if e != nil {
			return result, e
		}
		if !bytes.Equal(value, w.Before) {
			return result, fmt.Errorf("ECU setting changed during load at record %d", w.Record)
		}
		event.Writes = append(event.Writes, restoreWriteEvent(w, s.clock()))
		if err = s.client.WriteConfiguration(w.ConfigurationWrite); err != nil {
			return
		}
		event.Writes[len(event.Writes)-1].Acknowledged = true
		back, e = s.client.ReadParameter(w.Query.Record, w.Query.Row, w.Query.Column, w.Query.Vector)
		if e != nil {
			return result, s.failControl(e)
		}
		event.Parameters = append(event.Parameters, restoreParameter(w, back, s.clock()))
		value, e = w.ReadValue(back)
		if e != nil {
			return result, e
		}
		if !bytes.Equal(value, w.Data) {
			return result, fmt.Errorf("configuration record %d did not match readback", w.Record)
		}
		config.ReportProgress(ctx, config.Progress{Stage: "Loading configuration", Completed: i + 1, Total: len(plan.Writes)})
	}
	event.Acknowledged = true
	// Once all writes are acknowledged, finish finalisation/reconnect/readback
	// even if the browser disconnects. Each transport transaction remains bounded.
	verify := context.WithoutCancel(ctx)
	config.ReportProgress(verify, config.Progress{Stage: "Reconnecting to ECU", Total: 1})
	if err = s.client.FinalizeConfiguration(); err != nil {
		return
	}
	event.Finalized = true
	// The capture's reconnect follows disconnect by 2.38 seconds.
	s.fuelPause(2500 * time.Millisecond)
	if err = s.client.ReconnectConfiguration(); err != nil {
		return
	}
	id, e := s.client.Identify()
	if e != nil {
		return result, e
	}
	if hex.EncodeToString(id) != s.identification {
		return result, fmt.Errorf("ECU identification changed during restore")
	}
	afterSerial, e := s.client.ReadParameter(0, -1, -1, true)
	if e != nil {
		return result, e
	}
	if !bytes.Equal(serial, afterSerial) {
		return result, fmt.Errorf("ECU serial number changed during restore")
	}
	event.Reconnected = true
	result, err = s.InspectConfiguration(config.WithProgressStage(verify, "Verifying configuration"), "GasScope-configuration.ml8")
	if err != nil {
		return
	}
	verifiedReads := map[config.Query]config.ReadResult{}
	for _, r := range result.Reads {
		verifiedReads[r.Query] = r
	}
	// A query disappearing after restart is a failed verification, not a newly
	// inapplicable field that can be filtered out of the target comparison.
	for _, r := range before.Reads {
		if r.Available && !verifiedReads[r.Query].Available {
			return result, fmt.Errorf("configuration record %d became unavailable after restore", r.Record)
		}
	}
	cmp, e := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
	if e != nil {
		return result, e
	}
	for _, d := range cmp.Differences {
		if !d.Unavailable {
			return result, fmt.Errorf("loaded configuration did not match readback at %s.%s", d.Section, d.Key)
		}
	}
	for _, w := range plan.Writes {
		r := verifiedReads[w.Query]
		if w.Record == 30 {
			data, e := s.client.ReadParameter(30, -1, -1, false)
			if e != nil {
				return result, e
			}
			r = config.ReadResult{Query: w.Query, Available: true, Data: data}
		}
		value, e := w.ReadValue(r.Data)
		if e != nil {
			return result, e
		}
		if !r.Available || !bytes.Equal(value, w.Data) {
			return result, fmt.Errorf("configuration record %d did not retain its value after restart", w.Record)
		}
		event.Parameters = append(event.Parameters, restoreParameter(w, r.Data, s.clock()))
	}
	if levelRange != nil {
		if err = s.checkLevelRange(result, *levelRange); err != nil {
			return
		}
		event.Writes = append(event.Writes, telemetry.ActionWrite{Record: 18, Hex: "0000", Time: s.clock()})
		if err = s.client.WriteConfiguration(protocol.ConfigurationWrite{Record: 18, Row: -1, Column: -1, Data: []byte{0, 0}}); err != nil {
			return
		}
		event.Writes[len(event.Writes)-1].Acknowledged = true
		reference, e := s.ReadLevelReferences(verify)
		if e != nil {
			return result, e
		}
		if !bytes.Equal(reference.Data, []byte{0, 0}) {
			return result, fmt.Errorf("level references did not clear")
		}
		event.Parameters = append(event.Parameters, telemetry.Parameter{Record: 18, Time: reference.Time, Hex: "0000"})
		result, err = s.InspectConfiguration(config.WithProgressStage(verify, "Verifying level calibration"), "GasScope-configuration.ml8")
		if err != nil {
			return
		}
		if err = unchangedConfiguration(target, result.Data); err != nil {
			return
		}
		if err = s.checkLevelRange(result, config.LevelRange{}); err != nil {
			return
		}
	}

	if s.calibration != nil {
		for i, p := range s.calibration.Parameters {
			data, e := s.client.ReadParameter(p.Record, -1, -1, p.Vector)
			if e != nil {
				return result, e
			}
			s.calibration.Parameters[i].Hex = hex.EncodeToString(data)
			s.calibration.Parameters[i].Time = s.clock()
		}
	}
	s.diagnosisAt = time.Time{}
	event.Result = "verified"
	return
}
func unchangedConfiguration(expected, current []byte) error {
	cmp, e := config.CompareConfigurations(expected, current)
	if e != nil {
		return e
	}
	if len(cmp.Differences) > 0 {
		return fmt.Errorf("ECU configuration changed; compare the file again before loading")
	}
	return nil
}
func restoreWriteEvent(w config.RestoreWrite, at time.Time) telemetry.ActionWrite {
	result := telemetry.ActionWrite{Record: w.Record, Vector: w.Vector, Hex: hex.EncodeToString(w.Data), Time: at}
	if w.Row >= 0 {
		row := uint16(w.Row)
		result.Index = &row
	}
	if w.Column >= 0 {
		column := uint16(w.Column)
		result.Column = &column
	}
	return result
}
func restoreParameter(w config.RestoreWrite, data []byte, at time.Time) telemetry.Parameter {
	result := telemetry.Parameter{Record: w.Query.Record, Vector: w.Query.Vector, Hex: hex.EncodeToString(data), Time: at}
	if w.Query.Row >= 0 {
		row := uint16(w.Query.Row)
		result.Index = &row
	}
	if w.Query.Column >= 0 {
		column := uint16(w.Query.Column)
		result.Column = &column
	}
	return result
}
