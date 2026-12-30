package acquisition

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"testing"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

type rangeCapturePeer struct {
	*levelSensorPeer
	references                                []byte
	level, status                             byte
	badRead, unavailable, reject, otherSerial bool
}

func (p *rangeCapturePeer) Write(b []byte) (int, error) {
	var payload []byte
	status := byte(83)
	switch {
	case b[0] == 0x48 && b[1] == 1:
		payload = make([]byte, 30)
		binary.LittleEndian.PutUint16(payload, p.rpm)
		payload[11] = p.status
		payload[13] = p.level
	case b[0] == 8 && b[1] == 18:
		payload = bytes.Clone(p.references)
		if p.unavailable {
			status = 202
			payload = []byte{16}
		} else if p.badRead && len(p.writes) > 0 {
			payload[1] ^= 1
		}
	case b[0] == 0x12 && b[1] == 18:
		if len(b) != 5 {
			panic("endpoint word shape")
		}
		p.references = bytes.Clone(b[2:4])
		p.writes = append(p.writes, bytes.Clone(b))
		if p.reject {
			status = 202
			payload = []byte{16}
		}
	case b[0] == 40 && b[1] == 0 && p.otherSerial:
		payload = []byte("DIFFERENT ECU SERIAL")
	default:
		return p.levelSensorPeer.Write(b)
	}
	reply := append([]byte{status, byte(len(payload))}, payload...)
	p.rx.Write(append(reply, protocol.Sum(reply)))
	return len(b), nil
}
func rangeSession() (*Session, *rangeCapturePeer) {
	s, base := changeoverSession()
	base.rpm = 900
	p := &rangeCapturePeer{levelSensorPeer: &levelSensorPeer{changeoverPeer: base, selector: 4, points: []byte{10, 20, 30, 40}}, references: []byte{30, 210}, level: 45}
	s.client.Transport = p
	return s, p
}
func TestLevelRangeOwnerCapturesAndPreservesOtherEndpoint(t *testing.T) {
	for _, operation := range []string{"empty", "full"} {
		t.Run(operation, func(t *testing.T) {
			s, p := rangeSession()
			if operation == "full" {
				p.level = 0
			} // A positive zero is not an unavailable sample.
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			backed := false
			result, e := s.CaptureLevelRange(context.Background(), before.Data, config.LevelRange{Empty: 30, Full: 210}, operation, func(backup config.Readback, event telemetry.ECUAction) (string, error) {
				if len(p.writes) != 0 || event.Result != "prepared" || len(event.Writes) != 1 || event.Writes[0].Record != 18 {
					t.Fatal("capture wrote before prepared backup", event)
				}
				found := false
				for _, r := range backup.Reads {
					if r.Record == 18 && r.Available && bytes.Equal(r.Data, []byte{30, 210}) {
						found = true
					}
				}
				if !found {
					t.Fatal("runtime18 omitted from backup evidence")
				}
				params := false
				for _, r := range event.Parameters {
					if r.Record == 18 && r.Hex == "1ed2" {
						params = true
					}
				}
				if !params {
					t.Fatal("prepared audit omitted original endpoints")
				}
				backed = true
				return "level-before.ml8", nil
			})
			if e != nil || !backed || result.Reading != p.level || len(p.writes) != 1 || p.finalizations != 0 {
				t.Fatal("level capture", e, result, p.writes)
			}
			want := []byte{30, 210}
			if operation == "empty" {
				want[0] = p.level
			} else {
				want[1] = p.level
			}
			if !bytes.Equal(p.references, want) {
				t.Fatal("neighbour endpoint changed", p.references)
			}
			cmp, e := config.CompareConfigurations(before.Data, result.Configuration.Data)
			if e != nil || len(cmp.Differences) != 0 {
				t.Fatal("capture changed a file setting", e, cmp)
			}
			events := s.DrainInjectorActions()
			if len(events) != 1 || events[0].Result != "verified" || !events[0].Acknowledged || events[0].Writes[0].Hex != hex.EncodeToString(want) {
				t.Fatal("capture audit", events)
			}
		})
	}
}
func TestLevelRangeOwnerRejectsRacesAndUncertainWrites(t *testing.T) {
	for _, kind := range []string{"references", "settings", "serial", "sample", "stopped", "status", "backup", "corrupt", "reject"} {
		t.Run(kind, func(t *testing.T) {
			s, p := rangeSession()
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			p.badRead = kind == "corrupt"
			p.reject = kind == "reject"
			_, e = s.CaptureLevelRange(context.Background(), before.Data, config.LevelRange{Empty: 30, Full: 210}, "empty", func(_ config.Readback, _ telemetry.ECUAction) (string, error) {
				switch kind {
				case "references":
					p.references[1]++
				case "settings":
					p.settings.Delay++
				case "serial":
					p.otherSerial = true
				case "sample":
					p.level++
				case "stopped":
					p.rpm = 0
				case "status":
					p.status = 16
				case "backup":
					return "", fmt.Errorf("disk unavailable")
				}
				return "before.ml8", nil
			})
			if e == nil {
				t.Fatal("unsafe capture accepted", kind)
			}
			uncertain := kind == "corrupt" || kind == "reject"
			if uncertain {
				var fatal *FatalError
				if !errors.As(e, &fatal) || s.streamUsable || len(p.writes) != 1 {
					t.Fatal("uncertain capture did not fail closed", kind, e, p.writes)
				}
			} else if len(p.writes) != 0 {
				t.Fatal("write after rejected preflight/backup", kind, e)
			}
		})
	}
}
func TestLevelRangeOwnerUnavailableNoOpAndNativeGuards(t *testing.T) {
	for _, kind := range []string{"unavailable", "malformed", "stopped", "status", "override", "preset", "stale", "noop"} {
		t.Run(kind, func(t *testing.T) {
			s, p := rangeSession()
			switch kind {
			case "unavailable":
				p.unavailable = true
			case "malformed":
				// Corrupt the reply after obtaining the reviewed baseline.
			case "stopped":
				p.rpm = 0
			case "status":
				p.status = 16
			case "override":
				p.mask = 1
			case "preset":
				p.selector = 129
			case "noop":
				p.level = 30
			}
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			if kind == "malformed" {
				p.references = []byte{1}
			}
			refs := config.LevelRange{Empty: 30, Full: 210}
			if kind == "stale" {
				refs.Full = 200
			}
			backed := false
			_, e = s.CaptureLevelRange(context.Background(), before.Data, refs, "empty", func(config.Readback, telemetry.ECUAction) (string, error) { backed = true; return "before.ml8", nil })
			if kind == "noop" {
				if e != nil || backed {
					t.Fatal("no-op capture", e)
				}
			} else if e == nil {
				t.Fatal("invalid capture allowed", kind)
			}
			if len(p.writes) != 0 {
				t.Fatal("unexpected capture write", kind)
			}
			if kind == "unavailable" && !s.streamUsable {
				t.Fatal("canonical unavailable reply desynchronised session")
			}
		})
	}
}

func TestLevelReferenceReadCancellationDoesNotDesynchronise(t *testing.T) {
	s, _ := rangeSession()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := s.ReadLevelReferences(ctx); !errors.Is(e, context.Canceled) || !s.streamUsable {
		t.Fatal("cancelled read poisoned an untouched stream", e)
	}
}
