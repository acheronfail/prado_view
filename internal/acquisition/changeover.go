package acquisition

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"fmt"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

// ApplyChangeover runs on the acquisition owner. The callback must durably save
// the complete fresh backup and prepared action before allowing any write.
func (s *Session) ApplyChangeover(ctx context.Context, expected, desired config.Changeover, preserve func(config.Readback, telemetry.ECUAction) (string, error)) (result config.Readback, err error) {
	return s.applyChangeover(ctx, expected, desired, preserve, "changeover", nil, nil)
}
func (s *Session) applyChangeover(ctx context.Context, expected, desired config.Changeover, preserve func(config.Readback, telemetry.ECUAction) (string, error), operation string, beforeCheck, afterCheck func(config.Readback) error) (result config.Readback, err error) {
	event := telemetry.ECUAction{Kind: "configuration_action", Operation: operation, Time: s.clock(), Result: "rejected"}
	defer func() {
		if err != nil {
			event.Error = err.Error()
		}
		s.actions = append(s.actions, event)
	}()
	if err = desired.Validate(); err != nil {
		return
	}
	if desired.Temperature != nil && expected.Temperature == nil {
		err = fmt.Errorf("read the reducer temperature from the ECU before editing it")
		return
	}
	if !s.CanSaveConfiguration() {
		err = fmt.Errorf("finish any fuel or injector override before changing configuration")
		return
	}
	if preserve == nil {
		err = fmt.Errorf("configuration changes require a saved backup")
		return
	}
	// Read all settings afresh, both for the backup and to reject stale edits.
	before, e := s.InspectConfiguration(config.WithProgressStage(ctx, "Backing up configuration"), "PradoView-before-changeover.ml8")
	if e != nil {
		err = e
		return
	}
	doc, e := config.OpenDocument(before.Data)
	if e != nil {
		return result, e
	}
	if e = config.CheckConfigurationEditing(doc); e != nil {
		return result, e
	}
	if beforeCheck != nil {
		if err = beforeCheck(before); err != nil {
			return
		}
	}
	baseline, e := config.ReadChangeover(before.Reads)
	if e != nil {
		err = e
		return
	}
	if !expected.Matches(*baseline) {
		err = fmt.Errorf("ECU settings changed; read the ECU again before applying")
		return
	}
	if desired.Matches(*baseline) {
		result = before
		event.Result = "unchanged"
		return
	}
	if err = s.changeoverPreflight(ctx, &event); err != nil {
		return
	}
	prepared := event
	prepared.Result = "prepared"
	for _, item := range desired.ChangesFrom(expected) {
		data := []byte{byte(item.Value)}
		if item.Record == 16 {
			data = append(data, byte(item.Value>>8))
		}
		prepared.Writes = append(prepared.Writes, telemetry.ActionWrite{Record: item.Record, Hex: hex.EncodeToString(data), Time: s.clock()})
	}
	event.Backup, err = preserve(before, prepared)
	if err != nil {
		err = fmt.Errorf("save configuration backup: %w", err)
		return
	}
	// Repeat guards after the potentially slow backup and sync operations.
	if err = s.changeoverPreflight(ctx, &event); err != nil {
		return
	}
	freshSpeed, e := s.controlRead(ctx, 16, false, 2, &event)
	if e != nil {
		err = e
		return
	}
	freshDelay, e := s.controlRead(ctx, 17, false, 1, &event)
	if e != nil {
		err = e
		return
	}
	if binary.LittleEndian.Uint16(freshSpeed) != expected.Speed || uint16(freshDelay[0]) != expected.Delay {
		err = fmt.Errorf("ECU settings changed during backup; read the ECU again")
		return
	}
	if desired.Temperature != nil {
		flags, e := s.controlRead(ctx, 3, true, 4, &event)
		if e != nil {
			err = e
			return
		}
		if e = ctx.Err(); e != nil {
			err = e
			return
		}
		sensor, e := s.client.ReadParameter(134, -1, -1, false)
		if e != nil {
			err = s.failControl(e)
			return
		}
		event.Parameters = append(event.Parameters, telemetry.Parameter{Record: 134, Time: s.clock(), Hex: hex.EncodeToString(sensor)})
		if !config.DefaultTemperatureProfile(flags, sensor) {
			err = fmt.Errorf("temperature sensor profile changed; read the ECU again")
			return
		}
		threshold, e := s.controlRead(ctx, 15, false, 1, &event)
		if e != nil {
			err = e
			return
		}
		if uint16(threshold[0]) != *expected.Temperature {
			err = fmt.Errorf("reducer threshold changed during backup; read the ECU again")
			return
		}
	}
	for _, item := range desired.ChangesFrom(expected) {
		if err = ctx.Err(); err != nil {
			return
		}
		data := []byte{byte(item.Value)}
		if item.Record == 16 {
			data = append(data, byte(item.Value>>8))
		}
		event.Result = "unverified"
		if !event.WriteAttempted {
			event.Time = s.clock()
		}
		event.WriteAttempted = true
		event.Writes = append(event.Writes, telemetry.ActionWrite{Record: item.Record, Hex: hex.EncodeToString(data), Time: s.clock()})
		if e = s.client.WriteChangeover(item.Record, item.Value); e != nil {
			err = s.failControl(e)
			return
		}
		event.Writes[len(event.Writes)-1].Acknowledged = true
		// Always finish readback once a write is sent, even if the HTTP client left.
		back, e := s.controlRead(context.Background(), item.Record, false, len(data), &event)
		if e != nil {
			err = e
			return
		}
		value := uint16(back[0])
		if len(back) == 2 {
			value = binary.LittleEndian.Uint16(back)
		}
		if value != item.Value {
			err = s.failControl(fmt.Errorf("record %d did not match readback; reload the ECU configuration before further changes", item.Record))
			return
		}
	}
	event.Acknowledged = true
	result, err = s.InspectConfiguration(config.WithProgressStage(context.WithoutCancel(ctx), "Verifying changes"), "PradoView-configuration.ml8")
	if err != nil {
		return
	}
	after, e := config.ReadChangeover(result.Reads)
	if e != nil || !desired.Matches(*after) {
		err = s.failControl(fmt.Errorf("final configuration verification failed; reload the ECU configuration"))
		return
	}
	if afterCheck != nil {
		if e = afterCheck(result); e != nil {
			err = s.failControl(e)
			return
		}
	}
	event.Result = "verified"
	return
}

