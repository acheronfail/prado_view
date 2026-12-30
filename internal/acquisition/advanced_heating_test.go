package acquisition

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

type advancedHeatingPeer struct {
	*strategyRestorePeer
	words                    map[int][]byte
	failWord, corruptSibling bool
}

func (p *advancedHeatingPeer) Write(b []byte) (int, error) {
	var payload []byte
	status := byte(83)
	if len(b) > 3 && b[1] == 241 && (b[0] == 9 || b[0] == 0x13) {
		if b[0] == 9 {
			payload = bytes.Clone(p.words[int(b[2])])
		} else {
			p.writes = append(p.writes, bytes.Clone(b))
			if p.failWord {
				status = 202
				payload = []byte{16}
			} else {
				p.words[int(b[2])] = bytes.Clone(b[3:5])
			}
		}
	} else {
		n, e := p.strategyRestorePeer.Write(b)
		if p.corruptSibling && b[0] == 1 && b[1] == 0x12 {
			p.data[config.Query{Record: 219, Row: -1, Column: -1, Vector: true}][4]++
		}
		return n, e
	}
	reply := append([]byte{status, byte(len(payload))}, payload...)
	p.rx.Write(append(reply, protocol.Sum(reply)))
	return len(b), nil
}
func TestAdvancedHeatingOwnerBackupRacesFailuresAndOriginalReturn(t *testing.T) {
	for _, kind := range []string{"complete", "capability-race", "limit-race", "bad-ack", "corrupt-sibling"} {
		t.Run(kind, func(t *testing.T) {
			s, base := changeoverSession()
			base.injectors = [2]byte{22, 22}
			caps := make([]byte, 30)
			caps[6] = 1
			caps[10] = 2
			q := func(r uint16) config.Query { return config.Query{Record: r, Row: -1, Column: -1, Vector: true} }
			data := map[config.Query][]byte{q(194): caps, q(192): {64, 0, 0, 0}, q(74): {232, 3, 244, 1}, q(219): {120, 5, 22, 0, 11, 0, 12, 0, 13, 0, 14, 0}, q(231): {231, 247, 246, 245}}
			words := map[int][]byte{0: {232, 3}, 1: {88, 27}, 3: {136, 19}, 4: {232, 3}, 11: {141, 0}}
			p := &advancedHeatingPeer{strategyRestorePeer: &strategyRestorePeer{changeoverPeer: base, data: data}, words: words, failWord: kind == "bad-ack", corruptSibling: kind == "corrupt-sibling"}
			s.client.Transport = p
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			edit := config.HeatingEdit{Advanced: map[string]float64{"peak_microseconds": 1200, "hold_milliseconds": 8.1, "petrol_minimum_milliseconds": 6.1, "pressure_maximum_bar": 1.2, "gas_temperature_celsius": 24}}
			target, e := config.EditHeatingSettings(before.Data, edit)
			if e != nil {
				t.Fatal(e)
			}
			backed := false
			result, e := s.RestoreHeating(context.Background(), before.Data, target, edit, func(backup config.Readback, _ telemetry.ECUAction) (string, error) {
				if len(base.writes) > 0 {
					t.Fatal("write before backup")
				}
				cmp, e := config.CompareConfigurations(backup.Data, before.Data)
				if e != nil || len(cmp.Differences) != 0 {
					t.Fatal("wrong backup", e)
				}
				backed = true
				if kind == "capability-race" {
					caps[10] = 0
				}
				if kind == "limit-race" {
					data[q(74)][0] = 100
					data[q(74)][1] = 0
				}
				return "advanced-before.ml8", nil
			})
			if !backed {
				t.Fatal("missing backup", e)
			}
			if kind == "capability-race" || kind == "limit-race" {
				if e == nil || len(base.writes) > 0 {
					t.Fatal("stale capability/limit allowed write", e)
				}
				return
			}
			if kind != "complete" {
				var fatal *FatalError
				if !errors.As(e, &fatal) || s.streamUsable {
					t.Fatal("failed transaction remained usable", e)
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			cmp, e := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
			if e != nil || len(cmp.Differences) != 0 {
				t.Fatal("advanced full readback", e, cmp)
			}
			restored, e := s.RestoreConfiguration(context.Background(), result.Data, before.Data, func(config.Readback, telemetry.ECUAction) (string, error) { return "advanced-after.ml8", nil })
			if e != nil {
				t.Fatal(e)
			}
			cmp, e = config.CompareConfigurations(restored.Data, before.Data)
			if e != nil || len(cmp.Differences) != 0 {
				t.Fatal("original not restored", e, cmp)
			}
		})
	}
}
