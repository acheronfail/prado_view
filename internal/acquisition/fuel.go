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

var ErrFuelPulseUnverified = errors.New("fuel-switch pulse release could not be verified")

func (s *Session) CanChangeFuel() bool {
	return !s.closed && s.streamUsable && s.identification == "0038340b" && s.client.Version <= 1
}
func (s *Session) fuelPause(d time.Duration) {
	if s.pause != nil {
		s.pause(d)
	} else {
		time.Sleep(d)
	}
}
func (s *Session) fuelFlags(event *telemetry.ECUAction) ([]byte, error) {
	return s.controlRead(context.Background(), 3, true, 4, event)
}
func (s *Session) writeFuelBits(set, clear uint16, event *telemetry.ECUAction) error {
	before, err := s.fuelFlags(event)
	if err != nil {
		return err
	}
	after := append([]byte(nil), before...)
	word := (binary.LittleEndian.Uint16(before) | set) &^ clear
	binary.LittleEndian.PutUint16(after, word)
	if word == binary.LittleEndian.Uint16(before) {
		return nil
	}
	if set&0x800 != 0 {
		s.fuelPulseOwned = true
	}
	event.WriteAttempted = true
	event.Writes = append(event.Writes, telemetry.ActionWrite{Record: 3, Time: s.clock(), Hex: hex.EncodeToString(after)})
	if err = s.client.WriteFuelControlFlags(before, after); err != nil {
		return s.failControl(err)
	}
	event.Writes[len(event.Writes)-1].Acknowledged = true
	back, err := s.fuelFlags(event)
	if err != nil {
		return err
	}
	if binary.LittleEndian.Uint16(back)&0x1800 != word&0x1800 {
		return fmt.Errorf("fuel control flags did not match readback")
	}
	return nil
}
func (s *Session) releaseFuelPulse(event *telemetry.ECUAction) error {
	if !s.fuelPulseOwned {
		return nil
	}
	if !s.streamUsable {
		return ErrFuelPulseUnverified
	}
	if err := s.writeFuelBits(0, 0x800, event); err != nil {
		return errors.Join(ErrFuelPulseUnverified, err)
	}
	// Even a no-op above followed a fresh read confirming the pulse is clear.
	s.fuelPulseOwned = false
	return nil
}
func (s *Session) fuelMain(event *telemetry.ECUAction) (telemetry.Main, error) {
	b, err := s.client.ReadPacket(1)
	if err != nil {
		return telemetry.Main{}, s.failControl(err)
	}
	event.Packets = append(event.Packets, telemetry.Packet{Record: 1, Time: s.clock(), Hex: hex.EncodeToString(b)})
	m, err := telemetry.DecodeMain(b, s.timebase)
	if err != nil {
		return m, s.failControl(err)
	}
	return m, nil
}

// SetFuel follows the captured type38 Display handler478498. Its feature4
// pulse (bit0800) surrounds feature5 selection (bit1000), with500ms stages.
// It never bypasses ECU changeover prerequisites or guesses support for another
// model. Actual operation is checked separately from ACK and flag readback.
func (s *Session) SetFuel(ctx context.Context, target string) (err error) {
	event := telemetry.ECUAction{Kind: "fuel_action", Time: s.clock(), Operation: "fuel_select", Fuel: target, Result: "rejected"}
	defer func() {
		if s.fuelPulseOwned {
			if e := s.releaseFuelPulse(&event); e != nil {
				err = errors.Join(err, e)
			}
		}
		if err != nil {
			event.Error = err.Error()
			if event.WriteAttempted {
				event.Result = "unverified"
			}
		}
		s.actions = append(s.actions, event)
	}()
	if target != "gas" && target != "petrol" {
		return fmt.Errorf("choose gas or petrol")
	}
	if !s.CanChangeFuel() {
		return fmt.Errorf("fuel control is unavailable for this ECU session")
	}
	if s.injectorDirty || s.fuelPulseOwned {
		return fmt.Errorf("restore the injector check before changing fuel")
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	override, err := s.controlRead(ctx, 172, false, 2, &event)
	if err != nil {
		return err
	}
	if binary.LittleEndian.Uint16(override) != 0 {
		return fmt.Errorf("restore injector overrides before changing fuel")
	}
	m, err := s.fuelMain(&event)
	if err != nil {
		return err
	}
	event.ObservedMode = m.FuelMode
	if m.RPM == 0 || m.FuelMode == "inactive" {
		return fmt.Errorf("the engine must be running to change fuel")
	}
	if m.FuelMode == target || (target == "gas" && m.FuelMode == "waiting") {
		event.Result = "verified"
		return nil
	}
	flags, err := s.fuelFlags(&event)
	if err != nil {
		return err
	}
	if binary.LittleEndian.Uint16(flags)&0x800 != 0 {
		return fmt.Errorf("another fuel-switch pulse is active")
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	// Align feature5 with the observed initial state, as the native handler does.
	set, clear := uint16(0), uint16(0x1000)
	if m.FuelMode == "gas" || m.FuelMode == "waiting" {
		set, clear = 0x1000, 0
	}
	if err = s.writeFuelBits(set, clear, &event); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = s.writeFuelBits(0x800, 0, &event); err != nil {
		return err
	}
	// Once a pulse starts, finish its bounded release even if the HTTP client or
	// recording is cancelled. No retries follow a failed wire transaction.
	s.fuelPause(500 * time.Millisecond)
	if err = ctx.Err(); err != nil {
		return err
	}
	set, clear = 0, 0x1000
	if target == "gas" {
		set, clear = 0x1000, 0
	}
	if err = s.writeFuelBits(set, clear, &event); err != nil {
		return err
	}
	s.fuelPause(500 * time.Millisecond)
	if err = s.releaseFuelPulse(&event); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	s.fuelPause(500 * time.Millisecond)
	event.Acknowledged = true
	for i := 0; i < 10; i++ {
		m, err = s.fuelMain(&event)
		if err != nil {
			return err
		}
		event.ObservedMode = m.FuelMode
		if m.FuelMode == target || (target == "gas" && m.FuelMode == "waiting") {
			event.Result = "verified"
			return nil
		}
		s.fuelPause(200 * time.Millisecond)
	}
	event.Result = "unverified"
	return fmt.Errorf("fuel request sent; ECU has not confirmed %s operation", target)
}
