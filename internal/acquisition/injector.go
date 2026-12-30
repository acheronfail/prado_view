package acquisition

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/acheronfail/prado_view/internal/telemetry"
)

const InjectorCheckDuration = 20 * time.Second

var ErrRestorationUnverified = errors.New("injector restoration could not be verified")

// FatalError means the acquisition owner must stop and close this session.
type FatalError struct{ Err error }

func (e *FatalError) Error() string            { return e.Err.Error() }
func (e *FatalError) Unwrap() error            { return e.Err }
func (s *Session) failControl(err error) error { s.streamUsable = false; return &FatalError{err} }
func (s *Session) clock() time.Time {
	if s.now != nil {
		return s.now().UTC()
	}
	return time.Now().UTC()
}

// InjectorStatus and DrainInjectorActions must run on the acquisition owner,
// just like Next/Start/Restore/Close. They do not perform I/O.
func (s *Session) InjectorStatus() telemetry.InjectorStatus {
	state := s.injectorState
	if !s.controlSupported {
		state = "unsupported"
	} else if state == "" {
		state = "ready"
	}
	if s.injectorDirty && !s.streamUsable {
		state = "unverified"
	}
	return telemetry.InjectorStatus{Kind: s.injectorKind, Mask: s.injectorMask, Supported: s.controlSupported, State: state, Channel: s.injectorChannel, Expires: s.injectorExpires}
}
func (s *Session) DrainInjectorActions() []telemetry.InjectorAction {
	events := s.actions
	s.actions = nil
	return events
}

func (s *Session) controlRead(ctx context.Context, record uint16, vector bool, size int, event *telemetry.InjectorAction) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b, err := s.client.ReadParameter(record, -1, -1, vector)
	if err != nil {
		return nil, s.failControl(fmt.Errorf("read injector-check parameter %d: %w", record, err))
	}
	event.Parameters = append(event.Parameters, telemetry.Parameter{Record: record, Vector: vector, Time: s.clock(), Hex: hex.EncodeToString(b)})
	if len(b) != size {
		return nil, s.failControl(fmt.Errorf("injector-check parameter %d has length %d, expected %d", record, len(b), size))
	}
	return b, nil
}

