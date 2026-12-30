package acquisition

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestGasTemperatureChangeoverOwnerBackupReturnAndFailures(t *testing.T) {
	for _, kind := range []string{"complete", "backup-failure", "axis-race", "threshold-race", "bad-ack", "corruption"} {
		t.Run(kind, func(t *testing.T) {
			s, p := manualCorrectionsSession()
			ctx := context.Background()
			for q, data := range map[config.Query][]byte{{Record: 134, Row: -1, Column: -1}: {0, 0}, {Record: 117, Row: -1, Column: -1}: {195}, {Record: 81, Row: -1, Column: -1, Vector: true}: {247, 12, 195, 155}, {Record: 92, Row: -1, Column: -1, Vector: true}: {0, 38, 50, 67, 88, 100, 113, 127, 141, 255}, {Record: 47, Row: -1, Column: -1, Vector: true}: {231, 224, 215, 206, 195, 182, 169, 155, 141}} {
				p.data[q] = data
			}
			before, e := s.InspectConfiguration(ctx, "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			enabled := true
			threshold := 21
			target, e := config.EditGasTemperatureChangeover(before.Data, &enabled, &threshold)
			if e != nil {
				t.Fatal(e)
			}
			p.badACK = kind == "bad-ack"
			p.corrupt = kind == "corruption"
			var backup []byte
			after, e := s.RestoreConfiguration(ctx, before.Data, target, func(back config.Readback, event telemetry.ECUAction) (string, error) {
				if len(p.writes) > 0 || event.Result != "prepared" {
					t.Fatal("write before original backup")
				}
				backup = bytes.Clone(back.Data)
				switch kind {
				case "backup-failure":
					return "", errors.New("disk unavailable")
				case "axis-race":
					p.data[config.Query{Record: 92, Row: -1, Column: -1, Vector: true}][4]++
				case "threshold-race":
					p.data[config.Query{Record: 81, Row: -1, Column: -1, Vector: true}][3]++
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
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			cmp, e := config.CompareConfigurations(after.Data, target)
			if e != nil || len(cmp.Differences) > 0 {
				t.Fatal("readback differs", cmp, e)
			}
			returned, e := s.RestoreConfiguration(ctx, after.Data, backup, func(config.Readback, telemetry.ECUAction) (string, error) { return "return.ml8", nil })
			if e != nil {
				t.Fatal(e)
			}
			cmp, e = config.CompareConfigurations(returned.Data, before.Data)
			if e != nil || len(cmp.Differences) > 0 {
				t.Fatal("original configuration not restored", cmp, e)
			}
		})
	}
}
