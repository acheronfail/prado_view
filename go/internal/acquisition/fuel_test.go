package acquisition

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"testing"
	"time"
)

func TestFuelSelectionMatchesCapturedPulseAndReadback(t *testing.T) {
	s, p, _ := testSession()
	p.gas = false
	var delays []time.Duration
	s.pause = func(d time.Duration) { delays = append(delays, d) }
	if err := s.SetFuel(context.Background(), "gas"); err != nil {
		t.Fatal(err)
	}
	var writes []string
	for _, b := range p.requests {
		if b[0] == 0x34 {
			writes = append(writes, hex.EncodeToString(b))
		}
	}
	want := []string{"3403802c89006c", "3403803c89007c", "34038034890074"}
	if len(writes) != 3 {
		t.Fatal(writes)
	}
	for i := range want {
		if writes[i] != want[i] {
			t.Fatal(writes)
		}
	}
	if len(delays) != 3 || !p.gas || s.fuelPulseOwned {
		t.Fatal(delays, p.gas, s.fuelPulseOwned)
	}
	a := s.DrainInjectorActions()
	if len(a) != 1 || a[0].Result != "verified" || a[0].ObservedMode != "gas" || len(a[0].Writes) != 3 {
		t.Fatal(a)
	}
	if err := s.SetFuel(context.Background(), "petrol"); err != nil || p.gas {
		t.Fatal(err, p.gas)
	}
}
func TestFuelLostACKNeverReusesTransport(t *testing.T) {
	s, p, _ := testSession()
	p.gas = false
	p.fuelACKLost = true
	s.pause = func(time.Duration) {}
	if err := s.SetFuel(context.Background(), "gas"); !errors.Is(err, ErrFuelPulseUnverified) {
		t.Fatal(err)
	}
	n := len(p.requests)
	if err := s.Close(); !errors.Is(err, ErrFuelPulseUnverified) {
		t.Fatal(err)
	}
	if len(p.requests) != n {
		t.Fatal("retried on failed stream")
	}
}
func TestFuelCancelledPulseIsReleasedWithoutSelection(t *testing.T) {
	s, p, _ := testSession()
	p.gas = false
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.pause = func(time.Duration) { cancel() }
	if err := s.SetFuel(ctx, "gas"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if p.gas || s.fuelPulseOwned || !bytes.Equal(p.flags, []byte{128, 36, 137, 0}) {
		t.Fatal(p.gas, s.fuelPulseOwned, p.flags)
	}
}
func TestFuelRejectsForeignOverrideAndPulse(t *testing.T) {
	for _, kind := range []string{"override", "pulse", "profile", "fuel", "already"} {
		t.Run(kind, func(t *testing.T) {
			s, p, _ := testSession()
			s.pause = func(time.Duration) {}
			target := "petrol"
			switch kind {
			case "override":
				p.mask = 1
			case "pulse":
				p.flags = []byte{128, 44, 137, 0}
			case "profile":
				s.identification = "other"
			case "fuel":
				target = "diesel"
			case "already":
				target = "gas"
			}
			err := s.SetFuel(context.Background(), target)
			if kind == "already" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil {
				t.Fatal("accepted refused request")
			}
			for _, b := range p.requests {
				if b[0] == 0x34 {
					t.Fatal("wrote on refused/no-op request")
				}
			}
		})
	}
}
