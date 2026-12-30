package acquisition

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/acheronfail/prado_view/internal/telemetry"
)

func TestChannelOverridesPreserveOtherSelectionsAndRestore(t *testing.T) {
	s, p, _ := testSession()
	for _, q := range []struct {
		channel string
		enabled bool
		mask    uint16
	}{{"A", true, 1}, {"E", true, 17}, {"B", true, 19}, {"A", false, 18}, {"E", false, 2}} {
		if err := s.SetChannelPetrol(context.Background(), q.channel, q.enabled); err != nil {
			t.Fatal(err)
		}
		if p.mask != q.mask || s.injectorMask != q.mask || !s.injectorExpires.IsZero() {
			t.Fatal(p.mask, s.InjectorStatus())
		}
	}
	if _, err := s.Next(context.Background()); err != nil || p.mask != 2 {
		t.Fatal(err, p.mask)
	}
	if err := s.Close(); err != nil || p.mask != 0 {
		t.Fatal(err, p.mask)
	}
	actions := s.DrainInjectorActions()
	for _, a := range actions {
		raw, _ := json.Marshal(a)
		if _, err := telemetry.RecordingAction(raw); err != nil {
			t.Fatal(err)
		}
	}
	if actions[0].Operation != "channel_override" || actions[0].Channel != "A" || actions[len(actions)-1].Result != "verified" {
		t.Fatal(actions)
	}
}
func TestChannelOverrideRefusalsAndLostACK(t *testing.T) {
	for _, kind := range []string{"unknown", "unavailable", "foreign", "lost-ack", "cancelled"} {
		t.Run(kind, func(t *testing.T) {
			s, p, _ := testSession()
			ch := "A"
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch kind {
			case "unknown":
				ch = "A'"
			case "unavailable":
				ch = "D"
			case "foreign":
				p.mask = 16
			case "lost-ack":
				p.loseACK = true
			case "cancelled":
				cancel()
			}
			if err := s.SetChannelPetrol(ctx, ch, true); err == nil {
				t.Fatal("accepted invalid override")
			}
			if kind == "lost-ack" {
				if err := s.Close(); !errors.Is(err, ErrRestorationUnverified) {
					t.Fatal(err)
				}
				return
			}
			for _, r := range p.requests {
				if r[0] == 18 {
					t.Fatal("refused action wrote a mask")
				}
			}
		})
	}
}
