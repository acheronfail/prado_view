package acquisition

import (
	"context"
	"errors"
	"testing"
)

func TestBankOverridesAreIndependentAndRestoredOnClose(t *testing.T) {
	s, p, _ := testSession()
	for _, q := range []struct {
		bank    int
		enabled bool
		mask    uint16
	}{{1, true, 7}, {2, true, 0x77}, {1, false, 0x70}} {
		if err := s.SetBankPetrol(context.Background(), q.bank, q.enabled); err != nil {
			t.Fatal(err)
		}
		if p.mask != q.mask || s.InjectorStatus().Kind != "bank" || !s.injectorExpires.IsZero() {
			t.Fatal(p.mask, s.InjectorStatus())
		}
	}
	if _, err := s.Next(context.Background()); err != nil || p.mask != 0x70 {
		t.Fatal("bank override expired", err, p.mask)
	}
	if err := s.Close(); err != nil || p.mask != 0 {
		t.Fatal(err, p.mask)
	}
	actions := s.DrainInjectorActions()
	if len(actions) != 4 || actions[3].Kind != "bank_action" || actions[3].Result != "verified" {
		t.Fatal(actions)
	}
}
func TestBankRestorationRefusesForeignBits(t *testing.T) {
	s, p, _ := testSession()
	if err := s.SetBankPetrol(context.Background(), 1, true); err != nil {
		t.Fatal(err)
	}
	p.mask |= 0x10
	if err := s.Close(); !errors.Is(err, ErrRestorationUnverified) || p.mask != 0x17 {
		t.Fatal("foreign override overwritten", err, p.mask)
	}
}
func TestBankOverrideLostACKAndConflicts(t *testing.T) {
	s, p, _ := testSession()
	p.loseACK = true
	if err := s.SetBankPetrol(context.Background(), 1, true); err == nil {
		t.Fatal("accepted lost ACK")
	}
	n := len(p.requests)
	if err := s.Close(); !errors.Is(err, ErrRestorationUnverified) || len(p.requests) != n {
		t.Fatal(err)
	}
	s, p, _ = testSession()
	p.mask = 2
	if err := s.SetBankPetrol(context.Background(), 1, true); err == nil || p.mask != 2 {
		t.Fatal(err, p.mask)
	}
	s, p, _ = testSession()
	if err := s.StartInjectorCheck(context.Background(), "A"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetBankPetrol(context.Background(), 2, true); err == nil {
		t.Fatal("bank replaced active single check")
	}
}
