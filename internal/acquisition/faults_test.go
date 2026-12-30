package acquisition

import (
	"context"
	"errors"
	"testing"

	"github.com/acheronfail/prado_view/internal/telemetry"
)

func TestFaultClearPreservesBeforeWriting(t *testing.T) {
	s, p, _ := testSession()
	p.faults = [5]byte{4, 0, 1, 0, 0}
	saved := false
	err := s.ClearFaults(context.Background(), func(a telemetry.ECUAction) error {
		for _, b := range p.requests {
			if b[0] == 17 || b[0] == 18 {
				t.Fatal("write preceded evidence")
			}
		}
		if a.Result != "prepared" || a.Before == nil || len(a.Before.Faults) != 2 {
			t.Fatal(a)
		}
		saved = true
		return nil
	})
	if err != nil || !saved {
		t.Fatal(err, saved)
	}
	events := s.DrainInjectorActions()
	if len(events) != 1 {
		t.Fatal(events)
	}
	a := events[0]
	if a.Result != "verified" || len(a.Writes) != 6 || a.Before == nil || a.After == nil || len(a.After.Faults) != 0 {
		t.Fatal(a)
	}
	for i, w := range a.Writes {
		if !w.Acknowledged || w.Hex != "00" {
			t.Fatal(w)
		}
		if i < 5 && (w.Record != 29 || w.Index == nil || *w.Index != uint16(i)) {
			t.Fatal(w)
		}
	}
	if a.Writes[5].Record != 78 || len(a.Parameters) != 6 {
		t.Fatal(a)
	}
}
func TestFaultClearRefusalsNeverWrite(t *testing.T) {
	for _, kind := range []string{"profile", "override", "active-check", "save-failed", "no-save", "cancelled"} {
		t.Run(kind, func(t *testing.T) {
			s, p, _ := testSession()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			save := func(telemetry.ECUAction) error { return nil }
			switch kind {
			case "profile":
				s.identification = "unknown"
			case "override":
				p.mask = 4
			case "active-check":
				s.injectorDirty = true
			case "save-failed":
				save = func(telemetry.ECUAction) error { return errors.New("disk full") }
			case "no-save":
				save = nil
			case "cancelled":
				cancel()
			}
			if err := s.ClearFaults(ctx, save); err == nil {
				t.Fatal("accepted invalid clear")
			}
			for _, b := range p.requests {
				if b[0] == 17 || b[0] == 18 {
					t.Fatal("wrote on refused clear")
				}
			}
		})
	}
}
func TestFaultClearLostACKStopsWithoutRetry(t *testing.T) {
	s, p, _ := testSession()
	p.faults[0] = 4
	p.faultACKLost = true
	err := s.ClearFaults(context.Background(), func(telemetry.ECUAction) error { return nil })
	var fatal *FatalError
	if !errors.As(err, &fatal) || p.faults[0] != 0 {
		t.Fatal(err, p.faults)
	}
	n := len(p.requests)
	if _, err = s.Next(context.Background()); err == nil {
		t.Fatal("reused failed stream")
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	if len(p.requests) != n {
		t.Fatal("retried failed clear")
	}
	a := s.DrainInjectorActions()
	if len(a) != 1 || a[0].Result != "unverified" || len(a[0].Writes) != 1 || a[0].Writes[0].Acknowledged {
		t.Fatal(a)
	}
}

func TestFaultClearAlsoResetsUsedStartsAndNativeMetadata(t *testing.T) {
	s, p, _ := testSession()
	p.starts = 7
	p.faults[0] = 4
	p.metadata = make([]byte, 30)
	p.metadata[0] = 0xd5
	p.metadata[1] = 0xa5
	if e := s.ClearFaults(context.Background(), func(telemetry.ECUAction) error { return nil }); e != nil {
		t.Fatal(e)
	}
	if p.starts != 0 || p.metadata[0] != 0x55 || p.metadata[1] != 0xa5 {
		t.Fatal("native counter/metadata dependency not preserved")
	}
	a := s.DrainInjectorActions()
	if len(a) != 1 || len(a[0].Writes) != 7 || a[0].Writes[6].Record != 53 {
		t.Fatal(a)
	}
	if _, e := telemetry.RecordingAction(actionJSON(t, a[0])); e != nil {
		t.Fatal(e)
	}
}
