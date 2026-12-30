package acquisition

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestCustomPressureCalibrationOwnerBackupReadbackAndFailures(t *testing.T) {
	for _, kind := range []string{"complete", "race", "bad-ack", "corrupt"} {
		t.Run(kind, func(t *testing.T) {
			s, base := changeoverSession()
			q := config.Query{Record: 120, Row: -1, Column: -1, Vector: true}
			original := []byte{100, 0, 244, 1, 100, 0, 244, 1, 35, 0, 58, 3}
			p := &pressurePresetPeer{strategyRestorePeer: &strategyRestorePeer{changeoverPeer: base, data: map[config.Query][]byte{q: bytes.Clone(original)}, badACK: kind == "bad-ack"}, corrupt: kind == "corrupt"}
			s.client.Transport = p
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			offset, slope, mapOffset, mapSlope := -110, 701, -91, 501
			target, e := config.EditPressureSensorSettings(before.Data, config.PressureSensorEdit{Offset: &offset, Slope: &slope, MAPOffset: &mapOffset, MAPSlope: &mapSlope})
			if e != nil {
				t.Fatal(e)
			}
			backed := false
			result, e := s.RestoreConfiguration(context.Background(), before.Data, target, func(b config.Readback, a telemetry.ECUAction) (string, error) {
				if len(base.writes) != 0 {
					t.Fatal("write before backup")
				}
				diff, err := config.CompareConfigurations(b.Data, before.Data)
				if err != nil || len(diff.Differences) > 0 {
					t.Fatal("wrong original backup", err)
				}
				backed = true
				if kind == "race" {
					p.data[q][8]++
				}
				return "pressure-custom-before.ml8", nil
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
					t.Fatal("failure accepted", e)
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			if !bytes.Equal(p.data[q][:4], original[:4]) || base.sensor != 0 {
				t.Fatal("internal MAP/temperature changed")
			}
			for _, w := range base.writes {
				if w[1] != 120 && w[1] != 30 {
					t.Fatal("unrelated write", w)
				}
			}
			cmp, e := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
			if e != nil || len(cmp.Differences) > 0 {
				t.Fatal("readback", e, cmp)
			}
			restored, e := s.RestoreConfiguration(context.Background(), result.Data, before.Data, func(config.Readback, telemetry.ECUAction) (string, error) { return "pressure-custom-after.ml8", nil })
			if e != nil {
				t.Fatal("restore original", e)
			}
			cmp, e = config.CompareRestoreConfigurations(restored.Data, before.Data, restored.Reads)
			if e != nil || len(cmp.Differences) > 0 || !bytes.Equal(p.data[q], original) {
				t.Fatal("original differs", e, cmp)
			}
		})
	}
}
