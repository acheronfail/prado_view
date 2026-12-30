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

type overlapPeer struct {
	*changeoverPeer
	value   byte
	corrupt bool
}

func (p *overlapPeer) Write(b []byte) (int, error) {
	if (b[0] == 8 || b[0] == 40) && b[1] == 109 {
		v := p.value
		if p.corrupt && p.finalizations > 0 {
			v ^= 1
		}
		reply := []byte{83, 1, v}
		p.rx.Write(append(reply, protocol.Sum(reply)))
		return len(b), nil
	}
	if b[0] == 0x11 && b[1] == 109 {
		if len(b) != 4 {
			panic("unexpected overlap write")
		}
		p.value = b[2]
		p.writes = append(p.writes, bytes.Clone(b))
		reply := []byte{83, 0}
		p.rx.Write(append(reply, protocol.Sum(reply)))
		return len(b), nil
	}
	return p.changeoverPeer.Write(b)
}
func TestChangeoverOverlapOwnerBackupRaceAndReadback(t *testing.T) {
	for _, kind := range []string{"complete", "race", "corrupt"} {
		t.Run(kind, func(t *testing.T) {
			s, base := changeoverSession()
			p := &overlapPeer{changeoverPeer: base, value: 7, corrupt: kind == "corrupt"}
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
			if e != nil {
				t.Fatal(e)
			}
			n := 420
			target, e := config.EditChangeoverSetup(before.Data, config.ChangeoverEdit{Speed: setup.Speed, Delay: setup.Delay, OverlapMilliseconds: &n})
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
					p.value++
				}
				return "overlap-before.ml8", nil
			})
			if !backed {
				t.Fatal("no backup", e)
			}
			if kind == "race" {
				if e == nil || len(base.writes) != 0 {
					t.Fatal("stale overlap allowed writes", e)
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
			if e != nil || p.value != 21 || len(base.writes) != 2 || base.writes[0][1] != 109 || base.writes[1][1] != 30 {
				t.Fatal("overlap/date order", e, base.writes)
			}
			cmp, e := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
			if e != nil || len(cmp.Differences) != 0 {
				t.Fatal("complete readback", e)
			}
		})
	}
}
