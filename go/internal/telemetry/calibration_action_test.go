package telemetry

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestCalibrationRecordingRequiresCompletionEvidence(t *testing.T) {
	now := time.Now().UTC()
	valid := ECUAction{Kind: "calibration_action", Operation: "basic_calibration", Time: now, Backup: "before.ml8", Result: "verified", Started: true, Acknowledged: true, WriteAttempted: true, Finalized: true, Reconnected: true,
		CompletedAt:               &now,
		CalibrationReadbackSHA256: strings.Repeat("ab", 32),
		CalibrationCommands:       []CalibrationCommand{{Operation: "start", Time: now, Acknowledged: true}, {Operation: "finalise", Time: now, Acknowledged: true}},
		CalibrationPolls:          []CalibrationPoll{{Time: now, Hex: "0c00000000"}},
	}
	encode := func(a ECUAction) []byte {
		b, e := json.Marshal(a)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	if _, err := RecordingAction(encode(valid)); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*ECUAction){
		"no_completion_time":       func(a *ECUAction) { a.CompletedAt = nil },
		"no_backup":                func(a *ECUAction) { a.Backup = "" },
		"missing_finalise":         func(a *ECUAction) { a.Finalized = false },
		"no_reconnect":             func(a *ECUAction) { a.Reconnected = false },
		"missing_readback":         func(a *ECUAction) { a.CalibrationReadbackSHA256 = "" },
		"invalid_readback_hash":    func(a *ECUAction) { a.CalibrationReadbackSHA256 = "bad" },
		"not_started":              func(a *ECUAction) { a.Started = false },
		"no_write_attempt":         func(a *ECUAction) { a.WriteAttempted = false },
		"unacknowledged_start":     func(a *ECUAction) { a.CalibrationCommands[0].Acknowledged = false },
		"unacknowledged_finalise":  func(a *ECUAction) { a.CalibrationCommands[1].Acknowledged = false },
		"unknown_command":          func(a *ECUAction) { a.CalibrationCommands[1].Operation = "reset" },
		"repeated_start":           func(a *ECUAction) { a.CalibrationCommands[1].Operation = "start" },
		"oversized_reply":          func(a *ECUAction) { a.CalibrationCommands[0].ReplyHex = "000000" },
		"no_terminal_poll":         func(a *ECUAction) { a.CalibrationPolls = nil },
		"incomplete_poll":          func(a *ECUAction) { a.CalibrationPolls[0].Hex = "0c00" },
		"not_terminal":             func(a *ECUAction) { a.CalibrationPolls[0].Hex = "0b00000000" },
		"terminal_with_fault":      func(a *ECUAction) { a.CalibrationPolls[0].Hex = "0c01000000" },
		"unknown_terminal":         func(a *ECUAction) { a.CalibrationPolls[0].Hex = "ff00000000" },
		"cancelled_after_finalise": func(a *ECUAction) { a.Result = "cancelled" },
		"rejected_after_start":     func(a *ECUAction) { a.Result = "rejected" },
	} {
		t.Run(name, func(t *testing.T) {
			var a ECUAction
			if err := json.Unmarshal(encode(valid), &a); err != nil {
				t.Fatal(err)
			}
			mutate(&a)
			if _, err := RecordingAction(encode(a)); err == nil {
				t.Fatal("accepted incomplete calibration evidence")
			}
		})
	}
}
