package acquisition

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestCorrectionMapOwnerBackupReturnAndFailures(t *testing.T) {
	for _, kind := range []string{"complete", "backup-failure", "map-race", "axis-race", "clock-race", "bad-ack", "corruption"} {
		t.Run(kind, func(t *testing.T) {
			s, p := manualCorrectionsSession()
			for row := 0; row < 12; row++ {
				p.data[config.Query{Record: 235, Row: row, Column: -1, Vector: true}] = []byte{128, 129, 255, 0, 1, 127}
			}
			ctx := context.Background()
			before, e := s.InspectConfiguration(ctx, "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			target, e := config.EditCorrectionMap(before.Data, config.CorrectionMapValues{"0:0": -50, "5:3": 17, "11:5": 50})
			if e != nil {
				t.Fatal(e)
			}
			p.badACK = kind == "bad-ack"
			p.corrupt = kind == "corruption"
			var backup []byte
			after, e := s.RestoreConfiguration(ctx, before.Data, target, func(back config.Readback, event telemetry.ECUAction) (string, error) {
				if len(p.writes) > 0 || event.Result != "prepared" {
					t.Fatal("write before durable original backup")
				}
				backup = bytes.Clone(back.Data)
				switch kind {
				case "backup-failure":
					return "", errors.New("disk unavailable")
				case "map-race":
					p.data[config.Query{Record: 235, Row: 9, Column: -1, Vector: true}][4]++
				case "axis-race":
					p.data[config.Query{Record: 61, Row: -1, Column: -1, Vector: true}][0]++
				case "clock-race":
					p.data[config.Query{Record: 121, Row: -1, Column: -1}][0]++
				}
				return "original.ml8", nil
			})
			if kind != "complete" {
				if e == nil {
					t.Fatal("invalid transaction accepted")
				}
				if kind == "bad-ack" || kind == "corruption" {
					var fatal *FatalError
					if !errors.As(e, &fatal) || s.streamUsable {
						t.Fatal("uncertain stream retained", e)
					}
				} else if len(p.writes) > 0 || !s.streamUsable {
					t.Fatal("preflight failure wrote or invalidated transport", e)
				}
				backupComparison, backupError := config.CompareConfigurations(backup, before.Data)
				if backupError != nil || len(backupComparison.Differences) > 0 {
					t.Fatal("original backup lost", backupComparison, backupError)
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			cmp, e := config.CompareConfigurations(after.Data, target)
			if e != nil || len(cmp.Differences) > 0 {
				t.Fatal("target differs", cmp, e)
			}
			returned, e := s.RestoreConfiguration(ctx, after.Data, backup, func(config.Readback, telemetry.ECUAction) (string, error) { return "return.ml8", nil })
			if e != nil {
				t.Fatal(e)
			}
			cmp, e = config.CompareConfigurations(returned.Data, before.Data)
			if e != nil || len(cmp.Differences) > 0 {
				t.Fatal("original signed custom map not restored", cmp, e)
			}
		})
	}
}
