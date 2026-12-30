package acquisition

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

func manualCorrectionsSession() (*Session, *strategyRestorePeer) {
	s, p := strategySession()
	p.data[config.Query{Record: 121, Row: -1, Column: -1}] = []byte{0, 10}
	for row := 0; row < 4; row++ {
		p.data[config.Query{Record: 149, Row: row, Column: -1, Vector: true}] = []byte{0, 0, 7, 249}
	}
	for row := 0; row < 13; row++ {
		p.data[config.Query{Record: 84, Row: row, Column: -1, Vector: true}] = bytes.Repeat([]byte{254}, 12)
	}
	return s, p
}
func TestManualCorrectionsOwnerBackupLoadReturnAndFailures(t *testing.T) {
	for _, kind := range []string{"complete", "levels", "clock-race", "hidden-row-race", "opaque-slot-race", "bad-ack", "corruption"} {
		t.Run(kind, func(t *testing.T) {
			s, p := manualCorrectionsSession()
			ctx := context.Background()
			before, e := s.InspectConfiguration(ctx, "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			plus, minus := 5, -5
			up, e := config.EditManualCorrections(before.Data, config.ManualCorrectionEdit{Step: &plus})
			if e != nil {
				t.Fatal(e)
			}
			target, e := config.EditManualCorrections(up, config.ManualCorrectionEdit{Step: &minus})
			if e != nil {
				t.Fatal(e)
			}
			if kind == "levels" {
				target = up
			}
			p.badACK = kind == "bad-ack"
			p.corrupt = kind == "corruption"
			var backup []byte
			after, e := s.RestoreConfiguration(ctx, before.Data, target, func(back config.Readback, event telemetry.ECUAction) (string, error) {
				if len(p.writes) > 0 || event.Result != "prepared" {
					t.Fatal("write before backup")
				}
				backup = bytes.Clone(back.Data)
				switch kind {
				case "clock-race":
					p.data[config.Query{Record: 121, Row: -1, Column: -1}][0]++
				case "hidden-row-race":
					p.data[config.Query{Record: 84, Row: 12, Column: -1, Vector: true}][11]--
				case "opaque-slot-race":
					p.data[config.Query{Record: 149, Row: 3, Column: -1, Vector: true}][3]++
				}
				return "original.ml8", nil
			})
			if kind != "complete" && kind != "levels" {
				if e == nil {
					t.Fatal("invalid transaction accepted")
				}
				if kind == "bad-ack" || kind == "corruption" {
					var fatal *FatalError
					if !errors.As(e, &fatal) || s.streamUsable {
						t.Fatal("uncertain transport retained", e)
					}
				} else if len(p.writes) > 0 || !s.streamUsable {
					t.Fatal("race wrote or invalidated stream", e)
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			cmp, e := config.CompareConfigurations(after.Data, target)
			if e != nil || len(cmp.Differences) > 0 {
				t.Fatal("load mismatch", cmp, e)
			}
			returned, e := s.RestoreConfiguration(ctx, after.Data, backup, func(config.Readback, telemetry.ECUAction) (string, error) { return "return.ml8", nil })
			if e != nil {
				t.Fatal(e)
			}
			cmp, e = config.CompareConfigurations(returned.Data, before.Data)
			if e != nil || len(cmp.Differences) > 0 {
				t.Fatal("original not restored", cmp, e)
			}
		})
	}
}
