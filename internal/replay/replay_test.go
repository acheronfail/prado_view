package replay

import (
	"github.com/acheronfail/prado_view/internal/protocol"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"testing"
)

func TestCapturedLegacyFramesAcrossReconnect(t *testing.T) {
	var log bytes.Buffer
	var now int64 = 1794134908000000000
	add := func(request string, status byte, payload string) {
		r, _ := hex.DecodeString(request)
		p, _ := hex.DecodeString(payload)
		frame := append([]byte{status, byte(len(p))}, p...)
		frame = append(frame, protocol.Sum(frame))
		now += 10000000
		json.NewEncoder(&log).Encode(Event{TimeNS: now, Kind: "tx", Hex: request})
		// Native reads can split the echoed request and reply at any boundary.
		json.NewEncoder(&log).Encode(Event{TimeNS: now + 1, Kind: "rx", Hex: hex.EncodeToString(r[:1])})
		json.NewEncoder(&log).Encode(Event{TimeNS: now + 2, Kind: "rx", Hex: hex.EncodeToString(append(r[1:], frame...))})
	}
	add("000202", 0x53, "0038340b")
	add("01003a3b", 0x53, "")
	add("002525", 0xca, "10")
	add("087981", 0x53, "000a")
	add("28032b", 0x53, "80248900")
	add("2878a0", 0x53, "6400f4016400f40123003a03")
	add("08868e", 0x53, "00")
	add("28c2ea", 0x53, "7fff07ffc103ff7d3f426000000000000000000000000000000000000000")
	add("01003a3b", 0x53, "") // app doesn't reread unchanged timebase
	add("480149", 0x53, "00000c5600000000000000805a4000005000000c8000000000000000000000")
	add("48044c", 0x53, "000000000000ffff000000000000ffff")
	add("48054d", 0x53, "000000000000ffff000000000000ffff")
	r, err := Import(&log)
	if err != nil {
		t.Fatal(err)
	}
	if r.Rejected != 0 || len(r.Transactions) != 12 || len(r.Snapshots) != 1 {
		t.Fatalf("result %+v", r)
	}
	s := r.Snapshots[0]
	if s.Timebase != 2560 || s.Main.FuelMode != "petrol" || s.Gas[3].Milliseconds != nil || s.Gas[8].Raw != nil {
		t.Fatalf("snapshot %+v", s)
	}
	if s.Context == nil || len(s.Context.Parameters) != 4 || s.Main.BatteryV == nil || s.Main.GasTemperatureC == nil || s.Main.CalibratedMAPBar == nil {
		t.Fatalf("lost calibration evidence %+v", s)
	}
}

func TestRejectCorruptOrMissingEcho(t *testing.T) {
	for _, rx := range []string{"0879815302000a60", "5302000a5f"} {
		var log bytes.Buffer
		json.NewEncoder(&log).Encode(Event{Kind: "tx", Hex: "087981"})
		json.NewEncoder(&log).Encode(Event{Kind: "rx", Hex: rx})
		r, err := Import(&log)
		if err != nil || r.Rejected != 1 || len(r.Transactions) != 0 {
			t.Fatalf("rx %s: %+v %v", rx, r, err)
		}
	}
}
