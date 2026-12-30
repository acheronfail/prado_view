package acquisition

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"errors"
	"testing"
)

type startStopPeer struct {
	*changeoverPeer
	flags   []byte
	corrupt bool
}

func (p *startStopPeer) Write(b []byte) (int, error) {
	var payload []byte
	switch {
	case (b[0] == 8 || b[0] == 40) && b[1] == 192:
		payload = bytes.Clone(p.flags)
		if p.corrupt && p.finalizations > 0 {
			payload[1] ^= 16
		}
	case (b[0] == 8 || b[0] == 40) && b[1] == 194:
		payload = make([]byte, 30)
		payload[7] = 64
	case b[0] == 0x34 && b[1] == 192:
		if len(b) != 7 {
			panic("unexpected192 vector write")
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
func TestStartStopOwnerPreservesNeighboursAndVerifiesReadback(t *testing.T) {
	for _, kind := range []string{"complete", "race", "corrupt"} {
		t.Run(kind, func(t *testing.T) {
			s, base := changeoverSession()
			p := &startStopPeer{changeoverPeer: base, flags: []byte{3, 0, 0x34, 0x12}, corrupt: kind == "corrupt"}
			s.client.Transport = p
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			doc, e := config.OpenDocument(before.Data)
			if e != nil {
				t.Fatal(e)
			}
			setup, e := config.ReadChangeoverSetup(doc, before.Reads)
			if e != nil || setup.StartStop == nil || setup.StartStop.Enabled {
				t.Fatal("native control missing", e)
			}
			enabled := true
			target, e := config.EditChangeoverSetup(before.Data, config.ChangeoverEdit{Speed: setup.Speed, Delay: setup.Delay, StartStop: &enabled})
			if e != nil {
				t.Fatal(e)
			}
			backed := false
			result, e := s.RestoreConfiguration(context.Background(), before.Data, target, func(backup config.Readback, _ telemetry.ECUAction) (string, error) {
				if len(base.writes) != 0 {
					t.Fatal("write before backup")
				}
				cmp, e := config.CompareConfigurations(backup.Data, before.Data)
				if e != nil || len(cmp.Differences) != 0 {
					t.Fatal("incorrect backup", e)
				}
				backed = true
				if kind == "race" {
					p.flags[3] ^= 1
				}
				return "start-stop-before.ml8", nil
			})
			if !backed {
				t.Fatal("no backup", e)
			}
			if kind == "race" {
				if e == nil || len(base.writes) != 0 {
					t.Fatal("stale flags allowed writes", e)
				}
				return
			}
			if kind == "corrupt" {
				var fatal *FatalError
				if !errors.As(e, &fatal) || s.streamUsable {
					t.Fatal("bad readback accepted", e)
				}
				return
			}
			if e != nil || !bytes.Equal(p.flags, []byte{3, 16, 0x34, 0x12}) || len(base.writes) != 2 || base.writes[0][1] != 192 || base.writes[1][1] != 30 {
				t.Fatal("flags/date order or neighbours", e, base.writes)
			}
			cmp, e := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
			if e != nil || len(cmp.Differences) != 0 {
				t.Fatal("complete readback", e)
			}
		})
	}
}
