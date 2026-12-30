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

type valvePeer struct {
	*mapRestorePeer
	caps   []byte
	badACK bool
}

func (p *valvePeer) Write(frame []byte) (int, error) {
	var payload []byte
	if (frame[0] == 8 || frame[0] == 40) && frame[1] == 194 {
		payload = bytes.Clone(p.caps)
	} else if p.badACK && frame[0] == 0x34 && frame[1] == 3 {
		p.writes = append(p.writes, bytes.Clone(frame))
		payload = []byte{1}
	} else {
		return p.mapRestorePeer.Write(frame)
	}
	reply := append([]byte{83, byte(len(payload))}, payload...)
	p.rx.Write(append(reply, protocol.Sum(reply)))
	return len(frame), nil
}
func TestValveOwnerBackupCapabilityRaceACKAndSiblingReadback(t *testing.T) {
	for _, kind := range []string{"complete", "capability-race", "bad-ack", "corrupt-sibling"} {
		t.Run(kind, func(t *testing.T) {
			s, base := changeoverSession()
			caps := make([]byte, 30)
			caps[16] = 4
			p := &valvePeer{mapRestorePeer: &mapRestorePeer{changeoverPeer: base, flags: []byte{128, 36, 137, 0}, pressure: []byte{100, 0, 244, 1, 100, 0, 244, 1, 35, 0, 58, 3}, mismatch: kind == "corrupt-sibling"}, caps: caps, badACK: kind == "bad-ack"}
			s.client.Transport = p
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			target, e := config.EditValvePreactivation(before.Data, false)
			if e != nil {
				t.Fatal(e)
			}
			backed := false
			result, e := s.RestoreConfiguration(context.Background(), before.Data, target, func(backup config.Readback, _ telemetry.ECUAction) (string, error) {
				if len(p.writes) != 0 {
					t.Fatal("write before backup")
				}
				cmp, e := config.CompareConfigurations(backup.Data, before.Data)
				if e != nil || len(cmp.Differences) != 0 {
					t.Fatal("incorrect backup", e)
				}
				backed = true
				if kind == "capability-race" {
					p.caps[16] = 0
				}
				return "valve-before.ml8", nil
			})
			if !backed {
				t.Fatal("missing backup", e)
			}
			if kind == "capability-race" {
				if e == nil || len(p.writes) != 0 {
					t.Fatal("capability race allowed write", e)
				}
				return
			}
			if kind != "complete" {
				var fatal *FatalError
				if !errors.As(e, &fatal) || s.streamUsable {
					t.Fatal("failed transaction kept stream usable", e)
				}
				return
			}
			if e != nil || !bytes.Equal(p.flags, []byte{0, 36, 137, 0}) {
				t.Fatal("valve restore", e, p.flags)
			}
			cmp, e := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
			if e != nil || len(cmp.Differences) != 0 {
				t.Fatal("full readback", e)
			}
		})
	}
}
