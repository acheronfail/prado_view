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

type petrolOperationPeer struct {
	*extraInjectionProfilePeer
	times, rpm, upper []byte
	badSibling        bool
}

func (p *petrolOperationPeer) Write(b []byte) (int, error) {
	var payload []byte
	switch {
	case b[0] == 8 && b[1] == 21:
		payload = []byte{2}
	case b[0] == 40 && b[1] == 160:
		payload = bytes.Clone(p.times)
		if p.badSibling && p.finalizations > 0 {
			payload[0] ^= 1
		}
	case b[0] == 40 && b[1] == 161:
		payload = bytes.Clone(p.rpm)
	case b[0] == 8 && b[1] == 100:
		payload = bytes.Clone(p.upper)
	case b[0] == 0x37 && b[1] == 160:
		if len(b) != 12 || b[2] != 9 {
			panic("petrol timing vector shape")
		}
		p.times = bytes.Clone(b[3:11])
		p.writes = append(p.writes, bytes.Clone(b))
	case b[0] == 0x34 && b[1] == 161:
		if len(b) != 7 {
			panic("petrol RPM vector shape")
		}
		p.rpm = bytes.Clone(b[2:6])
		p.writes = append(p.writes, bytes.Clone(b))
	case b[0] == 0x12 && b[1] == 100:
		if len(b) != 5 {
			panic("upper RPM scalar shape")
		}
		p.upper = bytes.Clone(b[2:4])
		p.writes = append(p.writes, bytes.Clone(b))
	default:
		return p.extraInjectionProfilePeer.Write(b)
	}
	reply := append([]byte{83, byte(len(payload))}, payload...)
	p.rx.Write(append(reply, protocol.Sum(reply)))
	return len(b), nil
}
func TestPetrolOperationOwnerBackupRaceAndReadback(t *testing.T) {
	for _, kind := range []string{"complete", "race", "corrupt"} {
		t.Run(kind, func(t *testing.T) {
			s, base := changeoverSession()
			p := &petrolOperationPeer{extraInjectionProfilePeer: &extraInjectionProfilePeer{changeoverPeer: base, flags: []byte{128, 36, 137, 0}}, times: []byte{111, 0, 13, 3, 77, 1, 227, 22}, rpm: []byte{0, 0, 148, 17}, upper: []byte{40, 35}, badSibling: kind == "corrupt"}
			s.client.Transport = p
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			petrol, gas := "petrol", "gas"
			target, e := config.EditPetrolOperation(before.Data, config.PetrolOperationEdit{IdleMode: &petrol, HighMode: &gas})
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
				return "petrol-operation-before.ml8", nil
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
					t.Fatal("corrupt untouched time word accepted", e)
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			if !bytes.Equal(p.times, []byte{111, 0, 0, 0, 77, 1, 199, 45}) || !bytes.Equal(p.rpm, []byte{76, 4, 52, 33}) || !bytes.Equal(p.flags, []byte{128, 36, 9, 1}) || !bytes.Equal(p.upper, []byte{40, 35}) {
				t.Fatal("mode reset or preserved neighbour mismatch", p.times, p.rpm, p.flags, p.upper)
			}
			cmp, e := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
			if e != nil || len(cmp.Differences) != 0 {
				t.Fatal("complete mode readback", e, cmp)
			}
		})
	}
}
