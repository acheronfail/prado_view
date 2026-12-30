package acquisition

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"encoding/binary"
	"testing"
)

type strategyReadPeer struct {
	*changeoverPeer
	flags, extra []byte
}

func (p *strategyReadPeer) Write(b []byte) (int, error) {
	var payload []byte
	if b[0] == 40 && b[1] == 3 {
		payload = p.flags
	} else if b[0] == 40 && b[1] == 192 {
		payload = p.extra
	} else {
		return p.changeoverPeer.Write(b)
	}
	reply := append([]byte{83, byte(len(payload))}, payload...)
	p.rx.Write(append(reply, protocol.Sum(reply)))
	return len(b), nil
}
func TestStrategyOwnerReadsAndBacksUpWithoutEnablingUnfinishedWrites(t *testing.T) {
	for _, mode := range []int{1, 2, 3, 4} {
		t.Run(string(rune('0'+mode)), func(t *testing.T) {
			s, base := changeoverSession()
			f1, f2, f4 := uint16(9344), uint16(137), uint16(0)
			if mode == 2 || mode == 4 {
				f1 |= 64
			}
			if mode == 1 {
				f2 |= 16384
			}
			if mode == 3 || mode == 4 {
				f4 = 64
			}
			p := &strategyReadPeer{changeoverPeer: base, flags: make([]byte, 4), extra: make([]byte, 4)}
			binary.LittleEndian.PutUint16(p.flags, f1)
			binary.LittleEndian.PutUint16(p.flags[2:], f2)
			binary.LittleEndian.PutUint16(p.extra[2:], f4)
			s.client.Transport = p
			back, e := s.InspectConfiguration(context.Background(), "strategy.ml8")
			if e != nil {
				t.Fatal(e)
			}
			doc, e := config.OpenDocument(back.Data)
			if e != nil {
				t.Fatal(e)
			}
			got, e := config.ReadInjectionStrategy(doc, back.Reads)
			if e != nil || got.Code != mode {
				t.Fatal(got, e)
			}
			exported, e := s.ExportConfiguration(context.Background(), "backup.ml8")
			if e != nil {
				t.Fatal(e)
			}
			cmp, e := config.CompareConfigurations(back.Data, exported)
			if e != nil || len(cmp.Differences) != 0 {
				t.Fatal("backup changed values", e)
			}
			if len(p.writes) != 0 || !s.streamUsable {
				t.Fatal("inspection changed ECU or connection")
			}
			if mode == 3 {
				return
			} // This existing ordinary flag profile was already readable.
			target := restoreFile(t, back.Data, "Accensione-Cambio", "RitardoMinimoCambio", "31")
			backed := false
			_, e = s.RestoreConfiguration(context.Background(), back.Data, target, func(config.Readback, telemetry.ECUAction) (string, error) { backed = true; return "before.ml8", nil })
			if e == nil || backed || len(p.writes) > 0 || p.finalizations > 0 || !s.streamUsable {
				t.Fatal("read-only strategy enabled loading", e, backed)
			}
			settings, e := config.ReadChangeover(back.Reads)
			if e != nil {
				t.Fatal(e)
			}
			desired := *settings
			desired.Delay++
			_, e = s.ApplyChangeover(context.Background(), *settings, desired, func(config.Readback, telemetry.ECUAction) (string, error) { backed = true; return "before.ml8", nil })
			if e == nil || backed || len(p.writes) > 0 || !s.streamUsable {
				t.Fatal("legacy changeover route bypassed read-only profile", e)
			}
			if !bytes.Equal(p.flags, []byte{byte(f1), byte(f1 >> 8), byte(f2), byte(f2 >> 8)}) {
				t.Fatal("flag bytes changed")
			}
		})
	}
}
