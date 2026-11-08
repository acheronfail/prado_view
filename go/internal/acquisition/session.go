// Package acquisition owns a read-only ECU session shared by desktop capture.
package acquisition

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"time"

	"aeb.local/client/internal/protocol"
	"aeb.local/client/internal/serial"
	"aeb.local/client/internal/telemetry"
)

type Session struct {
	port        io.ReadWriteCloser
	client      *protocol.Client
	timebase    uint16
	calibration *telemetry.Context
}

func Open(device string) (*Session, error) {
	p, err := serial.Open(device, 9600, time.Second)
	if err != nil {
		return nil, err
	}
	s, err := Connect(p)
	if err != nil {
		p.Close()
		return nil, err
	}
	return s, nil
}

// Connect accepts an owned transport so the complete reader can be exercised
// against a PTY peer without a vehicle. Any setup failure ends this transport.
func Connect(p io.ReadWriteCloser) (*Session, error) {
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
	s := &Session{port: p, client: c, timebase: binary.LittleEndian.Uint16(b)}
	// Only use the calibration read profile observed on this exact ECU/firmware.
	if hex.EncodeToString(id) == "0038340b" {
		profile := &telemetry.Context{Identification: hex.EncodeToString(id), Source: "ECU calibration reads at GUI capture start"}
		for _, record := range []uint16{3, 120, 134, 194} {
			raw, err := c.ReadParameter(record, -1, -1, record != 134)
			if err != nil {
				return nil, fmt.Errorf("read calibration %d: %w", record, err)
			}
			profile.Parameters = append(profile.Parameters, telemetry.Parameter{Record: record, Vector: record != 134, Time: time.Now().UTC(), Hex: hex.EncodeToString(raw)})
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
		s.calibration = profile
	}
	return s, nil
}

func (s *Session) Next(ctx context.Context) (telemetry.Snapshot, error) {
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
	sample, err := telemetry.DecodePackets(packets, s.timebase, "ECU scalar record 121")
	if err != nil {
		return sample, err
	}
	if s.calibration != nil {
		err = s.calibration.Apply(&sample.Main)
		sample.Context = s.calibration
	}
	return sample, err
}

func (s *Session) Close() error { return s.port.Close() }
