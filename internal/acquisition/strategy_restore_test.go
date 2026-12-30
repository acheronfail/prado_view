package acquisition

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"testing"
)

type strategyRestorePeer struct {
	*changeoverPeer
	data            map[config.Query][]byte
	badACK, corrupt bool
	cancel          context.CancelFunc
}

func (p *strategyRestorePeer) Write(b []byte) (int, error) {
	q := config.Query{Record: uint16(b[1]), Row: -1, Column: -1}
	payload, handled := []byte(nil), false
	if b[0] == 8 || b[0] == 40 || b[0] == 0x29 {
		q.Vector = b[0] != 8
		if b[0] == 0x29 {
			q.Row = int(b[2])
		}
		if raw, ok := p.data[q]; ok {
			payload = bytes.Clone(raw)
			handled = true
			if p.corrupt && p.finalizations > 0 && q.Record == 61 {
				payload[0]++
			}
		}
	} else if b[0] >= 0x10 && b[0] <= 0x17 || b[0] >= 0x30 && b[0] <= 0x37 {
		q.Vector = b[0] >= 0x30
		start := 2
		if b[0]&7 == 7 {
			start = 3
		}
		value := bytes.Clone(b[start : len(b)-1])
		if q.Record == 84 || q.Record == 113 || q.Record == 143 || q.Record == 149 || q.Record == 235 {
			q.Row = int(value[0])
			value = value[1:]
		}
		if _, ok := p.data[q]; ok {
			p.data[q] = value
			p.writes = append(p.writes, bytes.Clone(b))
			handled = true
		}
	}
	if !handled {
		n, e := p.changeoverPeer.Write(b)
		if b[1] == 30 && b[0] == 0x12 && p.cancel != nil {
			p.cancel()
		}
		return n, e
	}
	status := byte(83)
	if p.badACK && (b[0] >= 0x30 && b[0] <= 0x37 || q.Record == 188 && b[0] >= 0x10 && b[0] <= 0x17) {
		status = 202
		payload = []byte{16}
	}
	reply := append([]byte{status, byte(len(payload))}, payload...)
	p.rx.Write(append(reply, protocol.Sum(reply)))
	return len(b), nil
}
func strategySession() (*Session, *strategyRestorePeer) {
	s, base := changeoverSession()
	base.cylinders = 5
	base.injectors = [2]byte{22, 22}
	p := &strategyRestorePeer{changeoverPeer: base, data: map[config.Query][]byte{{Record: 3, Row: -1, Column: -1, Vector: true}: {0x80, 0x24, 0x89, 0}, {Record: 192, Row: -1, Column: -1, Vector: true}: {0, 0, 0, 0}, {Record: 188, Row: -1, Column: -1}: {129}}}
	times := []uint16{781, 977, 1172, 1367, 1758, 2344, 3125, 3906, 4687, 5469, 6250, 7031}
	for _, record := range []uint16{55, 61} {
		raw := make([]byte, 24)
		for i := 0; i < 12; i++ {
			n := uint16((i + 1) * 500)
			if record == 55 {
				n = times[i]
			}
			binary.LittleEndian.PutUint16(raw[i*2:], n)
		}
		p.data[config.Query{Record: record, Row: -1, Column: -1, Vector: true}] = raw
	}
	for row := 0; row < 13; row++ {
		raw := make([]byte, 12)
		for col := range raw {
			raw[col] = byte(110 + row + col)
		}
		p.data[config.Query{Record: 84, Row: row, Column: -1, Vector: true}] = raw
	}
	s.client.Transport = p
	return s, p
}
func TestStrategyOwnerLoadsAndRestoresCustomMapBackup(t *testing.T) {
	s, p := strategySession()
	ctx := context.Background()
	before, e := s.InspectConfiguration(ctx, "before.ml8")
	if e != nil {
		t.Fatal(e)
	}
	choice := 2
	turbo := true
	edit := config.StrategyEdit{Choice: &choice, Turbo: &turbo}
	target, e := config.EditStrategy(before.Data, edit)
	if e != nil {
		t.Fatal(e)
	}
	var saved []byte
	after, e := s.RestoreStrategy(ctx, before.Data, target, edit, func(back config.Readback, event telemetry.ECUAction) (string, error) {
		if len(p.writes) > 0 || event.Operation != "change_strategy" || event.Result != "prepared" {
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
func TestStrategyOwnerRejectsRacesAndUncertainResults(t *testing.T) {
	for _, kind := range []string{"map-race", "injector-race", "flag-race", "bad-ack", "unrelated-corruption", "cancel-last-write"} {
		t.Run(kind, func(t *testing.T) {
			s, p := strategySession()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			before, e := s.InspectConfiguration(ctx, "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			choice := 2
			edit := config.StrategyEdit{Choice: &choice}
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
