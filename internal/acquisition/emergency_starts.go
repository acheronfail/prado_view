package acquisition

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/acheronfail/prado_view/internal/telemetry"
)

func (s *Session) CanResetEmergencyStarts() bool {
	return !s.closed && s.streamUsable && s.identification == "0038340b" && s.client.Version == 0
}

// ResetEmergencyStarts resets only the used counter78, never the allowance213,
// fault memory or operating hours. It must run on the serial acquisition owner.
func (s *Session) ResetEmergencyStarts(ctx context.Context, expected byte, preserve func(telemetry.ECUAction) error) (err error) {
	event := telemetry.ECUAction{Kind: "diagnosis_action", Time: s.clock(), Operation: "reset_emergency_starts", Result: "rejected"}
	defer func() {
		if err != nil {
			event.Error = err.Error()
		}
		s.actions = append(s.actions, event)
	}()
	if !s.CanResetEmergencyStarts() {
		return fmt.Errorf("used-start reset is unavailable for this ECU")
	}
	if s.injectorDirty {
		return fmt.Errorf("restore injector overrides before resetting used starts")
	}
	if preserve == nil {
		return fmt.Errorf("used-start reset requires saved evidence")
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	before, e := s.readDiagnosis(ctx)
	if e != nil {
		return s.failControl(e)
	}
	if before.EmergencyStartsUsed == nil || *before.EmergencyStartsUsed != expected {
		return fmt.Errorf("used-start count changed; refresh before resetting")
	}
	if expected == 0 {
		return fmt.Errorf("no used emergency starts to reset")
	}
	if before.GasOverrideMask == nil || *before.GasOverrideMask != 0 {
		return fmt.Errorf("restore injector overrides before resetting used starts")
	}
	event.Before = before
	metadata, e := s.controlRead(ctx, 53, true, 30, &event)
	if e != nil {
		return e
	}
	prepared := event
	prepared.Result = "prepared"
	if e = preserve(prepared); e != nil {
		return fmt.Errorf("save used-start evidence: %w", e)
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	// Repeat the count/override checks after durable storage, before mutation.
	fresh, e := s.readDiagnosis(ctx)
	if e != nil {
		return s.failControl(e)
	}
	if fresh.EmergencyStartsUsed == nil || *fresh.EmergencyStartsUsed != expected || fresh.GasOverrideMask == nil || *fresh.GasOverrideMask != 0 {
		return fmt.Errorf("used-start evidence changed before reset")
	}
	freshMetadata, e := s.controlRead(ctx, 53, true, 30, &event)
	if e != nil {
		return e
	}
	if !bytes.Equal(metadata, freshMetadata) {
		return fmt.Errorf("configuration metadata changed before reset")
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	event.Result = "unverified"
	event.WriteAttempted = true
	event.Writes = []telemetry.ActionWrite{{Record: 78, Hex: "00", Time: s.clock()}}
	s.diagnosisAt = time.Time{}
	if e = s.client.ResetEmergencyStarts(); e != nil {
		return s.failControl(e)
	}
	event.Writes[0].Acknowledged = true
	if metadata[0]&0x80 != 0 {
		index := uint16(0)
		event.Writes = append(event.Writes, telemetry.ActionWrite{Record: 53, Index: &index, Hex: fmt.Sprintf("%02x", metadata[0]&^0x80), Time: s.clock()})
		if e = s.client.MarkUserConfiguration(metadata[0]); e != nil {
			return s.failControl(e)
		}
		event.Writes[1].Acknowledged = true
	}
	event.Acknowledged = true
	// Once sent, cancellation cannot skip verification of the sent operation.
	after, e := s.readDiagnosis(context.Background())
	if e != nil {
		return s.failControl(e)
	}
	event.After = after
	actualMetadata, e := s.controlRead(context.Background(), 53, true, 30, &event)
	if e != nil {
		return e
	}
	wantMetadata := bytes.Clone(metadata)
	wantMetadata[0] &^= 0x80
	if !bytes.Equal(actualMetadata, wantMetadata) {
		return s.failControl(fmt.Errorf("used-start reset metadata readback differs"))
	}
	if after.EmergencyStartsUsed == nil || *after.EmergencyStartsUsed != 0 {
		return s.failControl(fmt.Errorf("used-start reset readback did not return zero"))
	}
	s.diagnosis = after
	s.diagnosisAt = time.Now()
	completed := s.clock()
	event.CompletedAt = &completed
	event.Result = "verified"
	return nil
}
