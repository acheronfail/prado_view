package acquisition

import (
	"aeb.local/client/internal/config"
	"aeb.local/client/internal/telemetry"
	"context"
	"errors"
	"testing"
)

func restoreFile(t *testing.T, b []byte, section, key, value string) []byte {
	t.Helper()
	doc, e := config.OpenDocument(b)
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for i := range doc {
		if doc[i].Name != section {
			continue
		}
		for j := range doc[i].Entries {
			if doc[i].Entries[j].Key == key {
				doc[i].Entries[j].Value = value
				found = true
			}
		}
	}
	if !found {
		t.Fatal(section, key)
	}
	result, e := config.EncodeDocument(doc)
	if e != nil {
		t.Fatal(e)
	}
	return result
}
func TestRestoreBacksUpAndVerifiesEntireReviewedConfiguration(t *testing.T) {
	s, p := changeoverSession()
	p.settings = temperatureSettings(113)
	p.rpm = 900
	before, e := s.InspectConfiguration(context.Background(), "before.ml8")
	if e != nil {
		t.Fatal(e)
	}
	target := restoreFile(t, before.Data, "Accensione-Cambio", "RitardoMinimoCambio", "31")
	backed := false
	after, e := s.RestoreConfiguration(context.Background(), before.Data, target, func(data config.Readback, a telemetry.ECUAction) (string, error) {
		if len(p.writes) != 0 || a.Operation != "restore_configuration" || a.Result != "prepared" {
			t.Fatal(a, p.writes)
		}
		cmp, e := config.CompareConfigurations(before.Data, data.Data)
		if e != nil || len(cmp.Differences) != 0 {
			t.Fatal(cmp, e)
		}
		backed = true
		return "backup.ml8", nil
	})
	if e != nil || !backed || len(p.writes) != 1 || p.writes[0][1] != 17 {
		t.Fatal(e, backed, p.writes)
	}
	cmp, e := config.CompareConfigurations(after.Data, target)
	if e != nil || len(cmp.Differences) != 0 {
		t.Fatal(cmp, e)
	}
	events := s.DrainInjectorActions()
	if len(events) != 1 || events[0].Operation != "restore_configuration" || events[0].Result != "verified" {
		t.Fatal(events)
	}
	if _, e := telemetry.RecordingAction(actionJSON(t, events[0])); e != nil {
		t.Fatal(e)
	}
}
func TestRestoreRefusesUnsupportedStaleDemoOrFailedBackup(t *testing.T) {
	for _, kind := range []string{"unsupported", "stale", "demo", "backup", "ack"} {
		t.Run(kind, func(t *testing.T) {
			s, p := changeoverSession()
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			target := restoreFile(t, before.Data, "Accensione-Cambio", "RitardoMinimoCambio", "31")
			switch kind {
			case "unsupported":
				target = restoreFile(t, target, "Arricchimento", "TipoIniezione", "4")
			case "stale":
				p.cylinders = 4
			case "demo":
				target = restoreFile(t, target, "Sez0000", "Prt0001", "GasScope demo")
			case "ack":
				p.loseACK = true
			}
			_, e = s.RestoreConfiguration(context.Background(), before.Data, target, func(config.Readback, telemetry.ECUAction) (string, error) {
				if kind == "backup" {
					return "", errors.New("disk full")
				}
				return "backup.ml8", nil
			})
			if e == nil {
				t.Fatal("restore accepted", kind)
			}
			if kind == "ack" {
				var fatal *FatalError
				if !errors.As(e, &fatal) || s.streamUsable || len(p.writes) != 1 {
					t.Fatal(e)
				}
			} else if len(p.writes) != 0 {
				t.Fatal("partial write", kind, p.writes)
			}
		})
	}
}
