package acquisition

import (
	"github.com/acheronfail/prado_view/internal/config"

	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"errors"
	"testing"
)

type levelFindPeer struct {
	*rangeCapturePeer
	mode                string
	cleared             bool
	clearBeforeFinalize bool
	cancel              context.CancelFunc
}

func (p *levelFindPeer) Write(b []byte) (int, error) {
	if b[0] == 0x12 && b[1] == 18 {
		p.cleared = true
		p.clearBeforeFinalize = p.finalizations == 0
		if p.mode == "reject-clear" {
			p.reject = true
		}
	}
	n, e := p.rangeCapturePeer.Write(b)
	if b[0] == 0x12 && b[1] == 30 && p.cancel != nil {
		p.cancel()
	}
	if p.mode == "changed-after-load" && p.finalizations > 0 && !p.cleared {
		p.references = []byte{31, 210}
	}
	if p.cleared && p.mode == "corrupt-clear" {
		p.references = []byte{1, 0}
	}
	if p.cleared && p.mode == "corrupt-settings" {
		p.points[0]++
	}
	return n, e
}
func TestLevelFindRestoreVerifiesThenClearsReferences(t *testing.T) {
	for _, noop := range []bool{false, true} {
		t.Run(map[bool]string{false: "new-thresholds", true: "matching-thresholds"}[noop], func(t *testing.T) {
			s, base := rangeSession()
			p := &levelFindPeer{rangeCapturePeer: base}
			s.client.Transport = p
			if noop {
				p.points = []byte{66, 102, 138, 174}
			}
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			refs := config.LevelRange{Empty: 30, Full: 210}
			target, e := config.EditLevelSensor(before.Data, config.LevelSensorEdit{Range: &refs})
			if e != nil {
				t.Fatal(e)
			}
			backed := false
			after, e := s.RestoreLevelRange(context.Background(), before.Data, target, refs, func(back config.Readback, event telemetry.ECUAction) (string, error) {
				if len(p.writes) > 0 || event.Operation != "calibrate_level" || event.Writes[len(event.Writes)-1].Record != 18 {
					t.Fatal("invalid prepared sequence", event)
				}
				if e := s.checkLevelRange(back, refs); e != nil {
					t.Fatal(e)
				}
				found := false
				for _, r := range event.Parameters {
					if r.Record == 0 && r.Vector && r.Hex != "" {
						found = true
					}
				}
				if !found {
					t.Fatal("serial missing from reference backup")
				}
				backed = true
				return "before.ml8", nil
			})
			if e != nil {
				t.Fatal(e)
			}
			if !backed || !p.cleared || p.clearBeforeFinalize || !bytes.Equal(p.references, []byte{0, 0}) {
				t.Fatal("clear order", p.writes)
			}
			if e = s.checkLevelRange(after, config.LevelRange{}); e != nil {
				t.Fatal(e)
			}
			if e = unchangedConfiguration(target, after.Data); e != nil {
				t.Fatal(e)
			}
			events := s.DrainInjectorActions()
			if len(events) != 1 || events[0].Result != "verified" || events[0].Operation != "calibrate_level" {
				t.Fatal(events)
			}
			if _, e = telemetry.RecordingAction(actionJSON(t, events[0])); e != nil {
				t.Fatal(e)
			}
		})
	}
}
func TestLevelFindRejectsRacesAndUncertainClear(t *testing.T) {
	for _, kind := range []string{"backup-race", "mixed-target", "changed-after-load", "reject-clear", "corrupt-clear", "corrupt-settings"} {
		t.Run(kind, func(t *testing.T) {
			s, base := rangeSession()
			p := &levelFindPeer{rangeCapturePeer: base, mode: kind}
			s.client.Transport = p
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			refs := config.LevelRange{Empty: 30, Full: 210}
			target, e := config.EditLevelSensor(before.Data, config.LevelSensorEdit{Range: &refs})
			if e != nil {
				t.Fatal(e)
			}
			if kind == "mixed-target" {
				target = restoreFile(t, target, "Accensione-Cambio", "RitardoMinimoCambio", "31")
			}
			_, e = s.RestoreLevelRange(context.Background(), before.Data, target, refs, func(config.Readback, telemetry.ECUAction) (string, error) {
				if kind == "backup-race" {
					p.references[0]++
				}
				return "before.ml8", nil
			})
			if e == nil {
				t.Fatal("invalid calibration accepted")
			}
			if kind == "backup-race" || kind == "mixed-target" {
				if len(p.writes) > 0 {
					t.Fatal("write before validated references", p.writes)
				}
			} else {
				var fatal *FatalError
				if !errors.As(e, &fatal) || s.streamUsable {
					t.Fatal("uncertain load left connection usable", e)
				}
			}
			if kind == "changed-after-load" && p.cleared {
				t.Fatal("cleared changed references")
			}
			for _, event := range s.DrainInjectorActions() {
				if event.Result == "verified" {
					t.Fatal("failure reported success")
				}
			}
		})
	}
}

func TestLevelFindFinishesAfterAcknowledgedWritesDespiteCancellation(t *testing.T) {
	s, base := rangeSession()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p := &levelFindPeer{rangeCapturePeer: base, cancel: cancel}
	s.client.Transport = p
	before, e := s.InspectConfiguration(ctx, "before.ml8")
	if e != nil {
		t.Fatal(e)
	}
	refs := config.LevelRange{Empty: 30, Full: 210}
	target, e := config.EditLevelSensor(before.Data, config.LevelSensorEdit{Range: &refs})
	if e != nil {
		t.Fatal(e)
	}
	after, e := s.RestoreLevelRange(ctx, before.Data, target, refs, func(config.Readback, telemetry.ECUAction) (string, error) { return "before.ml8", nil })
	if e != nil || ctx.Err() == nil || !p.cleared {
		t.Fatal("final acknowledged write did not finish", e)
	}
	if e = s.checkLevelRange(after, config.LevelRange{}); e != nil {
		t.Fatal(e)
	}
}
