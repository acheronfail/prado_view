package acquisition

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/acheronfail/prado_view/internal/protocol"
)

// Stateful ECU peer: records writes independently of acknowledgements, so a
// lost acknowledgement still leaves the simulated ECU override applied.
type injectorPeer struct {
	rx                                                                bytes.Buffer
	requests                                                          [][]byte
	mask                                                              uint16
	loseACK                                                           bool
	mismatch                                                          bool
	gas                                                               bool
	closed                                                            int
	afterWrite                                                        func()
	faults                                                            [5]byte
	faultACKLost                                                      bool
	starts                                                            byte
	startsACKLost, startsMismatch, startsUnavailable, startsMalformed bool
	metadata                                                          []byte
	metadataACKLost, metadataMismatch                                 bool
	flags                                                             []byte
	fuelACKLost                                                       bool
}

func (p *injectorPeer) Read(b []byte) (int, error) { return p.rx.Read(b) }
func (p *injectorPeer) Close() error               { p.closed++; return nil }
func (p *injectorPeer) Write(b []byte) (int, error) {
	p.requests = append(p.requests, append([]byte(nil), b...))
	var payload []byte
	switch {
	case len(b) == 7 && b[0] == 0x34 && b[1] == 3:
		p.flags = append([]byte(nil), b[2:6]...)
		if binary.LittleEndian.Uint16(p.flags)&0x800 == 0 {
			p.gas = binary.LittleEndian.Uint16(p.flags)&0x1000 != 0
		}
		if p.fuelACKLost {
			return len(b), nil
		}
	case len(b) == 3 && b[0] == 40 && b[1] == 53:
		payload = append([]byte(nil), p.metadata...)
		if len(payload) == 0 {
			payload = make([]byte, 30)
		}
	case len(b) == 5 && b[0] == 18 && b[1] == 53:
		if !p.metadataMismatch {
			p.metadata[b[2]] = b[3]
		}
		if p.metadataACKLost {
			return len(b), nil
		}
	case len(b) == 3 && b[0] == 40 && b[1] == 29:
		payload = append([]byte(nil), p.faults[:]...)
	case len(b) == 3 && b[0] == 8 && b[1] == 78:
		if p.startsUnavailable {
			response := []byte{0xca, 1, 0x10}
			p.rx.Write(append(response, protocol.Sum(response)))
			return len(b), nil
		}
		payload = []byte{p.starts}
		if p.startsMalformed {
			payload = append(payload, 0)
		}
	case len(b) == 3 && b[0] == 8 && (b[1] == 32 || b[1] == 33):
		payload = []byte{0}
	case len(b) == 3 && b[0] == 8 && (b[1] == 59 || b[1] == 60):
		payload = []byte{1, 0}
	case len(b) == 4 && b[0] == 9 && b[1] == 86:
		payload = []byte{0, 0}
	case len(b) == 5 && b[0] == 18 && b[1] == 29:
		p.faults[b[2]] = 0
		if p.faultACKLost {
			return len(b), nil
		}
	case len(b) == 4 && b[0] == 17 && b[1] == 78:
		if !p.startsMismatch {
			p.starts = 0
		}
		if p.afterWrite != nil {
			p.afterWrite()
		}
		if p.startsACKLost {
			return len(b), nil
		}
	case bytes.Equal(b, []byte{8, 21, 29}):
		payload = []byte{2}
	case bytes.Equal(b, []byte{40, 3, 43}):
		payload = []byte{0x80, 0x24, 0x89, 0}
		if p.flags != nil {
			payload = append([]byte(nil), p.flags...)
		}
	case bytes.Equal(b, []byte{8, 172, 180}):
		payload = make([]byte, 2)
		binary.LittleEndian.PutUint16(payload, p.mask)
		if p.mismatch && p.mask != 0 {
			payload[0] = 1
		}
	case len(b) == 3 && b[0] == 72:
		if b[1] == 1 {
			payload = make([]byte, 30)
			binary.LittleEndian.PutUint16(payload, 900)
			payload[11] = 0x80
			if p.gas {
				payload[11] = 0x90
			}
		} else {
			payload = make([]byte, 16)
			for i := 0; i < 8; i++ {
				v := uint16(1200)
				if i == 3 || i == 7 {
					v = 65535
				}
				binary.LittleEndian.PutUint16(payload[i*2:], v)
			}
		}
	case len(b) == 5 && b[0] == 18 && b[1] == 172:
		p.mask = binary.LittleEndian.Uint16(b[2:])
		if p.afterWrite != nil {
			p.afterWrite()
		}
		if p.loseACK {
			return len(b), nil
		}
	default:
		return 0, errors.New("unexpected request")
	}
	response := append([]byte{0x53, byte(len(payload))}, payload...)
	response = append(response, protocol.Sum(response))
	p.rx.Write(response)
	return len(b), nil
}
func testSession() (*Session, *injectorPeer, *time.Time) {
	p := &injectorPeer{gas: true}
	now := time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC)
	s := &Session{port: p, client: &protocol.Client{Transport: p, Echo: protocol.EchoNone}, timebase: 2560, identification: "0038340b", controlSupported: true, streamUsable: true, now: func() time.Time { return now }}
	return s, p, &now
}
func TestInjectorCheckRestoresOnClose(t *testing.T) {
	s, p, _ := testSession()
	if err := s.StartInjectorCheck(context.Background(), "E"); err != nil {
		t.Fatal(err)
	}
	if p.mask != 16 || s.InjectorStatus().State != "active" {
		t.Fatal(p.mask, s.InjectorStatus())
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	events := s.DrainInjectorActions()
	if p.mask != 0 || p.closed != 1 || len(events) != 2 || events[0].Result != "verified" || events[1].Operation != "close" || events[1].Result != "verified" {
		t.Fatal(p.mask, p.closed, events)
	}
	if len(s.DrainInjectorActions()) != 0 {
		t.Fatal("events returned twice")
	}
}
func TestInjectorExpiryRestoresBeforePolling(t *testing.T) {
	s, p, now := testSession()
	if err := s.StartInjectorCheck(context.Background(), "A"); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(InjectorCheckDuration)
	n := len(p.requests)
	if _, err := s.Next(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(p.requests[n], []byte{18, 172, 0, 0, 190}) || p.mask != 0 {
		t.Fatal(p.requests[n], p.mask)
	}
	events := s.DrainInjectorActions()
	if len(events) != 2 || events[1].Operation != "timeout" {
		t.Fatal(events)
	}
}
func TestInjectorLostACKNeverReusesTransport(t *testing.T) {
	s, p, _ := testSession()
	p.loseACK = true
	if err := s.StartInjectorCheck(context.Background(), "A"); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
	n := len(p.requests)
	if _, err := s.Next(context.Background()); err == nil {
		t.Fatal("reused failed stream")
	}
	if err := s.Close(); !errors.Is(err, ErrRestorationUnverified) {
		t.Fatal(err)
	}
	if len(p.requests) != n || p.mask != 1 || p.closed != 1 {
		t.Fatal("unsafe retry", p.mask, p.closed)
	}
	events := s.DrainInjectorActions()
	if len(events) != 2 || events[1].Result != "unverified" || events[1].WriteAttempted {
		t.Fatal(events)
	}
}
func TestInjectorMismatchRollsBackInOrder(t *testing.T) {
	s, p, _ := testSession()
	p.mismatch = true
	if err := s.StartInjectorCheck(context.Background(), "E"); err == nil {
		t.Fatal("accepted wrong readback")
	}
	events := s.DrainInjectorActions()
	if p.mask != 0 || !s.streamUsable || len(events) != 2 || events[0].Operation != "start" || events[0].Result != "unverified" || events[1].Operation != "rollback" || events[1].Result != "verified" {
		t.Fatal(p.mask, events)
	}
}
func TestInjectorRejectsWithoutActuation(t *testing.T) {
	for _, kind := range []string{"unsupported", "unknown", "unavailable", "petrol", "foreign", "cancelled"} {
		t.Run(kind, func(t *testing.T) {
			s, p, _ := testSession()
			channel := "A"
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch kind {
			case "unsupported":
				s.controlSupported = false
			case "unknown":
				channel = "X"
			case "unavailable":
				channel = "D"
			case "petrol":
				p.gas = false
			case "foreign":
				p.mask = 4
			case "cancelled":
				cancel()
			}
			if err := s.StartInjectorCheck(ctx, channel); err == nil {
				t.Fatal("accepted invalid check")
			}
			for _, b := range p.requests {
				if b[0] == 18 {
					t.Fatal("actuated on rejected start")
				}
			}
		})
	}
}
func TestInjectorCancellationAfterWriteRestores(t *testing.T) {
	s, p, _ := testSession()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.afterWrite = cancel
	if err := s.StartInjectorCheck(ctx, "A"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	events := s.DrainInjectorActions()
	if p.mask != 0 || len(events) != 2 || events[1].Operation != "cancelled" || events[1].Result != "verified" {
		t.Fatal(p.mask, events)
	}
}
func TestConnectFailureClosesOwnedTransport(t *testing.T) {
	p := &injectorPeer{}
	if _, err := Connect(p); err == nil || p.closed != 1 {
		t.Fatal(err, p.closed)
	}
}
