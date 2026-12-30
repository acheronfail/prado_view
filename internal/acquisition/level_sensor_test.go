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

type levelSensorPeer struct {
	*changeoverPeer
	selector byte
	points   []byte
	badPulse bool
}

func (p *levelSensorPeer) Write(b []byte) (int, error) {
	var payload []byte
	switch {
	case b[0] == 8 && b[1] == 36:
		payload = []byte{p.selector}
	case b[0] == 40 && b[1] == 37:
		payload = bytes.Clone(p.points)
	case b[0] == 40 && b[1] == 219:
		payload = []byte{120, 5, 22, 0, 11, 0, 12, 0, 13, 0, 14, 0}
		if p.badPulse && p.finalizations > 0 {
			payload[10] ^= 1
		}
	case b[0] == 40 && b[1] == 194:
		payload = make([]byte, 30)
		payload[8] = 4
	case b[0] == 0x11 && b[1] == 36:
		p.selector = b[2]
		p.writes = append(p.writes, bytes.Clone(b))
	case b[0] == 0x34 && b[1] == 37:
		p.points = bytes.Clone(b[2:6])
		p.writes = append(p.writes, bytes.Clone(b))
	default:
		return p.changeoverPeer.Write(b)
	}
	reply := append([]byte{83, byte(len(payload))}, payload...)
	p.rx.Write(append(reply, protocol.Sum(reply)))
	return len(b), nil
}
func TestLevelSensorOwnerBackupRaceAndUntouchedReadback(t *testing.T) {
	for _, kind := range []string{"complete", "race", "corrupt"} {
		t.Run(kind, func(t *testing.T) {
			s, base := changeoverSession()
			p := &levelSensorPeer{changeoverPeer: base, selector: 129, points: []byte{56, 115, 162, 216}, badPulse: kind == "corrupt"}
			s.client.Transport = p
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			target, e := config.EditLevelSensor(before.Data, config.LevelSensorEdit{Sensor: levelIntPeer(131), Thresholds: []int{220, 180, 110, 30}})
			if e != nil {
				t.Fatal(e)
			}
			backed := false
			result, e := s.RestoreConfiguration(context.Background(), before.Data, target, func(backup config.Readback, _ telemetry.ECUAction) (string, error) {
				if len(p.writes) != 0 {
					t.Fatal("level sensor write before backup")
				}
				cmp, e := config.CompareConfigurations(backup.Data, before.Data)
				if e != nil || len(cmp.Differences) != 0 {
					t.Fatal("incorrect level sensor backup", e)
				}
				backed = true
				if kind == "race" {
					p.points[3] ^= 1
				}
				return "level sensor-before.ml8", nil
			})
			if !backed {
				t.Fatal("missing level sensor backup", e)
			}
			if kind == "race" {
				if e == nil || len(p.writes) != 0 {
					t.Fatal("stale level point allowed writes", e)
				}
				return
			}
			if kind == "corrupt" {
				var fatal *FatalError
				if !errors.As(e, &fatal) || s.streamUsable {
					t.Fatal("corrupt untouched pulse setting accepted", e)
				}
				return
			}
			if e != nil || p.selector != 131 || !bytes.Equal(p.points, []byte{35, 75, 145, 225}) {
				t.Fatal("level load mismatch", e, p.selector, p.points)
			}

			for _, w := range p.writes {
				if w[1] != 36 && w[1] != 37 && w[1] != 30 {
					t.Fatal("unexpected level sensor write", w)
				}
			}
			cmp, e := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
			if e != nil || len(cmp.Differences) != 0 {
				t.Fatal("complete level sensor readback", e, cmp)
			}
		})
	}
}

func levelIntPeer(value int) *int { return &value }
