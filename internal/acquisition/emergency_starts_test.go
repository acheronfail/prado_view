package acquisition

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/acheronfail/prado_view/internal/telemetry"
)

func TestEmergencyStartsResetPreservesEvidenceAndUnrelatedState(t *testing.T) {
	s, p, _ := testSession()
	p.starts = 7
	p.faults = [5]byte{4, 0, 1, 0, 0}
	oldFaults := p.faults
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	backed := false
	p.afterWrite = cancel
	e := s.ResetEmergencyStarts(ctx, 7, func(a telemetry.ECUAction) error {
		for _, b := range p.requests {
			if b[0] >= 0x10 && b[0] < 0x28 {
				t.Fatal("write before durable evidence", b)
			}
		}
		if a.Result != "prepared" || a.Before == nil || a.Before.EmergencyStartsUsed == nil || *a.Before.EmergencyStartsUsed != 7 {
			t.Fatal(a)
		}
		if _, e := telemetry.RecordingAction(actionJSON(t, a)); e != nil {
			t.Fatal("prepared replay", e)
		}
		backed = true
		return nil
	})
	if e != nil || !backed || p.starts != 0 || p.faults != oldFaults || !s.streamUsable || ctx.Err() == nil {
		t.Fatal("reset/cancellation/readback", e)
	}
	writes := 0
	for _, b := range p.requests {
		if b[0] >= 0x10 && b[0] < 0x28 {
			writes++
			if !bytes.Equal(b, []byte{0x11, 78, 0, 0x5f}) {
				t.Fatal("unrelated write", b)
			}
		}
	}
	if writes != 1 {
		t.Fatal("reset retried or omitted", writes)
	}
	a := s.DrainInjectorActions()
	if len(a) != 1 || a[0].Result != "verified" || a[0].After.EmergencyStartsUsed == nil || *a[0].After.EmergencyStartsUsed != 0 {
		t.Fatal(a)
	}
	if _, e = telemetry.RecordingAction(actionJSON(t, a[0])); e != nil {
		t.Fatal("verified replay", e)
	}
}

func TestEmergencyStartsResetRejectsBeforeMutation(t *testing.T) {
	for _, kind := range []string{"profile", "override", "active-check", "stale", "zero", "unavailable", "malformed", "metadata-malformed", "save-failed", "no-save", "cancelled", "count-race", "override-race", "cancel-after-save"} {
		t.Run(kind, func(t *testing.T) {
			s, p, _ := testSession()
			p.starts = 7
			want := byte(7)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			save := func(telemetry.ECUAction) error {
				switch kind {
				case "save-failed":
					return errors.New("disk full")
				case "count-race":
					p.starts = 8
				case "override-race":
					p.mask = 1
				case "cancel-after-save":
					cancel()
				}
				return nil
			}
			switch kind {
			case "profile":
				s.identification = "other"
			case "override":
				p.mask = 1
			case "active-check":
				s.injectorDirty = true
			case "stale":
				want = 6
			case "zero":
				p.starts = 0
				want = 0
			case "unavailable":
				p.startsUnavailable = true
			case "malformed":
				p.startsMalformed = true
			case "metadata-malformed":
				p.metadata = []byte{1}
			case "no-save":
				save = nil
			case "cancelled":
				cancel()
			}
			if e := s.ResetEmergencyStarts(ctx, want, save); e == nil {
				t.Fatal("invalid reset accepted")
			}
			for _, b := range p.requests {
				if b[0] >= 0x10 && b[0] < 0x28 {
					t.Fatal("refusal wrote", b)
				}
			}
			events := s.DrainInjectorActions()
			if len(events) != 1 {
				t.Fatal(events)
			}
			if _, e := telemetry.RecordingAction(actionJSON(t, events[0])); e != nil {
				t.Fatal("failed reset audit could not replay", kind, e)
			}

		})
	}
}

func TestEmergencyStartsResetUncertainResultStopsWithoutRetry(t *testing.T) {
	for _, kind := range []string{"ack", "readback"} {
		t.Run(kind, func(t *testing.T) {
			s, p, _ := testSession()
			p.starts = 7
			p.startsACKLost = kind == "ack"
			p.startsMismatch = kind == "readback"
			e := s.ResetEmergencyStarts(context.Background(), 7, func(telemetry.ECUAction) error { return nil })
			var fatal *FatalError
			if !errors.As(e, &fatal) || s.streamUsable {
				t.Fatal("uncertain reset remained usable", e)
			}
			n := len(p.requests)
			if _, e = s.Next(context.Background()); e == nil {
				t.Fatal("reused failed stream")
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			if len(p.requests) != n {
				t.Fatal("retried failed reset")
			}
			a := s.DrainInjectorActions()
			if len(a) != 1 || a[0].Result != "unverified" || len(a[0].Writes) != 1 {
				t.Fatal(a)
			}
			if _, e = telemetry.RecordingAction(actionJSON(t, a[0])); e != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestEmergencyStartsResetNativeMetadataDependency(t *testing.T) {
	for _, initial := range []byte{0, 0x55, 0x80, 0xd5} {
		s, p, _ := testSession()
		p.starts = 7
		p.metadata = make([]byte, 30)
		for i := range p.metadata {
			p.metadata[i] = byte(i + 10)
		}
		p.metadata[0] = initial
		want := bytes.Clone(p.metadata)
		want[0] &^= 128
		if e := s.ResetEmergencyStarts(context.Background(), 7, func(telemetry.ECUAction) error { return nil }); e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(want, p.metadata) {
			t.Fatal("unrelated metadata changed")
		}
		a := s.DrainInjectorActions()
		writes := 1
		if initial&128 != 0 {
			writes = 2
		}
		if len(a) != 1 || len(a[0].Writes) != writes {
			t.Fatal(a)
		}
		if _, e := telemetry.RecordingAction(actionJSON(t, a[0])); e != nil {
			t.Fatal(e)
		}
	}
	for _, kind := range []string{"metadata-race", "metadata-ack", "metadata-readback"} {
		t.Run(kind, func(t *testing.T) {
			s, p, _ := testSession()
			p.starts = 7
			p.metadata = make([]byte, 30)
			p.metadata[0] = 0xd5
			p.metadataACKLost = kind == "metadata-ack"
			p.metadataMismatch = kind == "metadata-readback"
			e := s.ResetEmergencyStarts(context.Background(), 7, func(telemetry.ECUAction) error {
				if kind == "metadata-race" {
					p.metadata[1]++
				}
				return nil
			})
			if e == nil {
				t.Fatal("invalid metadata accepted")
			}
			if kind == "metadata-race" {
				if p.starts != 7 || !s.streamUsable {
					t.Fatal("raced metadata wrote")
				}
			} else {
				var fatal *FatalError
				if !errors.As(e, &fatal) || s.streamUsable {
					t.Fatal("uncertain metadata kept stream", e)
				}
			}
		})
	}
}