func (s *Session) changeoverPreflight(ctx context.Context, event *telemetry.ECUAction) error {
	return s.configurationPreflight(ctx, event, false)
}
func (s *Session) configurationPreflight(ctx context.Context, event *telemetry.ECUAction, loading bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	level, err := s.controlRead(ctx, 21, false, 1, event)
	if err != nil {
		return err
	}
	if level[0] != 2 {
		return fmt.Errorf("configuration changes are unavailable at this ECU access level")
	}
	mask, err := s.controlRead(ctx, 172, false, 2, event)
	if err != nil {
		return err
	}
	if binary.LittleEndian.Uint16(mask) != 0 {
		return fmt.Errorf("restore injector overrides before applying")
	}
	// The native setters clear vector53[0] bit7 as a dependent operation. Refuse
	// that mode here rather than silently changing a setting outside this editor.
	flags, err := s.controlRead(ctx, 53, true, 30, event)
	if err != nil {
		return err
	}
	if !loading && flags[0]&0x80 != 0 {
		return fmt.Errorf("use AEB for this configuration; its dependent setting update is not yet supported")
	}
	b, err := s.client.ReadPacket(1)
	if err != nil {
		return s.failControl(err)
	}
	event.Packets = append(event.Packets, telemetry.Packet{Record: 1, Time: s.clock(), Hex: hex.EncodeToString(b)})
	if _, err := telemetry.DecodeMain(b, s.timebase); err != nil {
		return s.failControl(err)
	}
	return nil
}
