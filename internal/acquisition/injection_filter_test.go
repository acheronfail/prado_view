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

func injectionFilterSession() (*Session, *strategyRestorePeer) {
	s, p := strategySession()
	for r := 0; r < 12; r++ {
		data := make([]byte, 12)
		for c := range data {
			data[c] = byte(r*12 + c)
		}
		p.data[config.Query{Record: 113, Row: r, Column: -1, Vector: true}] = data
	}
	for _, record := range []uint16{114, 115, 152} {
		count, width := 12, 2
		if record == 115 {
			width = 1
		}
		if record == 152 {
			count = 8
		}
		data := make([]byte, count*width)
		for i := 0; i < count; i++ {
			if width == 1 {
				data[i] = byte(i * 7)
			} else {
				binary.LittleEndian.PutUint16(data[i*2:], uint16(500+i*200))
			}
		}
		p.data[config.Query{Record: record, Row: -1, Column: -1, Vector: true}] = data
	}
	p.data[config.Query{Record: 121, Row: -1, Column: -1}] = []byte{0, 10}
	return s, p
}
func TestInjectionFilterOwnerBackupLoadAndReturn(t *testing.T) {
	s, p := injectionFilterSession()
	ctx := context.Background()
	before, e := s.InspectConfiguration(ctx, "before.ml8")
	if e != nil {
		t.Fatal(e)
	}
	target, e := config.EditInjectionFilter(before.Data, config.InjectionFilterChanges{"cell:0:0": 12.4, "cell:11:11": 51, "time:2": .901, "release:5": 77, "maximum_ms": 12.34})
	if e != nil {
		t.Fatal(e)
	}
	var backup []byte
	after, e := s.RestoreConfiguration(ctx, before.Data, target, func(back config.Readback, event telemetry.ECUAction) (string, error) {
		if len(p.writes) > 0 || event.Result != "prepared" {
			t.Fatal("write preceded backup")
		}
		backup = bytes.Clone(back.Data)
		return "original.ml8", nil
	})
	if e != nil {
		t.Fatal(e)
	}
	cmp, e := config.CompareConfigurations(after.Data, target)
	if e != nil || len(cmp.Differences) > 0 {
		t.Fatal("load mismatch", cmp, e)
	}
	if p.finalizations != 1 {
		t.Fatal("missing native finalization")
	}
	returned, e := s.RestoreConfiguration(ctx, after.Data, backup, func(config.Readback, telemetry.ECUAction) (string, error) { return "return-backup.ml8", nil })
	if e != nil {
		t.Fatal(e)
	}
	cmp, e = config.CompareConfigurations(returned.Data, before.Data)
	if e != nil || len(cmp.Differences) > 0 {
		t.Fatal("original did not return", cmp, e)
	}
}
func TestInjectionFilterOwnerRejectsRacesAndUncertainResults(t *testing.T) {
	for _, kind := range []string{"clock-race", "untouched-cell-race", "bad-ack", "unrelated-corruption"} {
		t.Run(kind, func(t *testing.T) {
			s, p := injectionFilterSession()
			ctx := context.Background()
			before, e := s.InspectConfiguration(ctx, "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			target, e := config.EditInjectionFilter(before.Data, config.InjectionFilterChanges{"cell:0:0": 12.4, "maximum_ms": 12.34})
			if e != nil {
				t.Fatal(e)
			}
			p.badACK = kind == "bad-ack"
			p.corrupt = kind == "unrelated-corruption"
			_, e = s.RestoreConfiguration(ctx, before.Data, target, func(config.Readback, telemetry.ECUAction) (string, error) {
				switch kind {
				case "clock-race":
					p.data[config.Query{Record: 121, Row: -1, Column: -1}][0]++
				case "untouched-cell-race":
					p.data[config.Query{Record: 113, Row: 11, Column: -1, Vector: true}][11]++
				}
				return "original.ml8", nil
			})
			if e == nil {
				t.Fatal("invalid transaction accepted")
			}
			if kind == "clock-race" || kind == "untouched-cell-race" {
				if len(p.writes) > 0 || !s.streamUsable {
					t.Fatal("race wrote or invalidated stream", e)
				}
			} else {
				var fatal *FatalError
				if !errors.As(e, &fatal) || s.streamUsable {
					t.Fatal("uncertain transaction remained usable", e)
				}
			}
		})
	}
}
