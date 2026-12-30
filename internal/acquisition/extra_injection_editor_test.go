package acquisition

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"errors"
	"testing"
)

type extraInjectionEditorPeer struct {
	*extraInjectionProfilePeer
	times, recognition, cutFlags []byte
	badTime                      bool
}

func (p *extraInjectionEditorPeer) Write(b []byte) (int, error) {
	var payload []byte
	switch {
	case (b[0] == 8 || b[0] == 40) && b[1] == 155:
		payload = bytes.Clone(p.times)
		if p.badTime && p.finalizations > 0 {
			payload[4] ^= 1
		}
	case (b[0] == 8 || b[0] == 40) && b[1] == 156:
		payload = bytes.Clone(p.recognition)
	case (b[0] == 8 || b[0] == 40) && b[1] == 192:
		payload = bytes.Clone(p.cutFlags)
	case b[0] == 0x36 && b[1] == 155:
		p.times = bytes.Clone(b[2:8])
		p.writes = append(p.writes, bytes.Clone(b))
	case b[0] == 0x12 && b[1] == 156:
		p.recognition = bytes.Clone(b[2:4])
		p.writes = append(p.writes, bytes.Clone(b))
	case b[0] == 0x34 && b[1] == 192:
		p.cutFlags = bytes.Clone(b[2:6])
		p.writes = append(p.writes, bytes.Clone(b))
	default:
		return p.extraInjectionProfilePeer.Write(b)
	}
	reply := append([]byte{83, byte(len(payload))}, payload...)
	p.rx.Write(append(reply, protocol.Sum(reply)))
	return len(b), nil
}
func TestExtraInjectionEditorOwnerPreservesAllWordsAndVerifies(t *testing.T) {
	for _, kind := range []string{"complete", "race", "corrupt"} {
		t.Run(kind, func(t *testing.T) {
			s, base := changeoverSession()
			p := &extraInjectionEditorPeer{extraInjectionProfilePeer: &extraInjectionProfilePeer{changeoverPeer: base, flags: []byte{0x80, 0x24, 0x89, 0}}, times: []byte{111, 0, 78, 0, 77, 1}, recognition: []byte{13, 3}, cutFlags: []byte{0, 0x30, 0xab, 0xcd}, badTime: kind == "corrupt"}
			s.client.Transport = p
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			gas, recognition, cut := 1., 3.2, true
			target, e := config.EditExtraInjectionSetup(before.Data, config.ExtraInjectionEdit{GasTime: &gas, Recognition: &recognition})
			if e != nil {
				t.Fatal(e)
			}
			target, e = config.EditExtraInjectionSetup(target, config.ExtraInjectionEdit{Cut: &cut})
			if e != nil {
				t.Fatal(e)
			}
			backed := false
			result, e := s.RestoreConfiguration(context.Background(), before.Data, target, func(backup config.Readback, _ telemetry.ECUAction) (string, error) {
				if len(p.writes) != 0 {
					t.Fatal("write before backup")
				}
				cmp, e := config.CompareConfigurations(backup.Data, before.Data)
				if e != nil || len(cmp.Differences) != 0 {
					t.Fatal("incorrect original backup", e)
				}
				backed = true
				if kind == "race" {
					p.times[0] ^= 1
				}
				return "extra-timings-before.ml8", nil
			})
			if !backed {
				t.Fatal("missing backup", e)
			}
			if kind == "race" {
				if e == nil || len(p.writes) != 0 {
					t.Fatal("stale sibling allowed writes", e)
				}
				return
			}
			if kind == "corrupt" {
				var fatal *FatalError
				if !errors.As(e, &fatal) || s.streamUsable {
					t.Fatal("corrupt untouched word accepted", e)
				}
				return
			}
			if e != nil || !bytes.Equal(p.times, []byte{111, 0, 135, 1, 77, 1}) || !bytes.Equal(p.cutFlags, []byte{1, 0x30, 0xab, 0xcd}) || !bytes.Equal(p.flags, []byte{0x80, 0x24, 0x89, 0}) || !bytes.Equal(p.recognition, []byte{226, 4}) {
				t.Fatal("timings or neighbours changed", e, p.times, p.cutFlags, p.flags, p.recognition)
			}
			if len(p.writes) != 4 || p.writes[0][1] != 192 || p.writes[1][1] != 155 || p.writes[2][1] != 156 || p.writes[3][1] != 30 {
				t.Fatal("native write order", p.writes)
			}
			cmp, e := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
			if e != nil || len(cmp.Differences) != 0 {
				t.Fatal("complete readback", e)
			}
		})
	}
}
