package acquisition

import (
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/telemetry"
	"bytes"
	"context"
	"errors"
	"fmt"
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
	if e != nil || !backed || len(p.writes) != 2 || p.writes[0][1] != 17 || p.writes[1][1] != 30 {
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
				target = restoreFile(t, target, "Generale", "Flag2", "0")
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

func TestCompleteRestoreBeyondChangeoverFinalisesAndKeepsEngineRunningAllowed(t *testing.T) {
	s, p := changeoverSession()
	p.rpm = 900
	before, e := s.InspectConfiguration(context.Background(), "before.ml8")
	if e != nil {
		t.Fatal(e)
	}
	target := restoreFile(t, before.Data, "Arricchimento", "TipoIniezione", "4")
	target = restoreFile(t, target, "Accensione-Cambio", "RitardoMinimoCambio", "31")
	stages := map[string]bool{}
	ctx := config.WithProgress(context.Background(), func(p config.Progress) { stages[p.Stage] = true })
	after, e := s.RestoreConfiguration(ctx, before.Data, target, func(b config.Readback, a telemetry.ECUAction) (string, error) {
		if len(p.writes) != 0 || p.finalizations != 0 || a.Started || !a.CompleteConfiguration || len(a.Writes) != 3 {
			t.Fatal("write before durable backup")
		}
		return "backup.ml8", nil
	})
	if e != nil {
		t.Fatal(e)
	}
	if p.cylinders != 4 || p.settings.Delay != 31 || p.finalizations != 1 {
		t.Fatal("incomplete restore")
	}
	cmp, e := config.CompareRestoreConfigurations(after.Data, target, after.Reads)
	if e != nil || len(cmp.Differences) != 0 {
		t.Fatal("full readback mismatch", e)
	}
	for _, stage := range []string{"Backing up configuration", "Checking ECU settings", "Loading configuration", "Reconnecting to ECU", "Verifying configuration"} {
		if !stages[stage] {
			t.Errorf("missing progress: %s", stage)
		}
	}
	events := s.DrainInjectorActions()
	if len(events) != 1 || !events[0].Started || !events[0].Finalized || !events[0].Reconnected || events[0].Result != "verified" {
		t.Fatal("missing lifecycle evidence")
	}
	if _, e := telemetry.RecordingAction(actionJSON(t, events[0])); e != nil {
		t.Fatal(e)
	}
}

type restoreInterception struct {
	*changeoverPeer
	after func([]byte)
}

func (p *restoreInterception) Write(b []byte) (int, error) {
	n, e := p.changeoverPeer.Write(b)
	if p.after != nil {
		p.after(b)
	}
	return n, e
}
func TestCompleteRestoreStopsOnBackupRaceLifecycleFailureOrFinalReadbackMismatch(t *testing.T) {
	for _, kind := range []string{"backup-race", "begin-ack", "finalise-ack", "final-readback", "final-unavailable", "serial-change", "cancel-before-write"} {
		t.Run(kind, func(t *testing.T) {
			s, p := changeoverSession()
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			target := restoreFile(t, before.Data, "Arricchimento", "TipoIniezione", "4")
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			serialChanged := false
			peer := &restoreInterception{changeoverPeer: p}
			peer.after = func(b []byte) {
				if kind == "final-unavailable" && p.finalizations > 0 && b[0] == 8 && b[1] == 52 {
					p.rx.Reset()
					p.rx.Write([]byte{202, 1, 16, 219})
				}
				if kind == "begin-ack" && b[0] == 1 && b[1] == 0x11 {
					p.rx.Reset()
				}
				if kind == "finalise-ack" && b[0] == 1 && b[1] == 0x12 {
					p.rx.Reset()
				}
				if kind == "final-readback" && b[0] == 1 && b[1] == 0x12 {
					p.cylinders = 3
				}
				if kind == "serial-change" && b[0] == 1 && b[1] == 0x12 {
					serialChanged = true
				}
				if kind == "serial-change" && serialChanged && b[0] == 40 && b[1] == 0 {
					p.rx.Reset()
					payload := []byte("ANOTHER ECU SERIAL")
					reply := append([]byte{83, byte(len(payload))}, payload...)
					p.rx.Write(append(reply, protocol.Sum(reply)))
				}
			}
			s.client.Transport = peer
			_, e = s.RestoreConfiguration(ctx, before.Data, target, func(config.Readback, telemetry.ECUAction) (string, error) {
				if kind == "backup-race" {
					p.settings.Delay++
				}
				if kind == "cancel-before-write" {
					cancel()
				}
				return "backup.ml8", nil
			})
			if e == nil {
				t.Fatal("accepted failed restore")
			}
			if kind == "backup-race" || kind == "cancel-before-write" {
				if len(p.writes) != 0 || p.finalizations != 0 {
					t.Fatal("wrote after stale/cancelled backup")
				}
			} else {
				var fatal *FatalError
				if !errors.As(e, &fatal) || s.streamUsable {
					t.Fatal("failure left acquisition running", e)
				}
			}
		})
	}
}

func TestInjectorTypeRestoreVerifiesBothBytesAndRecordingEvidence(t *testing.T) {
	for _, failure := range []string{"", "hardware-readback", "hardware-restart", "hardware-restart-already-matched"} {
		t.Run(failure, func(t *testing.T) {
			s, p := changeoverSession()
			if failure == "hardware-restart-already-matched" {
				p.injectors[0] = 42
			}
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			target := restoreFile(t, before.Data, "Iniezione", "TipoIniettoreSoftware", "42")
			peer := &restoreInterception{changeoverPeer: p}
			peer.after = func(b []byte) {
				if failure == "hardware-readback" && b[0] == 0x12 && b[1] == 148 && b[2] == 0 {
					p.injectors[0] = 22
				}
				if (failure == "hardware-restart" || failure == "hardware-restart-already-matched") && b[0] == 1 && b[1] == 0x12 {
					p.injectors[0] = 22
				}
			}
			s.client.Transport = peer
			backed := false
			_, e = s.RestoreConfiguration(context.Background(), before.Data, target, func(_ config.Readback, a telemetry.ECUAction) (string, error) {
				if len(p.writes) != 0 || len(a.Writes) != 3 {
					t.Fatal("incomplete plan or write before backup")
				}
				backed = true
				return "backup.ml8", nil
			})
			if !backed {
				t.Fatal("missing backup")
			}
			if failure != "" {
				if e == nil || s.streamUsable {
					t.Fatal("hardware mismatch accepted", e)
				}
				return
			}
			if e != nil || p.injectors != [2]byte{42, 42} {
				t.Fatal("indexed pair restore failed", e)
			}
			if len(p.writes) != 3 || p.writes[0][0] != 0x12 || p.writes[0][1] != 148 || p.writes[0][2] != 1 || p.writes[1][2] != 0 {
				t.Fatal("incorrect native sequence", p.writes)
			}
			events := s.DrainInjectorActions()
			if len(events) != 1 || events[0].Result != "verified" {
				t.Fatal("missing verified event")
			}
			if _, e := telemetry.RecordingAction(actionJSON(t, events[0])); e != nil {
				t.Fatal("recording evidence invalid", e)
			}
			for i := len(events[0].Parameters) - 1; i >= 0; i-- {
				if events[0].Parameters[i].Record == 148 {
					events[0].Parameters[i].Hex = "162a"
					break
				}
			}
			if _, e := telemetry.RecordingAction(actionJSON(t, events[0])); e == nil {
				t.Fatal("incorrect final hardware evidence accepted")
			}

		})
	}
}

func TestPreInjectionRestoreBackupRestartAndAudit(t *testing.T) {
	for _, failure := range []string{"", "restart-value", "restart-unavailable"} {
		t.Run(failure, func(t *testing.T) {
			s, p := changeoverSession()
			raw := uint16(195)
			p.preInjection = &raw
			p.rpm = 900
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			target := restoreFile(t, before.Data, "PRERISCALDAMENTO_ADVANCED", "TemperaturaGas11", "20")
			peer := &restoreInterception{changeoverPeer: p}
			peer.after = func(b []byte) {
				if b[0] == 1 && b[1] == 0x12 {
					if failure == "restart-value" {
						raw = 195
					}
					if failure == "restart-unavailable" {
						p.preInjection = nil
					}
				}
			}
			s.client.Transport = peer
			backed := false
			after, e := s.RestoreConfiguration(context.Background(), before.Data, target, func(b config.Readback, a telemetry.ECUAction) (string, error) {
				if len(p.writes) != 0 || len(a.Writes) != 2 {
					t.Fatal("component write before backup or missing audit plan")
				}
				cmp, e := config.CompareConfigurations(before.Data, b.Data)
				if e != nil || len(cmp.Differences) != 0 {
					t.Fatal("backup baseline differs", e)
				}
				backed = true
				return "backup.ml8", nil
			})
			if !backed {
				t.Fatal("missing durable backup")
			}
			if failure != "" {
				if e == nil || s.streamUsable {
					t.Fatal("component restart failure accepted", e)
				}
				return
			}
			if e != nil || raw != 141 || p.finalizations != 1 {
				t.Fatal("component lifecycle failed", raw, e)
			}
			cmp, e := config.CompareConfigurations(after.Data, target)
			if e != nil || len(cmp.Differences) != 0 {
				t.Fatal("complete component readback differs", e)
			}
			events := s.DrainInjectorActions()
			if len(events) != 1 || events[0].Result != "verified" {
				t.Fatal("missing verified component audit")
			}
			if _, e := telemetry.RecordingAction(actionJSON(t, events[0])); e != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestSensorMigrationBackupHiddenDependencyAndCanonicalBankReadback(t *testing.T) {
	for _, failure := range []string{"", "restart-bank", "restart-component", "backup-selector-race"} {
		t.Run(failure, func(t *testing.T) {
			s, p := changeoverSession()
			raw := uint16(141)
			p.preInjection = &raw
			p.bankCorrections = []byte{250, 251, 252, 253, 254, 255, 0, 1, 2, 3, 4, 5}
			originalBank := append([]byte(nil), p.bankCorrections...)
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			target, e := config.EditSensorSetup(before.Data, "reducer", 2)
			if e != nil {
				t.Fatal(e)
			}
			peer := &restoreInterception{changeoverPeer: p}
			peer.after = func(b []byte) {
				if b[0] == 1 && b[1] == 0x12 {
					if failure == "restart-bank" {
						p.bankCorrections[4]++
					}
					if failure == "restart-component" {
						raw = 141
					}
				}
			}
			s.client.Transport = peer
			backed := false
			after, e := s.RestoreConfiguration(context.Background(), before.Data, target, func(data config.Readback, a telemetry.ECUAction) (string, error) {
				if len(p.writes) != 0 {
					t.Fatal("write before backup")
				}
				backed = true
				if failure == "backup-selector-race" {
					p.sensor = 1
				}
				return "backup.ml8", nil
			})
			if !backed {
				t.Fatal("missing sensor backup")
			}
			if failure != "" {
				if e == nil {
					t.Fatal("sensor restore failure accepted", failure)
				}
				if failure == "backup-selector-race" && len(p.writes) != 0 {
					t.Fatal("writes after stale backup")
				}
				return
			}
			if e != nil || p.sensor != 2 || raw != 88 || !bytes.Equal(originalBank, p.bankCorrections) {
				t.Fatal("sensor migration changed bank trims or missed hidden component", e, p.sensor, raw, p.bankCorrections)
			}
			if len(p.writes) != 4 || p.writes[0][1] != 134 || p.writes[1][1] != 158 || p.writes[2][1] != 241 {
				t.Fatal("incorrect canonical sensor/core/component order", p.writes)
			}
			cmp, e := config.CompareRestoreConfigurations(after.Data, target, after.Reads)
			if e != nil {
				t.Fatal(e)
			}
			for _, d := range cmp.Differences {
				if !d.Unavailable {
					t.Fatal("sensor file readback mismatch", d)
				}
			}
			events := s.DrainInjectorActions()
			if len(events) != 1 || events[0].Result != "verified" {
				t.Fatal("missing sensor restore audit")
			}
			if _, e := telemetry.RecordingAction(actionJSON(t, events[0])); e != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestSelectedCurveChangeoverUsesBackupAndFullReadback(t *testing.T) {
	for _, gas := range []byte{0, 1, 2} {
		t.Run(fmt.Sprint(gas), func(t *testing.T) {
			s, p := changeoverSession()
			p.sensor = 2 | gas<<5
			p.settings = temperatureSettings(117)
			before, e := s.InspectConfiguration(context.Background(), "before.ml8")
			if e != nil {
				t.Fatal(e)
			}
			target, e := config.EditChangeoverSetup(before.Data, config.ChangeoverEdit{Speed: 1600, Delay: 30, Temperature: func() *int { v := 80; return &v }()})
			if e != nil {
				t.Fatal(e)
			}
			backed := false
			after, e := s.RestoreConfiguration(context.Background(), before.Data, target, func(config.Readback, telemetry.ECUAction) (string, error) {
				if len(p.writes) != 0 {
					t.Fatal("changeover write before backup")
				}
				backed = true
				return "backup.ml8", nil
			})
			if e != nil || !backed || len(p.writes) != 2 || p.writes[0][1] != 15 || p.writes[1][1] != 30 {
				t.Fatal("selected changeover lifecycle failed", e, p.writes)
			}
			cmp, e := config.CompareRestoreConfigurations(after.Data, target, after.Reads)
			if e != nil || len(cmp.Differences) != 0 {
				t.Fatal("full selected changeover readback differs", e, cmp)
			}
			events := s.DrainInjectorActions()
			if len(events) != 1 || events[0].Result != "verified" {
				t.Fatal("missing changeover restore audit")
			}
			if _, e := telemetry.RecordingAction(actionJSON(t, events[0])); e != nil {
				t.Fatal(e)
			}
		})
	}
	s, p := changeoverSession()
	p.sensor = 32
	p.settings = temperatureSettings(117)
	before, e := s.InspectConfiguration(context.Background(), "before.ml8")
	if e != nil {
		t.Fatal(e)
	}
	temperature := 80
	target, e := config.EditChangeoverSetup(before.Data, config.ChangeoverEdit{Speed: 1600, Delay: 30, Temperature: &temperature})
	if e != nil {
		t.Fatal(e)
	}
	_, e = s.RestoreConfiguration(context.Background(), before.Data, target, func(config.Readback, telemetry.ECUAction) (string, error) { p.sensor = 64; return "backup.ml8", nil })
	if e == nil || len(p.writes) != 0 {
		t.Fatal("sensor changed during backup without invalidating temperature draft", e)
	}
}
