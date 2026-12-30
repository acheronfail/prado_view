package acquisition

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"testing"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

type railRestorePeer struct {
	*mapRestorePeer
	timing, thresholds []byte
	corrupt            bool
}

func (p *railRestorePeer) Write(frame []byte) (int, error) {
	var payload []byte
	switch {
	case (frame[0] == 8 || frame[0] == 40) && frame[1] == 55:
		payload = bytes.Clone(p.timing)
	case (frame[0] == 8 || frame[0] == 40) && frame[1] == 189:
		payload = bytes.Clone(p.thresholds)
		if p.corrupt && p.finalizations > 0 {
			payload[0] ^= 1
		}
	case frame[0] == 0x37 && frame[1] == 189:
		if len(frame) != 28 || frame[2] != 25 {
			panic("unexpected low rail-pressure write shape")
		}
		p.thresholds = bytes.Clone(frame[3:27])
		p.writes = append(p.writes, bytes.Clone(frame))
		payload = []byte{}
	default:
		return p.mapRestorePeer.Write(frame)
	}
	reply := append([]byte{83, byte(len(payload))}, payload...)
	p.rx.Write(append(reply, protocol.Sum(reply)))
	return len(frame), nil
}
func TestRailPressureOwnerSequenceTimingRaceAndReadback(t *testing.T) {
	for _, kind := range []string{"complete", "timing-backup-race", "threshold-readback-mismatch"} {
		t.Run(kind, func(t *testing.T) {
			s, p := changeoverSession()
			timing, thresholds := make([]byte, 24), make([]byte, 24)
			for i := 0; i < 12; i++ {
				binary.LittleEndian.PutUint16(timing[2*i:], uint16((i+1)*500))
				binary.LittleEndian.PutUint16(thresholds[2*i:], uint16(400+i*30))
			}
			peer := &railRestorePeer{mapRestorePeer: &mapRestorePeer{changeoverPeer: p, flags: []byte{128, 4, 137, 0}, pressure: []byte{100, 0, 244, 1, 100, 0, 244, 1, 35, 0, 58, 3}}, timing: timing, thresholds: thresholds, corrupt: kind == "threshold-readback-mismatch"}
			s.client.Transport = peer
			before, err := s.InspectConfiguration(context.Background(), "before.ml8")
			if err != nil {
				t.Fatal(err)
			}
			target, err := config.EditCorrections(before.Data, "rail_pressure", []config.CorrectionEdit{{Index: 0, Value: .5}})
			if err != nil {
				t.Fatal(err)
			}
			result, err := s.RestoreConfiguration(context.Background(), before.Data, target, func(backup config.Readback, action telemetry.ECUAction) (string, error) {
				if len(p.writes) != 0 {
					t.Fatal("wrote threshold before backup")
				}
				if kind == "timing-backup-race" {
					peer.timing[0] ^= 1
				}
				return "rail-pressure-backup.ml8", nil
			})
			switch kind {
			case "complete":
				if err != nil {
					t.Fatal(err)
				}
				comparison, err := config.CompareRestoreConfigurations(result.Data, target, result.Reads)
				if err != nil || len(comparison.Differences) != 0 || len(p.writes) != 2 || p.writes[0][1] != 189 || p.writes[1][1] != 30 {
					t.Fatal("rail write/readback sequence", err, p.writes)
				}
			case "timing-backup-race":
				if err == nil || len(p.writes) != 0 || p.finalizations != 0 {
					t.Fatal("wrote threshold after timing-heading race", err)
				}
			default:
				var fatal *FatalError
				if err == nil || !errors.As(err, &fatal) || s.streamUsable {
					t.Fatal("threshold readback mismatch accepted", err)
				}
			}
		})
	}
}
