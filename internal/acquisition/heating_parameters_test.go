package acquisition

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"errors"
	"testing"
)

type heatingParametersPeer struct {
	*strategyRestorePeer
	corrupt bool
}

func (p *heatingParametersPeer) Write(b []byte) (int, error) {
	n, e := p.strategyRestorePeer.Write(b)
	if p.corrupt && b[0] == 1 && b[1] == 0x12 {
		p.data[config.Query{Record: 219, Row: -1, Column: -1, Vector: true}][4]++
	}
	return n, e
}
func TestHeatingParametersOwnerBackupCapabilitiesAndVerification(t *testing.T) {
	for _, kind := range []string{"complete", "capability-race", "pulse-race", "bad-ack", "corrupt"} {
		t.Run(kind, func(t *testing.T) {
			s, base := changeoverSession()
			base.injectors = [2]byte{22, 22}
			cap := make([]byte, 30)
			cap[6] = 1
			q := func(r uint16) config.Query { return config.Query{Record: r, Row: -1, Column: -1, Vector: true} }
			p := &heatingParametersPeer{strategyRestorePeer: &strategyRestorePeer{changeoverPeer: base, data: map[config.Query][]byte{q(194): cap, q(192): {0, 0, 0, 0}, q(219): {120, 5, 22, 0, 11, 0, 12, 0, 13, 0, 14, 0}, q(231): {231, 247, 246, 245}}, badACK: kind == "bad-ack"}, corrupt: kind == "corrupt"}
			s.client.Transport = p
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			enabled := true
			temp, peak, period := 25, 1600, 23
			edit := config.HeatingEdit{Enabled: &enabled, Temperature: &temp, Peak: &peak, Period: &period}
			target, e := config.EditHeatingSettings(before.Data, edit)
			if e != nil {
				t.Fatal(e)
			}
			backed := false
			result, e := s.RestoreHeating(context.Background(), before.Data, target, edit, func(b config.Readback, a telemetry.ECUAction) (string, error) {
				if len(base.writes) > 0 {
					t.Fatal("write before backup")
				}
				diff, err := config.CompareConfigurations(b.Data, before.Data)
				if err != nil || len(diff.Differences) > 0 {
					t.Fatal("wrong backup", err)
				}
				backed = true
				if kind == "capability-race" {
					cap[6] = 0
				}
				if kind == "pulse-race" {
					p.data[q(219)][0]++
				}
				return "heating-before.ml8", nil
			})
			if !backed {
				t.Fatal("missing backup", e)
			}
			if kind == "capability-race" || kind == "pulse-race" {
				if e == nil || len(base.writes) > 0 {
					t.Fatal("wrote after race", kind, e)
				}
				return
			}
			if kind != "complete" {
				var fatal *FatalError
				if e == nil || !errors.As(e, &fatal) || s.streamUsable {
					t.Fatal("failure accepted", kind, e)
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			if !bytes.Equal(p.data[q(219)][4:], []byte{11, 0, 12, 0, 13, 0, 14, 0}) || !bytes.Equal(p.data[q(231)][1:], []byte{247, 246, 245}) {
				t.Fatal("unrelated heating siblings changed")
			}
			cmp, e := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
			if e != nil || len(cmp.Differences) > 0 {
				t.Fatal("verified readback", e, cmp)
			}
			restored, e := s.RestoreConfiguration(context.Background(), result.Data, before.Data, func(config.Readback, telemetry.ECUAction) (string, error) { return "heating-after.ml8", nil })
			if e != nil {
				t.Fatal(e)
			}
			cmp, e = config.CompareRestoreConfigurations(restored.Data, before.Data, restored.Reads)
			if e != nil || len(cmp.Differences) > 0 {
				t.Fatal("original settings", e, cmp)
			}
		})
	}
}
