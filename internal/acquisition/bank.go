package acquisition

import (
	"github.com/acheronfail/prado_view/internal/telemetry"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// SetBankPetrol groups the native per-channel mask by the two established ECU
// channel sets. These are not asserted to be the engine's physical left/right
// banks. Overrides remain selected until restored or the recording ends.
func (s *Session) SetBankPetrol(ctx context.Context, bank int, enabled bool) error {
	return s.setPetrolOverride(ctx, bank, "", enabled)
}

// SetChannelPetrol independently changes one bit of the same owned override
// mask as bank controls. It persists until toggled off or the session restores.
func (s *Session) SetChannelPetrol(ctx context.Context, channel string, enabled bool) error {
	return s.setPetrolOverride(ctx, 0, channel, enabled)
}
func (s *Session) setPetrolOverride(ctx context.Context, bank int, channel string, enabled bool) (err error) {
	event := telemetry.ECUAction{Kind: "bank_action", Time: s.clock(), Operation: "bank_override", Bank: bank, Enabled: enabled, Result: "rejected"}
	if channel != "" {
		event.Operation = "channel_override"
		event.Channel = channel
	}
	defer func() {
		if event.Kind == "" {
			return
		}
		if err != nil {
			event.Error = err.Error()
		}
		s.actions = append(s.actions, event)
	}()
	validChannel := false
	for _, id := range telemetry.Channels {
		if id == channel {
			validChannel = true
		}
	}
	if !(channel == "" && (bank == 1 || bank == 2) || bank == 0 && validChannel) {
		return fmt.Errorf("choose an available ECU channel or bank")
	}
	if s.closed || !s.streamUsable || !s.controlSupported || s.fuelPulseOwned {
		return fmt.Errorf("bank overrides are unavailable for this ECU session")
	}
	if s.injectorDirty && s.injectorKind != "bank" {
		return fmt.Errorf("restore the single injector check first")
	}
	level, e := s.controlRead(ctx, 21, false, 1, &event)
	if e != nil {
		return e
	}
	flags, e := s.controlRead(ctx, 3, true, 4, &event)
	if e != nil {
		return e
	}
	if !telemetry.SupportsInjectorSubstitution(s.identification, level[0], flags) {
		return fmt.Errorf("ECU capabilities do not permit injector substitution")
	}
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
	sample, e := telemetry.DecodePackets(event.Packets, s.timebase, "ECU scalar record 121")
	if e != nil {
		return s.failControl(e)
	}
	raw, e := s.controlRead(ctx, 172, false, 2, &event)
	if e != nil {
		return e
	}
	current := binary.LittleEndian.Uint16(raw)
	event.Baseline = &current
	if current != s.injectorMask || (current != 0 && !s.injectorDirty) {
		return fmt.Errorf("an injector override is selected outside this session")
	}
	var bankMask uint16
	for i, c := range sample.Petrol {
		if (channel == "" && c.DisplayGroup != bank || channel != "" && c.Channel != channel) || c.Milliseconds == nil {
			continue
		}
		bankMask |= 1 << uint(i)
		if enabled && current&(1<<uint(i)) == 0 && (sample.Main.FuelMode != "gas" || sample.Main.RPM == 0 || *c.Milliseconds <= 0 || sample.Gas[i].Milliseconds == nil || *sample.Gas[i].Milliseconds <= 0) {
			return fmt.Errorf("selected channels must have active petrol and gas timings")
		}
	}
	if !enabled {
		for i, g := range telemetry.DisplayGroups {
			if channel == "" && g == bank || channel != "" && telemetry.Channels[i] == channel {
				bankMask |= 1 << uint(i)
			}
		}
	}
	if bankMask == 0 {
		return fmt.Errorf("no available channels for this selection")
	}
	next := current & ^bankMask
	if enabled {
		next = current | bankMask
	}
	event.Mask = next
	if next == current {
		event.Readback = &current
		event.Result = "verified"
		return nil
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	// Own every possibly selected bit before transmission, including on lost ACK.
	s.injectorDirty = true
	s.injectorKind = "bank"
	s.injectorMask = current | next
	s.injectorChannel = ""
	s.injectorExpires = time.Time{}
	s.injectorState = "active"
	event.WriteAttempted = true
	event.Result = "unverified"
	if e = s.client.WriteInjectorOverrideMask(next); e != nil {
		return s.failControl(e)
	}
	event.Acknowledged = true
	back, e := s.controlRead(context.Background(), 172, false, 2, &event)
	if e != nil {
		return e
	}
	value := binary.LittleEndian.Uint16(back)
	event.Readback = &value
	if value != next {
		return s.failControl(fmt.Errorf("bank selection did not match ECU readback"))
	}
	s.injectorMask = next
	s.injectorDirty = next != 0
	s.diagnosisAt = time.Time{}
	event.Result = "verified"
	if next == 0 {
		s.injectorState = "restored"
	}
	if ctx.Err() != nil {
		s.actions = append(s.actions, event)
		event = telemetry.ECUAction{}
		return errors.Join(ctx.Err(), s.restoreInjector("cancelled"))
	}
	return nil
}
