package acquisition

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

func TestMinimumGasFallbackOwnerBackupReturnAndFailureCases(t *testing.T) {
	for _, kind := range []string{"complete", "capability-race", "sibling-race", "bad-ack", "corruption"} {
		t.Run(kind, func(t *testing.T) {
			s, p := strategySession()
			caps := make([]byte, 30)
			caps[8] = 2
			p.data[config.Query{Record: 194, Row: -1, Column: -1, Vector: true}] = caps
			p.data[config.Query{Record: 192, Row: -1, Column: -1, Vector: true}] = []byte{0x4f, 0x30, 0xab, 0xcd}
			ctx := context.Background()
			before, e := s.InspectConfiguration(ctx, "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			on := true
			target, e := config.EditPetrolOperation(before.Data, config.PetrolOperationEdit{MinimumGas: &on})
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
				if kind == "capability-race" {
					caps[8] &^= 2
				}
				if kind == "sibling-race" {
					p.data[config.Query{Record: 192, Row: -1, Column: -1, Vector: true}][2] ^= 1
				}
				return "original.ml8", nil
			})
			if kind != "complete" {
				if e == nil {
					t.Fatal("invalid transaction accepted")
				}
				if kind == "capability-race" || kind == "sibling-race" {
					if len(p.writes) > 0 || !s.streamUsable {
						t.Fatal("preflight race wrote or invalidated stream", e)
					}
				} else {
					var fatal *FatalError
					if !errors.As(e, &fatal) || s.streamUsable {
						t.Fatal("uncertain result retained stream", e)
					}
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			raw := p.data[config.Query{Record: 192, Row: -1, Column: -1, Vector: true}]
			if !bytes.Equal(raw, []byte{0x4f, 0xb0, 0xab, 0xcd}) {
				t.Fatal("sibling flag changed", raw)
			}
			returned, e := s.RestoreConfiguration(ctx, after.Data, backup, func(config.Readback, telemetry.ECUAction) (string, error) { return "return.ml8", nil })
			if e != nil {
				t.Fatal(e)
			}
			cmp, e := config.CompareConfigurations(returned.Data, before.Data)
			if e != nil || len(cmp.Differences) > 0 {
				t.Fatal("original did not return", cmp, e)
			}
		})
	}
}
