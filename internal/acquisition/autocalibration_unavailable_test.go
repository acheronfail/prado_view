package acquisition

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

func fittedCalibrationFeatures(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("../autocalibration/testdata/fitted-capabilities.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Transactions []struct {
			Request string `json:"request_hex"`
			Payload string `json:"payload_hex"`
		}
	}
	if err = json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, tc := range fixture.Transactions {
		if tc.Request == "28c2ea" {
			b, err := hex.DecodeString(tc.Payload)
			if err != nil {
				t.Fatal(err)
			}
			return b
		}
	}
	t.Fatal("no captured194")
	return nil
}
func TestBasicCalibrationFittedUnavailableAdvancedMode(t *testing.T) {
	s, p, _ := basicCalibrationSession(t)
	p.modeRejection = []byte{16}
	p.features = fittedCalibrationFeatures(t)
	before, err := s.InspectConfiguration(context.Background(), "before.ml8")
	if err != nil {
		t.Fatal(err)
	}
	backed := false
	_, err = s.RunBasicCalibration(context.Background(), before.Data, func(backup config.Readback, event telemetry.ECUAction) (string, error) {
		if len(p.commands) != 0 {
			t.Fatal("command before backup")
		}
		cmp, e := config.CompareConfigurations(backup.Data, before.Data)
		if e != nil || len(cmp.Differences) != 0 {
			t.Fatal("bad backup", e)
		}
		backed = true
		return "before-basic.ml8", nil
	}, nil)
	if err != nil || !backed || len(p.commands) < 2 || p.commands[0] != "start" || p.commands[len(p.commands)-1] != "finalise" {
		t.Fatal("fitted native basic path blocked", err, p.commands)
	}
	action := s.actions[len(s.actions)-1]
	if len(action.CalibrationModeRejections) != 2 || action.Result != "verified" {
		t.Fatal("unavailable probe evidence missing")
	}
	for _, r := range action.Parameters {
		if r.Record == 217 {
			t.Fatal("synthesized successful runtime mode")
		}
	}
	raw, e := json.Marshal(action)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = telemetry.RecordingAction(raw); e != nil {
		t.Fatal("recorded fallback invalid", e)
	}
	if !bytes.Equal(p.modeRejection, []byte{16}) || !bytes.Equal(p.features, fittedCalibrationFeatures(t)) {
		t.Fatal("changed unavailable/capability state")
	}
}
func TestBasicCalibrationUnavailableModeRequiresFreshConsistentCapabilities(t *testing.T) {
	for _, kind := range []string{"advanced_capability", "missing_capabilities", "short_capabilities", "other_negative", "short_success", "changed_after_backup", "other_profile"} {
		t.Run(kind, func(t *testing.T) {
			s, p, _ := basicCalibrationSession(t)
			p.modeRejection = []byte{16}
			p.features = fittedCalibrationFeatures(t)
			before, err := s.InspectConfiguration(context.Background(), "before.ml8")
			if err != nil {
				t.Fatal(err)
			}

			switch kind {
			case "advanced_capability":
				p.features[9] |= 8
			case "missing_capabilities":
				p.features = nil
			case "short_capabilities":
				p.features = p.features[:29]
			case "other_negative":
				p.modeRejection = []byte{17}
			case "short_success":
				p.modeRejection = nil
				p.mode = p.mode[:9]
			case "other_profile":
				s.identification = "00000000"
			}
			_, err = s.RunBasicCalibration(context.Background(), before.Data, func(config.Readback, telemetry.ECUAction) (string, error) {
				if kind == "changed_after_backup" {
					p.features[9] |= 8
				}
				return "before-basic.ml8", nil
			}, nil)
			if err == nil || len(p.commands) != 0 || len(p.writes) != 0 {
				t.Fatal("uncertain basic preflight allowed commands", kind, err, p.commands)
			}
		})
	}
}
