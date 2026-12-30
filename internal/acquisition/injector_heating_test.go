package acquisition

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

type heatingPeer struct {
	*changeoverPeer
	flags, pulses, threshold []byte
	badPulse                 bool
}

func (p *heatingPeer) Write(b []byte) (int, error) {
	var payload []byte
	switch {
	case b[0] == 40 && b[1] == 192:
		payload = bytes.Clone(p.flags)
	case b[0] == 40 && b[1] == 219:
		payload = bytes.Clone(p.pulses)
		if p.badPulse && p.finalizations > 0 {
			payload[10] ^= 1
		}
	case b[0] == 40 && b[1] == 231:
		payload = bytes.Clone(p.threshold)
	case b[0] == 40 && b[1] == 194:
		payload = make([]byte, 30)
		payload[6] = 1
	case b[0] == 0x34 && b[1] == 192:
		if len(b) != 7 {
			panic("heating flags shape")
		}
		p.flags = bytes.Clone(b[2:6])
		p.writes = append(p.writes, bytes.Clone(b))
	default:
		return p.changeoverPeer.Write(b)
	}
	reply := append([]byte{83, byte(len(payload))}, payload...)
	p.rx.Write(append(reply, protocol.Sum(reply)))
	return len(b), nil
}
func TestHeatingOwnerBackupRaceAndUntouchedReadback(t *testing.T) {
	for _, kind := range []string{"complete", "race", "corrupt"} {
		t.Run(kind, func(t *testing.T) {
			s, base := changeoverSession()
			p := &heatingPeer{changeoverPeer: base, flags: []byte{0, 0x30, 0xab, 0xcd}, pulses: []byte{120, 5, 22, 0, 11, 0, 12, 0, 13, 0, 14, 0}, threshold: []byte{231, 247, 246, 245}, badPulse: kind == "corrupt"}
			s.client.Transport = p
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			target, e := config.EditInjectorHeating(before.Data, true)
			if e != nil {
				t.Fatal(e)
			}
			backed := false
			result, e := s.RestoreConfiguration(context.Background(), before.Data, target, func(backup config.Readback, _ telemetry.ECUAction) (string, error) {
				if len(p.writes) != 0 {
					t.Fatal("heating write before backup")
				}
				cmp, e := config.CompareConfigurations(backup.Data, before.Data)
				if e != nil || len(cmp.Differences) != 0 {
					t.Fatal("incorrect heating backup", e)
				}
				backed = true
				if kind == "race" {
					p.flags[3] ^= 1
				}
				return "heating-before.ml8", nil
			})
			if !backed {
				t.Fatal("missing heating backup", e)
			}
			if kind == "race" {
				if e == nil || len(p.writes) != 0 {
					t.Fatal("stale Flag4 allowed writes", e)
				}
				return
			}
			if kind == "corrupt" {
				var fatal *FatalError
				if !errors.As(e, &fatal) || s.streamUsable {
					t.Fatal("corrupt untouched pulse setting accepted", e)
				}
				return
			}
			if e != nil || !bytes.Equal(p.flags, []byte{64, 0x30, 0xab, 0xcd}) || !bytes.Equal(p.pulses, []byte{120, 5, 22, 0, 11, 0, 12, 0, 13, 0, 14, 0}) || !bytes.Equal(p.threshold, []byte{231, 247, 246, 245}) {
				t.Fatal("heating settings", e, p.flags, p.pulses)
			}
			for _, w := range p.writes {
				if w[1] != 192 && w[1] != 30 {
					t.Fatal("unexpected heating write", w)
				}
			}
			cmp, e := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
			if e != nil || len(cmp.Differences) != 0 {
				t.Fatal("complete heating readback", e, cmp)
			}
		})
	}
}
