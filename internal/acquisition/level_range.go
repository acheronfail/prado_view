package acquisition

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

type LevelRangeCapture struct {
	Configuration config.Readback
	References    config.LevelRange
	Reading       byte
	Backup        string
}

// ReadLevelReferences runs on the acquisition owner. Unsupported18 is an aligned
// rejection, not a fabricated zero or a reason to desynchronise the stream.
func (s *Session) ReadLevelReferences(ctx context.Context) (config.ReadResult, error) {
	if !s.CanSaveConfiguration() {
		return config.ReadResult{}, fmt.Errorf("level reference reads are unavailable")
	}
	r := config.NewReader(s.client, s.client.Version)
	result, e := r.Read(ctx, config.Query{Record: 18, Row: -1, Column: -1})
	if e != nil {
		if r.Err() != nil {
			return result, s.failControl(e)
		}
		return result, e
	}
	if !result.Available {
		return result, fmt.Errorf("ECU level reference register is unavailable")
	}
	if _, e = config.DecodeLevelRange(result.Data); e != nil {
		return result, s.failControl(e)
	}
	return result, nil
}
func (s *Session) levelCaptureMain(ctx context.Context, event *telemetry.ECUAction) (telemetry.Main, error) {
	if e := ctx.Err(); e != nil {
		return telemetry.Main{}, e
	}
	access, e := s.controlRead(ctx, 21, false, 1, event)
	if e != nil {
		return telemetry.Main{}, e
	}
	if access[0] != 2 {
		return telemetry.Main{}, fmt.Errorf("level capture is unavailable at this ECU access level")
	}
	mask, e := s.controlRead(ctx, 172, false, 2, event)
	if e != nil {
		return telemetry.Main{}, e
	}
	if mask[0] != 0 || mask[1] != 0 {
		return telemetry.Main{}, fmt.Errorf("restore injector overrides before capturing a level")
	}
	main, e := s.fuelMain(event)
	if e != nil {
		return main, e
	}
	if main.RPM == 0 || main.StatusRaw&16 != 0 {
		return main, fmt.Errorf("level capture requires the engine running with gas off")
	}
	return main, nil
}

