// Package acquisition owns the ECU session shared by desktop capture. All reads
// and optional injector-check operations must run on the same acquisition owner.
package acquisition

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/serial"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

type Session struct {
	port             io.ReadWriteCloser
	client           *protocol.Client
	timebase         uint16
	calibration      *telemetry.Context
	diagnosis        *telemetry.Diagnosis
	diagnosisAt      time.Time
	identification   string
	controlSupported bool
	streamUsable     bool
	closed           bool
	closeError       error
	injectorDirty    bool
	injectorChannel  string
	injectorExpires  time.Time
	injectorState    string
	injectorKind     string
	injectorMask     uint16
	actions          []telemetry.InjectorAction
	now              func() time.Time
	fuelPulseOwned   bool
	pause            func(time.Duration)
}

func Open(device string) (*Session, error) {
	p, err := serial.Open(device, 9600, time.Second)
	if err != nil {
		return nil, err
	}
	return Connect(p)
}

// Connect accepts an owned transport so the complete reader can be exercised
// against a PTY peer without a vehicle. Any setup failure ends this transport.
func Connect(p io.ReadWriteCloser) (*Session, error) {
	connected := false
	defer func() {
		if !connected {
			p.Close()
		}
	}()
	c := &protocol.Client{Transport: p, Echo: protocol.EchoFrame}
	id, err := c.Identify()
	if err != nil {
		return nil, fmt.Errorf("identify ECU: %w", err)
	}
	if _, err := c.Connect(); err != nil {
		return nil, err
	}
	b, err := c.ReadParameter(121, -1, -1, false)
	if err != nil {
		return nil, fmt.Errorf("read timing scale: %w", err)
	}
	if len(b) != 2 || binary.LittleEndian.Uint16(b) == 0 {
		return nil, fmt.Errorf("invalid timing scale %x", b)
	}
	s := &Session{port: p, client: c, timebase: binary.LittleEndian.Uint16(b), identification: hex.EncodeToString(id), streamUsable: true, now: time.Now, injectorState: "ready"}
	// Only use the calibration read profile observed on this exact ECU/firmware.
	if hex.EncodeToString(id) == "0038340b" {
		profile := &telemetry.Context{Identification: hex.EncodeToString(id), Source: "ECU calibration reads at GUI capture start"}
		var level byte
		for _, record := range []uint16{3, 120, 134, 194, 21} {
			vector := record != 134 && record != 21
			raw, err := c.ReadParameter(record, -1, -1, vector)
			if err != nil {
				return nil, fmt.Errorf("read calibration %d: %w", record, err)
			}
			if record == 21 {
				if len(raw) != 1 {
					return nil, fmt.Errorf("invalid configuration level")
				}
				level = raw[0]
			}
			profile.Parameters = append(profile.Parameters, telemetry.Parameter{Record: record, Vector: vector, Time: time.Now().UTC(), Hex: hex.EncodeToString(raw)})
		}
		flags, _ := hex.DecodeString(profile.Parameters[0].Hex)
		if len(flags) != 4 {
			return nil, fmt.Errorf("invalid ECU capability words")
		}
		if binary.LittleEndian.Uint16(flags[2:])&4 != 0 {
			for _, record := range []uint16{138, 139} {
				raw, err := c.ReadParameter(record, -1, -1, true)
				if err != nil {
					return nil, err
				}
				profile.Parameters = append(profile.Parameters, telemetry.Parameter{Record: record, Vector: true, Time: time.Now().UTC(), Hex: hex.EncodeToString(raw)})
			}
		}
		axis, err := config.NewReader(c, c.Version).Read(context.Background(), pressureAxisQuery)
		if err != nil {
			return nil, err
		}
		if axis.Available {
			profile.Parameters = append(profile.Parameters, pressureAxisParameter(axis))
		}
		s.calibration = profile
		s.controlSupported = telemetry.SupportsInjectorSubstitution(s.identification, level, flags)
	}
	connected = true
	return s, nil
}

