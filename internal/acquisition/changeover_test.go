package acquisition

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

type changeoverPeer struct {
	injectors         [2]byte
	rx                bytes.Buffer
	settings          config.Changeover
	writes            [][]byte
	rpm               uint16
	mask              uint16
	calibration       bool
	loseACK           bool
	mismatch          bool
	mismatchRecord    uint16
	sensor            byte
	cylinders         byte
	customTemperature bool
	beforeWrite       func()
	finalizations     int
	programmingDate   uint16
	preInjection      *uint16
	bankCorrections   []byte
}

func (p *changeoverPeer) Read(b []byte) (int, error) { return p.rx.Read(b) }
func (p *changeoverPeer) Close() error               { return nil }
func (p *changeoverPeer) Write(b []byte) (int, error) {
	status := byte(0x53)
	var payload []byte
	switch b[0] {
	case 0:
		switch b[1] {
		case 1:
			status = 0x96
		case 2:
			payload = []byte{0, 0x38, 0x34, 0x0b}
		default:
			status = 0xca
			payload = []byte{0x10}
		}
	case 1:
		if b[1] == 0x11 {
			payload = []byte{1}
		}
		if b[1] == 0x12 {
			p.finalizations++
		}
	case 0x11, 0x12, 0x13:
		p.writes = append(p.writes, append([]byte(nil), b...))
		if b[1] == 16 {
			p.settings.Speed = binary.LittleEndian.Uint16(b[2:])
		} else if b[1] == 15 {
			raw := uint16(b[2])
			p.settings.Temperature = &raw
		} else if b[1] == 17 {
			p.settings.Delay = uint16(b[2])
		} else if b[1] == 52 {
			p.cylinders = b[2]
		} else if b[1] == 148 && b[0] == 0x12 && b[2] < 2 {
			p.injectors[b[2]] = b[3]
		} else if b[1] == 30 {
			p.programmingDate = binary.LittleEndian.Uint16(b[2:])
		} else if b[1] == 241 && b[0] == 0x13 && b[2] == 11 && p.preInjection != nil {
			*p.preInjection = binary.LittleEndian.Uint16(b[3:])
		} else if b[1] == 134 && b[0] == 0x12 && b[3] == 0 {
			p.sensor = b[2]
		} else {
			panic("unexpected write")
		}
		if p.beforeWrite != nil {
			p.beforeWrite()
		}
		if p.loseACK {
			return len(b), nil
		}
	case 0x37:
		if b[1] != 158 || b[2] != 13 || len(p.bankCorrections) != 12 {
			panic("unexpected vector write")
		}
		p.writes = append(p.writes, append([]byte(nil), b...))
		p.bankCorrections = append([]byte(nil), b[3:15]...)
	case 9:
		if b[1] == 241 && b[2] == 11 && p.preInjection != nil {
			payload = []byte{byte(*p.preInjection), byte(*p.preInjection >> 8)}
		} else {
			status = 0xca
			payload = []byte{0x10}
		}
	case 0x48:
		payload = make([]byte, 30)
		binary.LittleEndian.PutUint16(payload, p.rpm)
	case 8, 40:
		switch b[1] {
		case 0:
			payload = []byte("SIMULATED ECU SERIAL")
		case 30:
			payload = []byte{byte(p.programmingDate), byte(p.programmingDate >> 8)}
		case 121:
			payload = []byte{0, 10}
		case 3:
			payload = []byte{128, 36, 137, 0}
			if p.customTemperature {
				payload[2] |= 4
			}
		case 52:
			payload = []byte{p.cylinders}
		case 148:
			payload = append([]byte(nil), p.injectors[:]...)
		case 134:
			payload = []byte{p.sensor, 0}
		case 158:
			if len(p.bankCorrections) == 12 {
				payload = append([]byte(nil), p.bankCorrections...)
			} else {
				status = 0xca
				payload = []byte{0x10}
			}
		case 15:
			if p.settings.Temperature != nil {
				payload = []byte{byte(*p.settings.Temperature)}
				if p.mismatch && p.mismatchRecord == 15 && len(p.writes) > 0 {
					payload[0]++
				}
			} else {
				status = 0xca
				payload = []byte{0x10}
			}
		case 16:
			payload = []byte{byte(p.settings.Speed), byte(p.settings.Speed >> 8)}
			if p.mismatch && p.mismatchRecord != 15 && len(p.writes) > 0 {
				payload[0]++
			}
		case 17:
			payload = []byte{byte(p.settings.Delay)}
		case 21:
			payload = []byte{2}
		case 172:
			payload = []byte{byte(p.mask), byte(p.mask >> 8)}
		case 53:
			payload = make([]byte, 30)
			if p.calibration {
				payload[0] = 0x80
			}
		default:
			status = 0xca
			payload = []byte{0x10}
		}
	default:
		status = 0xca
		payload = []byte{0x10}
	}
	reply := append([]byte{status, byte(len(payload))}, payload...)
	reply = append(reply, protocol.Sum(reply))
	p.rx.Write(reply)
	return len(b), nil
}
func changeoverSession() (*Session, *changeoverPeer) {
	p := &changeoverPeer{injectors: [2]byte{22, 22}, cylinders: 5, settings: config.Changeover{Speed: 1600, Delay: 30}}
	s := &Session{port: p, client: &protocol.Client{Transport: p, Echo: protocol.EchoNone}, timebase: 2560, identification: "0038340b", streamUsable: true, now: func() time.Time { return time.Now().UTC() }}
	s.pause = func(time.Duration) {}
	return s, p
}
func TestChangeoverBackupPrecedesWritesAndFullReadback(t *testing.T) {
	s, p := changeoverSession()
	old := p.settings
	want := config.Changeover{Speed: 1651, Delay: 25}
	backed := false
	result, err := s.ApplyChangeover(context.Background(), old, want, func(before config.Readback, event telemetry.ECUAction) (string, error) {
		if len(p.writes) != 0 || event.Result != "prepared" || len(event.Writes) != 2 {
			t.Fatal("write before backup", event)
		}
		if _, err := config.OpenDocument(before.Data); err != nil {
			t.Fatal(err)
		}
		backed = true
		return "backup.ml8", nil
	})
	if err != nil || !backed || p.settings != want || len(p.writes) != 2 {
		t.Fatal(err, p.settings, p.writes)
	}
	actual, err := config.ReadChangeover(result.Reads)
	if err != nil || *actual != want {
		t.Fatal(actual, err)
	}
	events := s.DrainInjectorActions()
	if len(events) != 1 || events[0].Result != "verified" || events[0].Backup != "backup.ml8" {
		t.Fatal(events)
	}
	if _, err := telemetry.RecordingAction(actionJSON(t, events[0])); err != nil {
		t.Fatal(err)
	}
}
func TestChangeoverGuardsNeverWrite(t *testing.T) {
	for _, kind := range []string{"stale", "mask", "calibration", "backup", "changed-during-backup", "profile", "invalid", "cancelled"} {
		t.Run(kind, func(t *testing.T) {
			s, p := changeoverSession()
			expected := p.settings
			desired := config.Changeover{Speed: 1650, Delay: 25}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch kind {
			case "stale":
				expected.Delay++
			case "mask":
				p.mask = 1
			case "calibration":
				p.calibration = true
			case "profile":
				s.identification = "other"
			case "invalid":
				desired.Speed = 0
			case "cancelled":
				cancel()
			}
			_, err := s.ApplyChangeover(ctx, expected, desired, func(config.Readback, telemetry.ECUAction) (string, error) {
				if kind == "backup" {
					return "", errors.New("disk full")
				}
				if kind == "changed-during-backup" {
					p.settings.Delay++
				}
				return "backup.ml8", nil
			})
			if err == nil || len(p.writes) != 0 {
				t.Fatal(kind, err, p.writes)
			}
		})
	}
}
func TestChangeoverLostAckAndMismatchStopStream(t *testing.T) {
	for _, kind := range []string{"ack", "mismatch"} {
		t.Run(kind, func(t *testing.T) {
			s, p := changeoverSession()
			old := p.settings
			p.loseACK = kind == "ack"
			p.mismatch = kind == "mismatch"
			_, err := s.ApplyChangeover(context.Background(), old, config.Changeover{Speed: 1650, Delay: 25}, func(config.Readback, telemetry.ECUAction) (string, error) { return "backup.ml8", nil })
			var fatal *FatalError
			if !errors.As(err, &fatal) || s.streamUsable || len(p.writes) != 1 {
				t.Fatal(err, s.streamUsable, p.writes)
			}
			if p.settings.Speed != 1650 {
				t.Fatal("peer did not apply lost-ack write")
			}
		})
	}
}
func TestChangeoverCancellationVerifiesSentWriteAndSkipsRemainder(t *testing.T) {
	s, p := changeoverSession()
	old := p.settings
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.beforeWrite = cancel
	_, err := s.ApplyChangeover(ctx, old, config.Changeover{Speed: 1650, Delay: 25}, func(config.Readback, telemetry.ECUAction) (string, error) { return "backup.ml8", nil })
	if !errors.Is(err, context.Canceled) || len(p.writes) != 1 || p.settings.Delay != 30 {
		t.Fatal(err, p.writes)
	}
	events := s.DrainInjectorActions()
	last := events[len(events)-1]
	if !last.Writes[0].Acknowledged || last.Parameters[len(last.Parameters)-1].Record != 16 || last.Result != "unverified" {
		t.Fatal(last)
	}
}

