package acquisition

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"testing"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

func calibrationSettingsSession() (*Session, *strategyRestorePeer) {
	s, p := strategySession()
	for q, data := range map[config.Query][]byte{
		{Record: 121, Row: -1, Column: -1}:               {0, 10},
		{Record: 134, Row: -1, Column: -1}:               {0, 0},
		{Record: 150, Row: -1, Column: -1}:               {32, 3},
		{Record: 144, Row: -1, Column: -1}:               {67},
		{Record: 145, Row: -1, Column: -1, Vector: true}: {78, 0, 37, 0},
		{Record: 147, Row: -1, Column: -1}:               {39, 0},
		{Record: 151, Row: -1, Column: -1, Vector: true}: {1, 5, 2},
	} {
		p.data[q] = data
	}
	for row := 0; row < 8; row++ {
		data := make([]byte, 4)
		binary.LittleEndian.PutUint16(data, uint16(977+row*39))
		binary.LittleEndian.PutUint16(data[2:], uint16(1100+row*41))
		p.data[config.Query{Record: 143, Row: row, Column: -1, Vector: true}] = data
	}
	return s, p
}
func TestCalibrationSettingsOwnerBackupLoadReturnAndFailures(t *testing.T) {
	for _, kind := range []string{"complete", "clock-race", "sensor-race", "unselected-column-race", "bad-ack", "corruption"} {
		t.Run(kind, func(t *testing.T) {
			s, p := calibrationSettingsSession()
			ctx := context.Background()
			before, e := s.InspectConfiguration(ctx, "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			target, e := config.EditCalibrationSettings(before.Data, config.CalibrationSettingsChanges{"rpm": 2500, "temperature": 46, "tolerance": .24, "delta_k": 2, "checks": 7, "ok_checks": 3, "default_gas_ms": 3.25})
			if e != nil {
				t.Fatal(e)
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
				case "sensor-race":
					p.data[config.Query{Record: 134, Row: -1, Column: -1}][0] = 32
				case "unselected-column-race":
					p.data[config.Query{Record: 143, Row: 7, Column: -1, Vector: true}][2]++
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
