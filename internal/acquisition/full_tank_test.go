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

type fullTankPeer struct {
	*changeoverPeer
	flags   []byte
	capable bool
	corrupt bool
}

func (p *fullTankPeer) Write(b []byte) (int, error) {
	var payload []byte
	switch {
	case b[0] == 40 && b[1] == 250:
		payload = bytes.Clone(p.flags)
		if p.corrupt && p.finalizations > 0 {
			payload[2] ^= 1
		}
	case b[0] == 40 && b[1] == 194:
		payload = make([]byte, 30)
		if p.capable {
			payload[15] = 16
		}
	case b[0] == 0x34 && b[1] == 250:
		if len(b) != 7 {
			panic("full-tank flags shape")
		}
		p.flags = bytes.Clone(b[2:6])
		p.writes = append(p.writes, bytes.Clone(b))
	default:
		return p.changeoverPeer.Write(b)
	}
	reply := append([]byte{83, byte(len(payload))}, payload...)
	p.rx.Write(append(reply, protocol.Sum(reply)))
	return len(b), nil
}
func TestFullTankOwnerBackupAndRuntimeCapabilityRace(t *testing.T) {
	for _, kind := range []string{"complete", "flags-race", "capability-race", "corrupt"} {
		t.Run(kind, func(t *testing.T) {
			s, base := changeoverSession()
			p := &fullTankPeer{changeoverPeer: base, flags: []byte{0, 0, 0xab, 0xcd}, capable: true, corrupt: kind == "corrupt"}
			s.client.Transport = p
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			enabled := true
			target, e := config.EditLevelSensor(before.Data, config.LevelSensorEdit{FullTank: &enabled})
			if e != nil {
				t.Fatal(e)
			}
			backed := false
			after, e := s.RestoreConfiguration(context.Background(), before.Data, target, func(back config.Readback, event telemetry.ECUAction) (string, error) {
				if len(p.writes) > 0 {
					t.Fatal("write before backup")
				}
				cmp, e := config.CompareConfigurations(before.Data, back.Data)
				if e != nil || len(cmp.Differences) != 0 {
					t.Fatal("wrong backup")
				}
				backed = true
				if kind == "flags-race" {
					p.flags[0]++
				}
				if kind == "capability-race" {
					p.capable = false
				}
				return "before.ml8", nil
			})
			if !backed {
				t.Fatal("backup missing")
			}
			if kind == "complete" {
				if e != nil {
					t.Fatal(e)
				}
				setting, e := config.ReadFullTankRecognition(mustConfiguration(t, after.Data), after.Reads)
				if e != nil || !setting.Enabled {
					t.Fatal(e, setting)
				}
				if !bytes.Equal(p.flags, []byte{0, 16, 0xab, 0xcd}) {
					t.Fatal("other flags changed", p.flags)
				}
			} else {
				if e == nil {
					t.Fatal("invalid restore accepted")
				}
				if kind == "corrupt" {
					var fatal *FatalError
					if !errors.As(e, &fatal) {
						t.Fatal("corrupt sibling accepted", e)
					}
				} else if len(p.writes) > 0 || p.finalizations > 0 {
					t.Fatal("raced preflight wrote", p.writes)
				}
			}
		})
	}
}
func mustConfiguration(t *testing.T, data []byte) config.Document {
	t.Helper()
	doc, e := config.OpenDocument(data)
	if e != nil {
		t.Fatal(e)
	}
	return doc
}
