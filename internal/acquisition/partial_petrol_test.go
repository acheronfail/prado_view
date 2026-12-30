package acquisition

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestPartialPetrolOwnerBackupLoadReturnAndFailures(t *testing.T) {
	for _, kind := range []string{"complete", "flag-race", "sibling-race", "corruption"} {
		t.Run(kind, func(t *testing.T) {
			s, base := changeoverSession()
			p := &petrolOperationPeer{extraInjectionProfilePeer: &extraInjectionProfilePeer{changeoverPeer: base, flags: []byte{128, 36, 137, 0}}, times: []byte{111, 0, 13, 3, 77, 1, 227, 22}, rpm: []byte{0, 0, 148, 17}, upper: []byte{40, 35}, badSibling: kind == "corruption"}
			s.client.Transport = p
			ctx := context.Background()
			before, e := s.InspectConfiguration(ctx, "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			off := false
			target, e := config.EditPetrolOperation(before.Data, config.PetrolOperationEdit{Partial: &off})
			if e != nil {
				t.Fatal(e)
			}
			var saved []byte
			after, e := s.RestoreConfiguration(ctx, before.Data, target, func(back config.Readback, a telemetry.ECUAction) (string, error) {
				if len(p.writes) > 0 || a.Result != "prepared" {
					t.Fatal("write preceded backup")
				}
				saved = bytes.Clone(back.Data)
				switch kind {
				case "flag-race":
					p.flags[3] |= 32
				case "sibling-race":
					p.times[4]++
				}
				return "original.ml8", nil
			})
			if kind != "complete" {
				if e == nil {
					t.Fatal("invalid partial transaction accepted")
				}
				if kind == "corruption" {
					var fatal *FatalError
					if !errors.As(e, &fatal) || s.streamUsable {
						t.Fatal("corruption left stream usable", e)
					}
				} else if len(p.writes) > 0 || !s.streamUsable {
					t.Fatal("race wrote or invalidated stream", e)
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			if !bytes.Equal(p.flags, []byte{128, 36, 9, 32}) || !bytes.Equal(p.times, []byte{111, 0, 0, 0, 77, 1, 199, 45}) {
				t.Fatal("native dependent reset differs", p.flags, p.times)
			}
			restored, e := s.RestoreConfiguration(ctx, after.Data, saved, func(config.Readback, telemetry.ECUAction) (string, error) { return "before-return.ml8", nil })
			if e != nil {
				t.Fatal(e)
			}
			cmp, e := config.CompareConfigurations(restored.Data, before.Data)
			if e != nil || len(cmp.Differences) > 0 {
				t.Fatal("original custom backup did not return", cmp, e)
			}
		})
	}
}
