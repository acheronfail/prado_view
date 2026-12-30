package acquisition

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"errors"
	"testing"
)

type pressurePresetPeer struct {
	*strategyRestorePeer
	corrupt bool
}

func (p *pressurePresetPeer) Write(b []byte) (int, error) {
	n, e := p.strategyRestorePeer.Write(b)
	if p.corrupt && b[0] == 1 && b[1] == 0x12 {
		p.data[config.Query{Record: 120, Row: -1, Column: -1, Vector: true}][0] ^= 1
	}
	return n, e
}
func TestPressureSensorOwnerBackupDependenciesAndFailures(t *testing.T) {
	for _, kind := range []string{"complete", "race", "bad-ack", "corrupt"} {
		t.Run(kind, func(t *testing.T) {
			s, base := changeoverSession()
			pre := uint16(88)
			base.sensor = 2
			base.preInjection = &pre
			base.bankCorrections = []byte{250, 251, 252, 253, 254, 255, 0, 1, 2, 3, 4, 5}
			q := config.Query{Record: 120, Row: -1, Column: -1, Vector: true}
			p := &pressurePresetPeer{strategyRestorePeer: &strategyRestorePeer{changeoverPeer: base, data: map[config.Query][]byte{q: {100, 0, 244, 1, 123, 0, 55, 2, 35, 0, 58, 3}, {Record: 3, Row: -1, Column: -1, Vector: true}: {128, 36, 137, 0}}, badACK: kind == "bad-ack"}, corrupt: kind == "corrupt"}
			// The pressure preset also migrates the reducer sensor. Supply its
			// complete temperature dependencies, as required by the live planner.
			for query, data := range map[config.Query][]byte{
				{Record: 117, Row: -1, Column: -1}:              {195},
				{Record: 81, Row: -1, Column: -1, Vector: true}: {247, 12, 195, 155},
				{Record: 92, Row: -1, Column: -1, Vector: true}: {0, 38, 50, 67, 88, 100, 113, 127, 141, 255},
				{Record: 47, Row: -1, Column: -1, Vector: true}: {231, 224, 215, 206, 195, 182, 169, 155, 141},
			} {
				p.data[query] = data
			}
			s.client.Transport = p
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			target, e := config.EditPressureSensor(before.Data, 0)
			if e != nil {
				t.Fatal(e)
			}
			backed := false
			result, e := s.RestoreConfiguration(context.Background(), before.Data, target, func(b config.Readback, a telemetry.ECUAction) (string, error) {
				if len(base.writes) != 0 {
					t.Fatal("write before backup")
				}
				backed = true
				diff, err := config.CompareConfigurations(b.Data, before.Data)
				if err != nil || len(diff.Differences) != 0 {
					t.Fatal("wrong backup", err)
				}
				if kind == "race" {
					p.data[q][8]++
				}
				return "pressure-before.ml8", nil
			})
			if !backed {
				t.Fatal("backup missing", e)
			}
			if kind == "race" {
				if e == nil || len(base.writes) > 0 {
					t.Fatal("wrote after calibration race", e)
				}
				return
			}
			if kind != "complete" {
				var fatal *FatalError
				if e == nil || !errors.As(e, &fatal) || s.streamUsable {
					t.Fatal("failed transaction accepted", kind, e)
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			if pre != 141 || base.sensor != 0 || !bytes.Equal(base.bankCorrections, []byte{250, 251, 252, 253, 254, 255, 0, 1, 2, 3, 4, 5}) {
				t.Fatal("coupled temperature dependency or bank data", pre, base.sensor, base.bankCorrections)
			}
			cmp, e := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
			if e != nil {
				t.Fatal(e)
			}
			for _, d := range cmp.Differences {
				if !d.Unavailable {
					t.Fatal("available readback mismatch", d)
				}
			}
			restored, e := s.RestoreConfiguration(context.Background(), result.Data, before.Data, func(config.Readback, telemetry.ECUAction) (string, error) { return "pressure-after.ml8", nil })
			if e != nil {
				t.Fatal("return original", e)
			}
			cmp, e = config.CompareRestoreConfigurations(restored.Data, before.Data, restored.Reads)
			if e != nil || pre != 88 {
				t.Fatal("original dependency not restored", e, pre)
			}
			for _, d := range cmp.Differences {
				if !d.Unavailable {
					t.Fatal("original setting not restored", d)
				}
			}
		})
	}
}
