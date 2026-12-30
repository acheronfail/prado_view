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

type mapRestorePeer struct {
	*changeoverPeer
	flags    []byte
	pressure []byte
	mismatch bool
}

func (p *mapRestorePeer) Write(frame []byte) (int, error) {
	var payload []byte
	switch {
	case (frame[0] == 8 || frame[0] == 40) && frame[1] == 3:
		payload = bytes.Clone(p.flags)
	case (frame[0] == 8 || frame[0] == 40) && frame[1] == 120:
		payload = bytes.Clone(p.pressure)
		if p.mismatch && p.finalizations > 0 {
			payload[0] ^= 1
		}
	case frame[0] == 0x34 && frame[1] == 3:
		p.flags = bytes.Clone(frame[2:6])
		p.writes = append(p.writes, bytes.Clone(frame))
		payload = []byte{}
	default:
		return p.changeoverPeer.Write(frame)
	}
	reply := append([]byte{83, byte(len(payload))}, payload...)
	p.rx.Write(append(reply, protocol.Sum(reply)))
	return len(frame), nil
}
func TestMAPRestoreOwnerBackupRacesAndFullReadback(t *testing.T) {
	for _, kind := range []string{"complete", "calibration-backup-race", "unrelated-calibration-readback-mismatch"} {
		t.Run(kind, func(t *testing.T) {
			s, p := changeoverSession()
			peer := &mapRestorePeer{changeoverPeer: p, flags: []byte{128, 36, 137, 0}, pressure: []byte{100, 0, 244, 1, 100, 0, 244, 1, 35, 0, 58, 3}, mismatch: kind == "unrelated-calibration-readback-mismatch"}
			s.client.Transport = peer
			before, err := s.InspectConfiguration(context.Background(), "before.ml8")
			if err != nil {
				t.Fatal(err)
			}
			target, err := config.EditMAPPresence(before.Data, false)
			if err != nil {
				t.Fatal(err)
			}
			cmp, ce := config.CompareRestoreConfigurations(before.Data, target, before.Reads)
			if ce != nil || !cmp.CanRestore {
				t.Fatalf("MAP preflight: %+v, %v", cmp, ce)
			}
			saved := false
			result, err := s.RestoreConfiguration(context.Background(), before.Data, target, func(backup config.Readback, action telemetry.ECUAction) (string, error) {
				if len(p.writes) != 0 {
					t.Fatal("wrote before backup")
				}
				cmp, err := config.CompareConfigurations(backup.Data, before.Data)
				if err != nil || len(cmp.Differences) != 0 {
					t.Fatal("incorrect MAP backup", err)
				}
				saved = true
				if kind == "calibration-backup-race" {
					peer.pressure[10] ^= 1
				}
				return "map-backup.ml8", nil
			})
			if !saved {
				t.Fatal("MAP backup missing", err)
			}
			switch kind {
			case "complete":
				if err != nil {
					t.Fatal(err)
				}
				doc, _ := config.OpenDocument(result.Data)
				setting, err := config.ReadMAPPresence(doc, result.Reads)
				if err != nil || setting.Present {
					t.Fatal("MAP mode not verified", err)
				}
				if len(p.writes) != 2 || p.writes[0][1] != 3 || p.writes[1][1] != 30 {
					t.Fatal("unexpected MAP write sequence", p.writes)
				}
			case "calibration-backup-race":
				if err == nil || len(p.writes) != 0 || p.finalizations != 0 {
					t.Fatal("MAP write after sensor calibration race", err, p.writes)
				}
			default:
				var fatal *FatalError
				if err == nil || !errors.As(err, &fatal) || s.streamUsable {
					t.Fatal("unrelated calibration readback mismatch accepted", err)
				}
			}
		})
	}
}
