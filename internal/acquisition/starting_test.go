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

type startingPeer struct {
	*changeoverPeer
	allowed   byte
	badPrimer bool
}

func (p *startingPeer) Write(b []byte) (int, error) {
	var payload []byte
	switch {
	case b[0] == 8 && b[1] == 213:
		payload = []byte{p.allowed}
	case b[0] == 8 && b[1] == 110:
		payload = []byte{75}
		if p.badPrimer && p.finalizations > 0 {
			payload[0] ^= 1
		}
	case b[0] == 40 && b[1] == 194:
		payload = make([]byte, 30)
		payload[8] = 1
	case b[0] == 0x11 && b[1] == 213:
		if len(b) != 4 {
			panic("emergency allowance scalar shape")
		}
		p.allowed = b[2]
		p.writes = append(p.writes, bytes.Clone(b))
	default:
		return p.changeoverPeer.Write(b)
	}
	reply := append([]byte{83, byte(len(payload))}, payload...)
	p.rx.Write(append(reply, protocol.Sum(reply)))
	return len(b), nil
}
func TestStartingOwnerBackupRaceAndUntouchedReadback(t *testing.T) {
	for _, kind := range []string{"complete", "race", "corrupt"} {
		t.Run(kind, func(t *testing.T) {
			s, base := changeoverSession()
			p := &startingPeer{changeoverPeer: base, allowed: 255, badPrimer: kind == "corrupt"}
			s.client.Transport = p
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			doc, e := config.OpenDocument(before.Data)
			if e != nil {
				t.Fatal(e)
			}
			settings, e := config.ReadChangeoverSetup(doc, before.Reads)
			if e != nil {
				t.Fatal(e)
			}
			count := 24
			target, e := config.EditChangeoverSetup(before.Data, config.ChangeoverEdit{Speed: 0, Delay: settings.Delay, EmergencyStarts: &count})
			if e != nil {
				t.Fatal(e)
			}
			backed := false
			result, e := s.RestoreConfiguration(context.Background(), before.Data, target, func(backup config.Readback, _ telemetry.ECUAction) (string, error) {
				if len(p.writes) != 0 {
					t.Fatal("starting write before backup")
				}
				cmp, e := config.CompareConfigurations(backup.Data, before.Data)
				if e != nil || len(cmp.Differences) != 0 {
					t.Fatal("incorrect starting backup", e)
				}
				backed = true
				if kind == "race" {
					p.allowed = 254
				}
				return "starting-before.ml8", nil
			})
			if !backed {
				t.Fatal("missing starting backup", e)
			}
			if kind == "race" {
				if e == nil || len(p.writes) != 0 {
					t.Fatal("stale allowance allowed writes", e)
				}
				return
			}
			if kind == "corrupt" {
				var fatal *FatalError
				if !errors.As(e, &fatal) || s.streamUsable {
					t.Fatal("corrupt unused priming setting accepted", e)
				}
				return
			}
			if e != nil || p.settings.Speed != 0 || p.allowed != 24 || p.settings.Delay != settings.Delay {
				t.Fatal("starting settings", e, p.settings, p.allowed)
			}
			for _, w := range p.writes {
				if w[1] != 16 && w[1] != 213 && w[1] != 30 {
					t.Fatal("unexpected starting write", w)
				}
			}
			cmp, e := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
			if e != nil || len(cmp.Differences) != 0 {
				t.Fatal("complete starting readback", e, cmp)
			}
		})
	}
}