// StartInjectorCheck selects one available wire channel for petrol substitution.
// It requires a normal zero baseline and fresh engine/channel/capability reads.
// No other operation may access the transport concurrently.
func (s *Session) StartInjectorCheck(ctx context.Context, channel string) (err error) {
	event := telemetry.InjectorAction{Kind: "injector_action", Time: s.clock(), Operation: "start", Channel: channel, Result: "rejected"}
	defer func() {
		if event.Kind == "" {
			return
		}
		if err != nil {
			event.Error = err.Error()
		}
		s.actions = append(s.actions, event)
	}()
	if s.closed || !s.streamUsable {
		return fmt.Errorf("ECU session is unavailable")
	}
	if !s.controlSupported {
		return fmt.Errorf("injector checks are unavailable for this ECU")
	}
	if s.injectorDirty {
		return fmt.Errorf("restore the current injector check first")
	}
	slot := -1
	for i, id := range telemetry.Channels {
		if id == channel {
			slot = i
			break
		}
	}
	if slot < 0 {
		return fmt.Errorf("unknown ECU channel")
	}
	event.Mask = 1 << uint(slot)
	level, err := s.controlRead(ctx, 21, false, 1, &event)
	if err != nil {
		return err
	}
	flags, err := s.controlRead(ctx, 3, true, 4, &event)
	if err != nil {
		return err
	}
	if !telemetry.SupportsInjectorSubstitution(s.identification, level[0], flags) {
		s.controlSupported = false
		return fmt.Errorf("ECU capabilities do not permit injector substitution")
	}
	var sample telemetry.Snapshot
	for _, id := range []byte{1, 4, 5} {
		if err = ctx.Err(); err != nil {
			return err
		}
		b, e := s.client.ReadPacket(id)
		if e != nil {
			return s.failControl(e)
		}
		event.Packets = append(event.Packets, telemetry.Packet{Record: id, Time: s.clock(), Hex: hex.EncodeToString(b)})
	}
	sample, err = telemetry.DecodePackets(event.Packets, s.timebase, "ECU scalar record 121")
	if err != nil {
		return s.failControl(err)
	}
	if sample.Main.FuelMode != "gas" || sample.Main.RPM == 0 {
		return fmt.Errorf("the engine must be running on gas")
	}
	if sample.Petrol[slot].Milliseconds == nil || *sample.Petrol[slot].Milliseconds <= 0 || sample.Gas[slot].Milliseconds == nil || *sample.Gas[slot].Milliseconds <= 0 {
		return fmt.Errorf("no active timing signal for this ECU channel")
	}
	baseline, err := s.controlRead(ctx, 172, false, 2, &event)
	if err != nil {
		return err
	}
	value := binary.LittleEndian.Uint16(baseline)
	event.Baseline = &value
	if value != 0 {
		return fmt.Errorf("an injector override is already selected")
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	// Mark dirty BEFORE transmission: the ECU may apply a write even when its
	// acknowledgement is lost. Never infer restoration from a failed transaction.
	s.injectorDirty = true
	s.injectorKind = "channel"
	s.injectorMask = event.Mask
	s.injectorChannel = channel
	s.injectorExpires = s.clock().Add(InjectorCheckDuration)
	s.injectorState = "active"
	event.Expires = s.injectorExpires
	event.WriteAttempted = true
	event.Result = "unverified"
	if err = s.client.WriteInjectorOverrideMask(event.Mask); err != nil {
		return s.failControl(err)
	}
	event.Acknowledged = true
	back, err := s.controlRead(context.Background(), 172, false, 2, &event)
	if err != nil {
		return err
	}
	readback := binary.LittleEndian.Uint16(back)
	event.Readback = &readback
	if readback != event.Mask {
		err = fmt.Errorf("injector selection did not match ECU readback")
		// Append selection evidence before the rollback event, preserving order.
		event.Error = err.Error()
		s.actions = append(s.actions, event)
		event = telemetry.InjectorAction{} // deferred append below is suppressed
		restoreErr := s.restoreInjector("rollback")
		return errors.Join(err, restoreErr)
	}
	event.Result = "verified"
	s.diagnosisAt = time.Time{}
	if ctx.Err() != nil {
		s.actions = append(s.actions, event)
		event = telemetry.InjectorAction{}
		return errors.Join(ctx.Err(), s.restoreInjector("cancelled"))
	}
	return nil
}

// RestoreInjectorCheck clears only an override owned by this check. Existing
// nonzero overrides are refused at start, so its baseline is always zero.
func (s *Session) RestoreInjectorCheck() error { return s.restoreInjector("restore") }
func (s *Session) restoreInjector(operation string) (err error) {
	if !s.injectorDirty {
		return nil
	}
	event := telemetry.InjectorAction{Kind: "injector_action", Time: s.clock(), Operation: operation, Channel: s.injectorChannel, Result: "unverified"}
	if s.injectorKind == "bank" {
		event.Kind = "bank_action"
	}
	defer func() {
		if err != nil {
			event.Error = err.Error()
			s.injectorState = "unverified"
		}
		s.actions = append(s.actions, event)
	}()
	if !s.streamUsable {
		return ErrRestorationUnverified
	}
	if s.injectorKind == "bank" {
		b, e := s.controlRead(context.Background(), 172, false, 2, &event)
		if e != nil {
			return errors.Join(ErrRestorationUnverified, e)
		}
		current := binary.LittleEndian.Uint16(b)
		if current & ^s.injectorMask != 0 {
			return errors.Join(ErrRestorationUnverified, fmt.Errorf("injector mask changed outside this session; refusing to overwrite it"))
		}
	}
	event.WriteAttempted = true
	if e := s.client.WriteInjectorOverrideMask(0); e != nil {
		return errors.Join(ErrRestorationUnverified, s.failControl(e))
	}
	event.Acknowledged = true
	b, e := s.controlRead(context.Background(), 172, false, 2, &event)
	if e != nil {
		return errors.Join(ErrRestorationUnverified, e)
	}
	mask := binary.LittleEndian.Uint16(b)
	event.Readback = &mask
	if mask != 0 {
		return errors.Join(ErrRestorationUnverified, s.failControl(fmt.Errorf("restore readback remained %04x", mask)))
	}
	s.injectorDirty = false
	s.injectorMask = 0
	s.injectorState = "restored"
	s.injectorExpires = time.Time{}
	s.diagnosisAt = time.Time{}
	event.Result = "verified"
	return nil
}