func actionJSON(t *testing.T, a telemetry.ECUAction) []byte {
	t.Helper()
	b, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestChangeoverAppliesWhileEngineRunning(t *testing.T) {
	s, p := changeoverSession()
	p.rpm = 900
	before := p.settings
	desired := config.Changeover{Speed: 1650, Delay: 31}
	backed := false
	result, err := s.ApplyChangeover(context.Background(), before, desired, func(data config.Readback, event telemetry.ECUAction) (string, error) {
		if len(p.writes) != 0 {
			t.Fatal("write preceded backup")
		}
		if _, err := config.OpenDocument(data.Data); err != nil {
			t.Fatal(err)
		}
		backed = true
		return "backup.ml8", nil
	})
	if err != nil || !backed || p.settings != desired || len(p.writes) != 2 {
		t.Fatal(err, backed, p.settings, p.writes)
	}
	readback, err := config.ReadChangeover(result.Reads)
	if err != nil || *readback != desired {
		t.Fatal(readback, err)
	}
	events := s.DrainInjectorActions()
	if len(events) != 1 || events[0].Result != "verified" || len(events[0].Packets) == 0 {
		t.Fatal(events)
	}
	for _, packet := range events[0].Packets {
		b, err := hex.DecodeString(packet.Hex)
		if err != nil {
			t.Fatal(err)
		}
		main, err := telemetry.DecodeMain(b, s.timebase)
		if err != nil || main.RPM != 900 {
			t.Fatal(main.RPM, err)
		}
	}
}

func temperatureSettings(raw uint16) config.Changeover {
	return config.Changeover{Speed: 1600, Delay: 30, Temperature: &raw}
}
func TestReducerTemperatureOnlyWriteAndReadback(t *testing.T) {
	s, p := changeoverSession()
	p.settings = temperatureSettings(113)
	old := p.settings
	desired := temperatureSettings(110)
	back, err := s.ApplyChangeover(context.Background(), old, desired, func(data config.Readback, event telemetry.ECUAction) (string, error) {
		before, e := config.ReadChangeover(data.Reads)
		if e != nil || !old.Matches(*before) || len(p.writes) != 0 || len(event.Writes) != 1 || event.Writes[0].Record != 15 {
			t.Fatal(before, e, event)
		}
		return "backup.ml8", nil
	})
	if err != nil || len(p.writes) != 1 || !bytes.Equal(p.writes[0], []byte{0x11, 15, 110, 0x8e}) {
		t.Fatal(err, p.writes)
	}
	after, err := config.ReadChangeover(back.Reads)
	if err != nil || !desired.Matches(*after) {
		t.Fatal(after, err)
	}
	events := s.DrainInjectorActions()
	if len(events) != 1 || events[0].Result != "verified" {
		t.Fatal(events)
	}
	if _, err := telemetry.RecordingAction(actionJSON(t, events[0])); err != nil {
		t.Fatal(err)
	}
}
func TestReducerTemperatureGuardsBeforeWrites(t *testing.T) {
	for _, kind := range []string{"stale", "missing-baseline", "changed-during-backup", "sensor-during-backup", "custom-during-backup", "invalid"} {
		t.Run(kind, func(t *testing.T) {
			s, p := changeoverSession()
			p.settings = temperatureSettings(113)
			old := p.settings
			desired := temperatureSettings(110)
			switch kind {
			case "stale":
				old = temperatureSettings(112)
			case "missing-baseline":
				old.Temperature = nil
			case "invalid":
				desired = temperatureSettings(0)
			}
			_, err := s.ApplyChangeover(context.Background(), old, desired, func(config.Readback, telemetry.ECUAction) (string, error) {
				switch kind {
				case "changed-during-backup":
					p.settings = temperatureSettings(112)
				case "sensor-during-backup":
					p.sensor = 1
				case "custom-during-backup":
					p.customTemperature = true
				}
				return "backup.ml8", nil
			})
			if err == nil || len(p.writes) != 0 {
				t.Fatal(kind, err, p.writes)
			}
		})
	}
}
func TestReducerLostAckAndMismatchStopStream(t *testing.T) {
	for _, kind := range []string{"ack", "mismatch"} {
		t.Run(kind, func(t *testing.T) {
			s, p := changeoverSession()
			p.settings = temperatureSettings(113)
			old := p.settings
			p.loseACK = kind == "ack"
			p.mismatch = kind == "mismatch"
			p.mismatchRecord = 15
			_, err := s.ApplyChangeover(context.Background(), old, temperatureSettings(110), func(config.Readback, telemetry.ECUAction) (string, error) { return "backup.ml8", nil })
			var fatal *FatalError
			if !errors.As(err, &fatal) || s.streamUsable || len(p.writes) != 1 || *p.settings.Temperature != 110 {
				t.Fatal(err, s.streamUsable, p.writes)
			}
		})
	}
}
func TestOtherChangeoverEditsPreserveReducerRawByte(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		t.Run(map[bool]string{false: "current", true: "legacy"}[legacy], func(t *testing.T) {
			s, p := changeoverSession()
			p.settings = temperatureSettings(117)
			old := p.settings
			desired := old
			desired.Delay = 31
			if legacy {
				old.Temperature = nil
				desired.Temperature = nil
			}
			_, err := s.ApplyChangeover(context.Background(), old, desired, func(config.Readback, telemetry.ECUAction) (string, error) { return "backup.ml8", nil })
			if err != nil || len(p.writes) != 1 || p.writes[0][1] != 17 || *p.settings.Temperature != 117 {
				t.Fatal(err, p.writes, p.settings)
			}
		})
	}
}
