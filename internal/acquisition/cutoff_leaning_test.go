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

type cutoffCorrectionPeer struct {
	*changeoverPeer
	correction, count byte
	corrupt           bool
}

func (p *cutoffCorrectionPeer) Write(frame []byte) (int, error) {
	var payload []byte
	switch {
	case (frame[0] == 8 || frame[0] == 40) && (frame[1] == 136 || frame[1] == 137):
		value := p.correction
		if frame[1] == 137 {
			value = p.count
		}
		if p.corrupt && p.finalizations > 0 && frame[1] == 136 {
			value ^= 1
		}
		payload = []byte{value}
	case frame[0] == 0x11 && (frame[1] == 136 || frame[1] == 137):
		if len(frame) != 4 {
			panic("unexpected cut-off scalar write")
		}
		if frame[1] == 136 {
			p.correction = frame[2]
		} else {
			p.count = frame[2]
		}
		p.writes = append(p.writes, bytes.Clone(frame))
	default:
		return p.changeoverPeer.Write(frame)
	}
	reply := append([]byte{83, byte(len(payload))}, payload...)
	p.rx.Write(append(reply, protocol.Sum(reply)))
	return len(frame), nil
}
func TestCutoffCorrectionOwnerBackupSequenceAndReadback(t *testing.T) {
	for _, corrupt := range []bool{false, true} {
		t.Run(map[bool]string{false: "complete", true: "corrupt-readback"}[corrupt], func(t *testing.T) {
			s, base := changeoverSession()
			peer := &cutoffCorrectionPeer{changeoverPeer: base, correction: 100, corrupt: corrupt}
			s.client.Transport = peer
			before, err := s.InspectConfiguration(context.Background(), "before.ml8")
			if err != nil {
				t.Fatal(err)
			}
			correction, count := -7, 3
			target, err := config.EditTransientSetup(before.Data, config.TransientEdit{CutoffCorrection: &correction, CutoffCorrectionInjections: &count})
			if err != nil {
				t.Fatal(err)
			}
			backed := false
			result, err := s.RestoreConfiguration(context.Background(), before.Data, target, func(backup config.Readback, action telemetry.ECUAction) (string, error) {
				if len(base.writes) != 0 {
					t.Fatal("write before complete baseline backup")
				}
				comparison, err := config.CompareConfigurations(backup.Data, before.Data)
				if err != nil || len(comparison.Differences) != 0 {
					t.Fatal("incorrect baseline backup", err)
				}
				backed = true
				return "cutoff-backup.ml8", nil
			})
			if !backed {
				t.Fatal("no backup")
			}
			if corrupt {
				var fatal *FatalError
				if !errors.As(err, &fatal) || s.streamUsable {
					t.Fatal("corrupt full readback accepted", err)
				}
				return
			}
			if err != nil || len(base.writes) != 3 || base.writes[0][1] != 136 || base.writes[0][2] != 93 || base.writes[1][1] != 137 || base.writes[1][2] != 3 || base.writes[2][1] != 30 {
				t.Fatal("scalar order/offset/date", err, base.writes)
			}
			cmp, err := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
			if err != nil || len(cmp.Differences) != 0 {
				t.Fatal("full readback mismatch", err)
			}
		})
	}
}
