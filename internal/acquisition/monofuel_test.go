package acquisition

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"errors"
	"testing"
)

func monofuelSession() (*Session, *strategyRestorePeer) {
	s, p := strategySession()
	for q, raw := range map[config.Query][]byte{
		{Record: 110, Row: -1, Column: -1}:               {25},
		{Record: 104, Row: -1, Column: -1, Vector: true}: {141, 88},
		{Record: 105, Row: -1, Column: -1, Vector: true}: {4, 0, 8, 0, 148, 4, 80, 18},
		{Record: 48, Row: -1, Column: -1}:                {196, 9},
		{Record: 98, Row: -1, Column: -1}:                {161, 7},
		{Record: 108, Row: -1, Column: -1}:               {4},
		{Record: 121, Row: -1, Column: -1}:               {0, 10},
	} {
		p.data[q] = raw
	}
	return s, p
}

func TestMonofuelOwnerBackupLoadAndReturn(t *testing.T) {
	s, p := monofuelSession()
	ctx := context.Background()
	before, e := s.InspectConfiguration(ctx, "before.ml8")
	if e != nil {
		t.Fatal(e)
	}
	on := true
	target, e := config.EditChangeoverSetup(before.Data, config.ChangeoverEdit{Speed: 1600, Delay: 30, Monofuel: &on, MonofuelParameters: config.MonofuelChanges{"priming_seconds": 1.2, "minimum_temperature": 0, "maximum_temperature": 80, "minimum_injections": 7, "maximum_injections": 12, "minimum_injection_ms": 4.25, "maximum_injection_ms": 15.5, "filter_rpm": 2800, "filter_time_ms": 6.25, "filter_seconds": 6}})
	if e != nil {
		t.Fatal(e)
	}
	var saved []byte
	after, e := s.RestoreConfiguration(ctx, before.Data, target, func(back config.Readback, event telemetry.ECUAction) (string, error) {
		if len(p.writes) > 0 || event.Result != "prepared" {
			t.Fatal("write before prepared backup")
		}
		saved = bytes.Clone(back.Data)
		return "original.ml8", nil
	})
	if e != nil {
		t.Fatal(e)
	}
	cmp, e := config.CompareConfigurations(after.Data, target)
	if e != nil || len(cmp.Differences) > 0 {
		t.Fatal("load mismatch", cmp, e)
	}
	for _, b := range p.writes {
		if b[1] == 78 || b[1] == 16 {
			t.Fatal("unexpected counter or speed mutation")
		}
	}
	if p.finalizations != 1 {
		t.Fatal("missing finalization")
	}
	restored, e := s.RestoreConfiguration(ctx, after.Data, saved, func(config.Readback, telemetry.ECUAction) (string, error) { return "before-return.ml8", nil })
	if e != nil {
		t.Fatal(e)
	}
	cmp, e = config.CompareConfigurations(restored.Data, before.Data)
	if e != nil || len(cmp.Differences) > 0 {
		t.Fatal("original did not return", cmp, e)
	}
}

func TestMonofuelOwnerRejectsRacesAndUncertainResults(t *testing.T) {
	for _, kind := range []string{"clock-race", "sibling-race", "bad-ack", "unrelated-corruption"} {
		t.Run(kind, func(t *testing.T) {
			s, p := monofuelSession()
			ctx := context.Background()
			before, e := s.InspectConfiguration(ctx, "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			on := true
			target, e := config.EditChangeoverSetup(before.Data, config.ChangeoverEdit{Speed: 1600, Delay: 30, Monofuel: &on, MonofuelParameters: config.MonofuelChanges{"priming_seconds": 1.2}})
			if e != nil {
				t.Fatal(e)
			}
			p.badACK = kind == "bad-ack"
			p.corrupt = kind == "unrelated-corruption"
			_, e = s.RestoreConfiguration(ctx, before.Data, target, func(config.Readback, telemetry.ECUAction) (string, error) {
				switch kind {
				case "clock-race":
					p.data[config.Query{Record: 121, Row: -1, Column: -1}][0]++
				case "sibling-race":
					p.data[config.Query{Record: 104, Row: -1, Column: -1, Vector: true}][1]++
				}
				return "before.ml8", nil
			})
			if e == nil {
				t.Fatal("invalid transaction accepted")
			}
			if kind == "clock-race" || kind == "sibling-race" {
				if len(p.writes) > 0 || !s.streamUsable {
					t.Fatal("preflight race wrote or invalidated connection", e)
				}
			} else {
				var fatal *FatalError
				if !errors.As(e, &fatal) || s.streamUsable {
					t.Fatal("uncertain transaction left stream usable", e)
				}
			}
		})
	}
}
