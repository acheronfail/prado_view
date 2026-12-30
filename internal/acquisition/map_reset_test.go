package acquisition

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestMapResetOwnerLoadsAndRestoresOriginalBackup(t *testing.T) {
	s, p := strategySession()
	ctx := context.Background()
	before, e := s.InspectConfiguration(ctx, "before.ml8")
	if e != nil {
		t.Fatal(e)
	}
	edit := config.StrategyEdit{ResetMap: true}
	target, e := config.EditStrategy(before.Data, edit)
	if e != nil {
		t.Fatal(e)
	}
	var saved []byte
	after, e := s.RestoreStrategy(ctx, before.Data, target, edit, func(back config.Readback, event telemetry.ECUAction) (string, error) {
		if len(p.writes) > 0 || event.Operation != "reset_map" || event.Result != "prepared" {
			t.Fatal("invalid prepared backup")
		}
		saved = bytes.Clone(back.Data)
		return "original.ml8", nil
	})
	if e != nil {
		t.Fatal(e)
	}
	backupComparison, backupErr := config.CompareConfigurations(saved, before.Data)
	if backupErr != nil || len(backupComparison.Differences) > 0 {
		t.Fatal("original backup changed", backupErr)
	}
	cmp, e := config.CompareConfigurations(after.Data, target)
	if e != nil || len(cmp.Differences) > 0 {
		t.Fatal("load mismatch", e, cmp)
	}
	if p.finalizations != 1 {
		t.Fatal("missing finalisation")
	}
	events := s.DrainInjectorActions()
	if len(events) != 1 || events[0].Result != "verified" {
		t.Fatal(events)
	}
	if _, e = telemetry.RecordingAction(actionJSON(t, events[0])); e != nil {
		t.Fatal(e)
	}
	restored, e := s.RestoreConfiguration(ctx, after.Data, saved, func(config.Readback, telemetry.ECUAction) (string, error) { return "before-return.ml8", nil })
	if e != nil {
		t.Fatal("original backup restore", e)
	}
	cmp, e = config.CompareConfigurations(restored.Data, before.Data)
	if e != nil || len(cmp.Differences) > 0 {
		t.Fatal("baseline did not return", e, cmp)
	}
	if p.injectors != [2]byte{22, 22} || p.cylinders != 5 {
		t.Fatal("engine or injector identity changed")
	}
}
func TestMapResetOwnerRejectsRacesAndUncertainResults(t *testing.T) {
	for _, kind := range []string{"map-race", "injector-race", "flag-race", "bad-ack", "unrelated-corruption", "cancel-last-write"} {
		t.Run(kind, func(t *testing.T) {
			s, p := strategySession()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			before, e := s.InspectConfiguration(ctx, "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			edit := config.StrategyEdit{ResetMap: true}
			target, e := config.EditStrategy(before.Data, edit)
			if e != nil {
				t.Fatal(e)
			}
			p.badACK = kind == "bad-ack"
			p.corrupt = kind == "unrelated-corruption"
			if kind == "cancel-last-write" {
				p.cancel = cancel
			}
			_, e = s.RestoreStrategy(ctx, before.Data, target, edit, func(config.Readback, telemetry.ECUAction) (string, error) {
				switch kind {
				case "map-race":
					p.data[config.Query{Record: 84, Row: 0, Column: -1, Vector: true}][0]++
				case "injector-race":
					p.injectors[0] = 42
				case "flag-race":
					p.data[config.Query{Record: 192, Row: -1, Column: -1, Vector: true}][0] = 4
				}
				return "before.ml8", nil
			})
			if kind == "cancel-last-write" {
				if e != nil || ctx.Err() == nil || p.finalizations != 1 {
					t.Fatal("cancel skipped finalisation/readback", e)
				}
				return
			}
			if e == nil {
				t.Fatal("invalid strategy load accepted")
			}
			if kind == "map-race" || kind == "injector-race" || kind == "flag-race" {
				if len(p.writes) > 0 || !s.streamUsable {
					t.Fatal("raced preflight wrote or broke stream", e)
				}
			} else {
				var fatal *FatalError
				if !errors.As(e, &fatal) || s.streamUsable {
					t.Fatal("uncertain strategy load left connection usable", e)
				}
			}
		})
	}
}
