package acquisition

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"testing"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

type cylinderTransitionPeer struct {
	*changeoverPeer
	vector  []byte
	corrupt bool
}

func (p *cylinderTransitionPeer) Write(frame []byte) (int, error) {
	var payload []byte
	switch {
	case (frame[0] == 8 || frame[0] == 40) && frame[1] == 226:
		payload = bytes.Clone(p.vector)
		if p.corrupt && p.finalizations > 0 {
			payload[4] ^= 1
		}
	case frame[0] == 0x37 && frame[1] == 226:
		if len(frame) != 12 || frame[2] != 9 {
			panic("unexpected transition vector write")
		}
		p.vector = bytes.Clone(frame[3:11])
		p.writes = append(p.writes, bytes.Clone(frame))
	default:
		return p.changeoverPeer.Write(frame)
	}
	reply := append([]byte{83, byte(len(payload))}, payload...)
	p.rx.Write(append(reply, protocol.Sum(reply)))
	return len(frame), nil
}
func TestCylinderTransitionOwnerBackupResetAndReadback(t *testing.T) {
	for _, corrupt := range []bool{false, true} {
		t.Run(map[bool]string{false: "complete", true: "corrupt-readback"}[corrupt], func(t *testing.T) {
			s, base := changeoverSession()
			vector := make([]byte, 8)
			for i, n := range []uint16{1, 4321, 7, 1234} {
				binary.LittleEndian.PutUint16(vector[2*i:], n)
			}
			peer := &cylinderTransitionPeer{changeoverPeer: base, vector: vector, corrupt: corrupt}
			s.client.Transport = peer
			before, err := s.InspectConfiguration(context.Background(), "before.ml8")
			if err != nil {
				t.Fatal(err)
			}
			doc, err := config.OpenDocument(before.Data)
			if err != nil {
				t.Fatal(err)
			}
			setup, err := config.ReadChangeoverSetup(doc, before.Reads)
			if err != nil {
				t.Fatal(err)
			}
			count := 3
			target, err := config.EditChangeoverSetup(before.Data, config.ChangeoverEdit{Speed: setup.Speed, Delay: setup.Delay, TransitionInjections: &count})
			if err != nil {
				t.Fatal(err)
			}
			backed := false
			result, err := s.RestoreConfiguration(context.Background(), before.Data, target, func(backup config.Readback, action telemetry.ECUAction) (string, error) {
				if len(base.writes) != 0 {
					t.Fatal("write before backup")
				}
				cmp, err := config.CompareConfigurations(backup.Data, before.Data)
				if err != nil || len(cmp.Differences) != 0 {
					t.Fatal("incorrect original backup", err)
				}
				backed = true
				return "transition-backup.ml8", nil
			})
			if !backed {
				t.Fatal("no backup", err)
			}
			if corrupt {
				var fatal *FatalError
				if !errors.As(err, &fatal) || s.streamUsable {
					t.Fatal("bad readback accepted", err)
				}
				return
			}
			if err != nil || len(base.writes) != 2 || base.writes[0][1] != 226 || base.writes[1][1] != 30 {
				t.Fatal("vector/date order", err, base.writes)
			}
			for i, n := range []uint16{0, 4321, 3, 1234} {
				if binary.LittleEndian.Uint16(peer.vector[2*i:]) != n {
					t.Fatal("incorrect dependent reset or sibling", i)
				}
			}
			cmp, err := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
			if err != nil || len(cmp.Differences) != 0 {
				t.Fatal("complete readback", err)
			}
		})
	}
}
