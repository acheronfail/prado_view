package acquisition

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"fmt"

	"aeb.local/client/internal/config"
	"aeb.local/client/internal/telemetry"
)

// ApplyChangeover runs on the acquisition owner. The callback must durably save
// the complete fresh backup and prepared action before allowing any write.
func (s *Session) ApplyChangeover(ctx context.Context, expected, desired config.Changeover, preserve func(config.Readback, telemetry.ECUAction) (string, error)) (result config.Readback, err error) {
	event := telemetry.ECUAction{Kind: "configuration_action", Operation: "changeover", Time: s.clock(), Result: "rejected"}
	defer func() {
		if err != nil {
			event.Error = err.Error()
		}
		s.actions = append(s.actions, event)
	}()
	if err = desired.Validate(); err != nil {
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
	before, e := s.InspectConfiguration(config.WithProgressStage(ctx, "Backing up configuration"), "GasScope-before-changeover.ml8")
	if e != nil {
		err = e
		return
	}
	baseline, e := config.ReadChangeover(before.Reads)
	if e != nil {
		err = e
		return
	}
	if *baseline != expected {
		err = fmt.Errorf("ECU settings changed; read the ECU again before applying")
		return
	}
	if expected == desired {
		result = before
		event.Result = "unchanged"
		return
	}
	if err = s.changeoverPreflight(ctx, &event); err != nil {
		return
	}
	prepared := event
	prepared.Result = "prepared"
	for _, item := range []struct{ record, value, old uint16 }{{16, desired.Speed, expected.Speed}, {17, desired.Delay, expected.Delay}} {
		if item.value == item.old {
			continue
		}
		data := []byte{byte(item.value)}
		if item.record == 16 {
			data = append(data, byte(item.value>>8))
		}
		prepared.Writes = append(prepared.Writes, telemetry.ActionWrite{Record: item.record, Hex: hex.EncodeToString(data), Time: s.clock()})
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
	for _, item := range []struct{ record, value, old uint16 }{{16, desired.Speed, expected.Speed}, {17, desired.Delay, expected.Delay}} {
		if item.value == item.old {
			continue
		}
		if err = ctx.Err(); err != nil {
			return
		}
		data := []byte{byte(item.value)}
		if item.record == 16 {
			data = append(data, byte(item.value>>8))
		}
		event.Result = "unverified"
		if !event.WriteAttempted {
			event.Time = s.clock()
		}
		event.WriteAttempted = true
		event.Writes = append(event.Writes, telemetry.ActionWrite{Record: item.record, Hex: hex.EncodeToString(data), Time: s.clock()})
		if e = s.client.WriteChangeover(item.record, item.value); e != nil {
			err = s.failControl(e)
			return
		}
		event.Writes[len(event.Writes)-1].Acknowledged = true
		// Always finish readback once a write is sent, even if the HTTP client left.
		back, e := s.controlRead(context.Background(), item.record, false, len(data), &event)
		if e != nil {
			err = e
			return
		}
		value := uint16(back[0])
		if len(back) == 2 {
			value = binary.LittleEndian.Uint16(back)
		}
		if value != item.value {
			err = s.failControl(fmt.Errorf("record %d did not match readback; reload the ECU configuration before further changes", item.record))
			return
		}
	}
	event.Acknowledged = true
	result, err = s.InspectConfiguration(config.WithProgressStage(context.WithoutCancel(ctx), "Verifying changes"), "GasScope-configuration.ml8")
	if err != nil {
		return
	}
	after, e := config.ReadChangeover(result.Reads)
	if e != nil || *after != desired {
		err = s.failControl(fmt.Errorf("final configuration verification failed; reload the ECU configuration"))
		return
	}
	event.Result = "verified"
	return
}

func (s *Session) changeoverPreflight(ctx context.Context, event *telemetry.ECUAction) error {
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
	if flags[0]&0x80 != 0 {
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
