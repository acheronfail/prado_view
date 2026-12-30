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

type bankCorrectionPeer struct {
	*changeoverPeer
	corrupt bool
}

func (p *bankCorrectionPeer) Write(b []byte) (int, error) {
	if p.corrupt && p.finalizations > 0 && (b[0] == 8 || b[0] == 40) && b[1] == 158 {
		payload := bytes.Clone(p.bankCorrections)
		payload[11] ^= 1
		reply := append([]byte{83, 12}, payload...)
		p.rx.Write(append(reply, protocol.Sum(reply)))
		return len(b), nil
	}
	return p.changeoverPeer.Write(b)
}
func TestBankCorrectionOwnerBackupRaceAndReadback(t *testing.T) {
	for _, kind := range []string{"complete", "race", "corrupt"} {
		t.Run(kind, func(t *testing.T) {
			s, base := changeoverSession()
			base.bankCorrections = []byte{250, 251, 252, 253, 254, 255, 0, 1, 2, 3, 4, 5}
			p := &bankCorrectionPeer{changeoverPeer: base, corrupt: kind == "corrupt"}
			s.client.Transport = p
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			target, e := config.EditBankCorrection(before.Data, -3)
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
					t.Fatal("original backup differs", e)
				}
				backed = true
				if kind == "race" {
					base.bankCorrections[0] ^= 1
				}
				return "bank-before.ml8", nil
			})
			if !backed {
				t.Fatal("no backup", e)
			}
			if kind == "race" {
				if e == nil || len(base.writes) != 0 {
					t.Fatal("stale bank allowed writes", e)
				}
				return
			}
			if kind == "corrupt" {
				var fatal *FatalError
				if !errors.As(e, &fatal) || s.streamUsable {
					t.Fatal("bad bank readback accepted", e)
				}
				return
			}
			if e != nil || !bytes.Equal(base.bankCorrections, bytes.Repeat([]byte{253}, 12)) || len(base.writes) != 2 || base.writes[0][1] != 158 || base.writes[1][1] != 30 {
				t.Fatal("signed bank/date sequence", e, base.writes)
			}
			cmp, e := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
			if e != nil || len(cmp.Differences) != 0 {
				t.Fatal("complete readback", e)
			}
		})
	}
}