// CaptureLevelRange implements native MIN/MAX on the sole acquisition owner.
// preserve MUST durably retain both the complete .ml8 and prepared action/read
// evidence, including native18 in before.Reads: .ml8 alone omits these endpoints.
// Neither thresholds nor manufacturer flags are changed. There is no native
// preamble/finalisation for these capture buttons. GUI/CLI dispatch is separate.
func (s *Session) CaptureLevelRange(ctx context.Context, expectedData []byte, expectedRefs config.LevelRange, operation string, preserve func(config.Readback, telemetry.ECUAction) (string, error)) (result LevelRangeCapture, err error) {
	event := telemetry.ECUAction{Kind: "configuration_action", Operation: "capture_level_" + operation, Time: s.clock(), Result: "rejected"}
	defer func() {
		if err != nil {
			event.Error = err.Error()
			if event.WriteAttempted {
				event.Result = "unverified"
				err = s.failControl(err)
			}
		}
		s.actions = append(s.actions, event)
	}()
	if operation != "empty" && operation != "full" {
		return result, fmt.Errorf("choose empty or full capture")
	}
	expectedRaw, e := expectedRefs.Bytes()
	if e != nil {
		return result, e
	}
	if !s.CanSaveConfiguration() {
		return result, fmt.Errorf("finish fuel or injector overrides before capturing a level")
	}
	if preserve == nil {
		return result, fmt.Errorf("level capture requires a saved configuration and reference backup")
	}
	if _, e = config.OpenDocument(expectedData); e != nil {
		return result, e
	}
	before, e := s.InspectConfiguration(config.WithProgressStage(ctx, "Backing up level calibration"), "PradoView-before-level-capture.ml8")
	if e != nil {
		return result, e
	}
	if e = unchangedConfiguration(expectedData, before.Data); e != nil {
		return result, e
	}
	refs, e := s.ReadLevelReferences(ctx)
	if e != nil {
		return result, e
	}
	if !bytes.Equal(refs.Data, expectedRaw) {
		return result, fmt.Errorf("level references changed; read the ECU again")
	}
	before.Reads = append(before.Reads, refs)
	event.Parameters = append(event.Parameters, telemetry.Parameter{Record: 18, Time: refs.Time, Hex: hex.EncodeToString(refs.Data)})
	doc, e := config.OpenDocument(before.Data)
	if e != nil {
		return result, e
	}
	settings, e := config.ReadLevelSensor(doc, before.Reads)
	if e != nil {
		return result, e
	}
	if !settings.CanEdit || !settings.Custom {
		return result, fmt.Errorf("this level sensor uses preset thresholds")
	}
	main, e := s.levelCaptureMain(ctx, &event)
	if e != nil {
		return result, e
	}
	target, e := expectedRefs.Capture(operation, int(main.LevelRaw))
	if e != nil {
		return result, e
	}
	wanted, _ := target.Bytes()
	result = LevelRangeCapture{Configuration: before, References: target, Reading: main.LevelRaw}
	if bytes.Equal(wanted, expectedRaw) {
		event.Result = "unchanged"
		return result, nil
	}
	serial, e := s.client.ReadParameter(0, -1, -1, true)
	if e != nil {
		return result, s.failControl(e)
	}
	if len(serial) == 0 {
		return result, fmt.Errorf("cannot verify ECU serial number")
	}
	event.Parameters = append(event.Parameters, telemetry.Parameter{Record: 0, Vector: true, Time: s.clock(), Hex: hex.EncodeToString(serial)})
	prepared := event
	prepared.Result = "prepared"
	prepared.Writes = []telemetry.ActionWrite{{Record: 18, Hex: hex.EncodeToString(wanted), Time: s.clock()}}
	result.Backup, err = preserve(before, prepared)
	event.Backup = result.Backup
	if err != nil {
		return result, fmt.Errorf("save level calibration backup: %w", err)
	}
	fresh, e := s.InspectConfiguration(config.WithProgressStage(ctx, "Checking level calibration"), "PradoView-current.ml8")
	if e != nil {
		return result, e
	}
	if e = unchangedConfiguration(before.Data, fresh.Data); e != nil {
		return result, e
	}
	current, e := s.ReadLevelReferences(ctx)
	if e != nil {
		return result, e
	}
	if !bytes.Equal(current.Data, expectedRaw) {
		return result, fmt.Errorf("level references changed during backup")
	}
	fresh.Reads = append(fresh.Reads, current)
	doc, e = config.OpenDocument(fresh.Data)
	if e != nil {
		return result, e
	}
	settings, e = config.ReadLevelSensor(doc, fresh.Reads)
	if e != nil || !settings.CanEdit || !settings.Custom {
		return result, fmt.Errorf("level sensor profile changed during backup")
	}
	checkSerial, e := s.client.ReadParameter(0, -1, -1, true)
	if e != nil {
		return result, s.failControl(e)
	}
	if !bytes.Equal(serial, checkSerial) {
		return result, fmt.Errorf("ECU serial number changed during level capture")
	}
	latest, e := s.levelCaptureMain(ctx, &event)
	if e != nil {
		return result, e
	}
	if latest.LevelRaw != main.LevelRaw {
		return result, fmt.Errorf("level reading changed during backup; capture again when stable")
	}
	if e = ctx.Err(); e != nil {
		return result, e
	}
	event.Time = s.clock()
	event.Result = "unverified"
	event.WriteAttempted = true
	event.Writes = prepared.Writes
	if e = s.client.WriteConfiguration(protocol.ConfigurationWrite{Record: 18, Row: -1, Column: -1, Data: wanted}); e != nil {
		return result, e
	}
	event.Writes[0].Acknowledged = true
	event.Acknowledged = true
	back, e := s.ReadLevelReferences(context.WithoutCancel(ctx))
	if e != nil {
		return result, e
	}
	if !bytes.Equal(back.Data, wanted) {
		return result, fmt.Errorf("captured level references did not match readback")
	}
	event.Parameters = append(event.Parameters, telemetry.Parameter{Record: 18, Time: back.Time, Hex: hex.EncodeToString(back.Data)})
	fresh.Reads[len(fresh.Reads)-1] = back
	result.Configuration = fresh
	event.Result = "verified"
	at := s.clock()
	event.CompletedAt = &at
	return result, nil
}

func mustLevelBytes(refs config.LevelRange) []byte { raw, _ := refs.Bytes(); return raw }
func (s *Session) checkLevelRange(readback config.Readback, expected config.LevelRange) error {
	doc, e := config.OpenDocument(readback.Data)
	if e != nil {
		return e
	}
	settings, e := config.ReadLevelSensor(doc, readback.Reads)
	if e != nil {
		return e
	}
	if !settings.CanEdit || !settings.Custom || settings.References == nil {
		return fmt.Errorf("level reference data is unavailable for this sensor")
	}
	if *settings.References != expected {
		return fmt.Errorf("level references changed; calculate again")
	}
	return nil
}