func (s *Session) Next(ctx context.Context) (sample telemetry.Snapshot, err error) {
	if s.closed {
		return sample, fmt.Errorf("ECU session is closed")
	}
	if !s.streamUsable {
		return sample, &FatalError{fmt.Errorf("ECU transport is no longer usable")}
	}
	if err = ctx.Err(); err != nil {
		return sample, err
	}
	if s.injectorDirty && !s.injectorExpires.IsZero() && !s.clock().Before(s.injectorExpires) {
		if err = s.restoreInjector("timeout"); err != nil {
			return sample, err
		}
	}
	defer func() {
		if err != nil && err != context.Canceled && err != context.DeadlineExceeded {
			s.streamUsable = false
		}
	}()
	packets := make([]telemetry.Packet, 0, 3)
	for _, id := range []byte{1, 4, 5} {
		if err := ctx.Err(); err != nil {
			return telemetry.Snapshot{}, err
		}
		b, err := s.client.ReadPacket(id)
		if err != nil {
			return telemetry.Snapshot{}, fmt.Errorf("read injector data: %w", err)
		}
		packets = append(packets, telemetry.Packet{Record: id, Time: time.Now().UTC(), Hex: hex.EncodeToString(b)})
	}
	sample, err = telemetry.DecodePackets(packets, s.timebase, "ECU scalar record 121")
	if err != nil {
		return sample, err
	}
	if s.injectorDirty && (sample.Main.FuelMode != "gas" || sample.Main.RPM == 0) {
		if err = s.restoreInjector("fuel_changed"); err != nil {
			return sample, err
		}
	}
	if s.calibration != nil {
		err = s.calibration.Apply(&sample.Main)
		sample.Context = s.calibration
	}
	if err != nil {
		return sample, err
	}
	// The profile's vector/override reads are captured; conditional injector
	// fault-mask reads follow 4a9694 and4a9b92. Use the native diagnosis
	// timer's three-second cadence, not the chart's higher polling frequency.
	if s.calibration != nil && (s.diagnosisAt.IsZero() || time.Since(s.diagnosisAt) >= 3*time.Second) {
		s.diagnosis, err = s.readDiagnosis(ctx)
		if err != nil {
			return sample, err
		}
		s.diagnosisAt = time.Now()
	}
	sample.Diagnosis = s.diagnosis
	return sample, err
}

func (s *Session) readDiagnosis(ctx context.Context) (*telemetry.Diagnosis, error) {
	var parameters []telemetry.Parameter
	read := func(record uint16, index int, vector bool) ([]byte, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		b, err := s.client.ReadParameter(record, index, -1, vector)
		if err != nil {
			return nil, fmt.Errorf("read diagnosis parameter %d: %w", record, err)
		}
		p := telemetry.Parameter{Record: record, Vector: vector, Time: time.Now().UTC(), Hex: hex.EncodeToString(b)}
		if index >= 0 {
			v := uint16(index)
			p.Index = &v
		}
		parameters = append(parameters, p)
		return b, nil
	}
	faults, err := read(29, -1, true)
	if err != nil {
		return nil, err
	}
	// Validate the aggregate reply before issuing any dependent reads.
	if _, err := telemetry.DecodeDiagnosis(parameters); err != nil {
		return nil, err
	}
	for bit, record := range []uint16{32, 33} {
		if faults[0]&(1<<uint(bit)) != 0 {
			if _, err := read(record, -1, false); err != nil {
				return nil, err
			}
		}
	}
	for _, q := range []struct {
		record uint16
		index  int
	}{{172, -1}, {59, -1}, {86, 0}, {60, -1}, {86, 2}} {
		if _, err := read(q.record, q.index, false); err != nil {
			return nil, err
		}
	}
	// Counter78 is optional on other firmware. Only an aligned, checksum-valid
	// unsupported reply is omitted; transport/malformed replies remain failures.
	if _, err := read(78, -1, false); err != nil {
		var status *protocol.StatusError
		if !errors.As(err, &status) || status.Status != 0xca || !bytes.Equal(status.Payload, []byte{0x10}) {
			return nil, err
		}
	}
	return telemetry.DecodeDiagnosis(parameters)
}

func (s *Session) Close() error {
	if s.closed {
		return s.closeError
	}
	var err error
	if s.injectorDirty {
		err = s.restoreInjector("close")
	}
	if s.fuelPulseOwned {
		event := telemetry.ECUAction{Kind: "fuel_action", Time: s.clock(), Operation: "fuel_pulse_release", Result: "unverified"}
		e := s.releaseFuelPulse(&event)
		if e != nil {
			event.Error = e.Error()
		} else {
			event.Result = "verified"
		}
		s.actions = append(s.actions, event)
		err = errors.Join(err, e)
	}
	s.closed = true
	s.closeError = errors.Join(err, s.port.Close())
	return s.closeError
}
