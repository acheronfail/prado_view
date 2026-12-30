package telemetry

import (
	"encoding/hex"
	"fmt"

	"github.com/acheronfail/prado_view/internal/autocalibration"
)

func validateCalibrationAction(a ECUAction) error {
	bad := func() error { return fmt.Errorf("invalid calibration action evidence") }
	if a.Operation != "basic_calibration" {
		return bad()
	}
	if len(a.CalibrationModeRejections) > 0 {
		var latest *Parameter
		for i := range a.Parameters {
			p := &a.Parameters[i]
			if p.Record == 194 && p.Vector {
				latest = p
			}
		}
		for _, rejection := range a.CalibrationModeRejections {
			if rejection.Time.IsZero() || rejection.Status != 0xca || rejection.PayloadHex != "10" {
				return bad()
			}
			if a.WriteAttempted || a.Result == "prepared" {
				if latest == nil || latest.Time.IsZero() || latest.Time.Before(rejection.Time) {
					return bad()
				}
				raw, err := hex.DecodeString(latest.Hex)
				if err != nil {
					return bad()
				}
				capabilities, err := autocalibration.DecodeCapabilities(raw)
				if err != nil || capabilities.UsesAdvancedResetCommand {
					return bad()
				}
			}
		}
	}
	switch a.Result {
	case "prepared", "verified", "unverified", "rejected", "cancelled", "failed":
	default:
		return bad()
	}
	if (a.Result == "prepared" || a.WriteAttempted) && a.Backup == "" {
		return bad()
	}
	if !a.WriteAttempted {
		if a.Started || a.Finalized || a.Reconnected || len(a.CalibrationCommands) > 0 || len(a.CalibrationPolls) > 0 || a.CalibrationReadbackSHA256 != "" || a.Result != "prepared" && a.Result != "rejected" {
			return bad()
		}
		return nil
	}
	commands := a.CalibrationCommands
	if a.Result == "rejected" || a.Result == "prepared" {
		return bad()
	}
	if len(commands) < 1 || len(commands) > 2 || commands[0].Operation != "start" {
		return bad()
	}
	for i, c := range commands {
		data, err := hex.DecodeString(c.ReplyHex)
		if c.Time.IsZero() || err != nil || len(data) > 2 || i == 1 && c.Operation != "stop" && c.Operation != "finalise" {
			return bad()
		}
	}
	if a.Started != commands[0].Acknowledged || a.Acknowledged != a.Started {
		return bad()
	}
	if !a.Started && (len(commands) > 1 || len(a.CalibrationPolls) > 0) {
		return bad()
	}
	finalised := len(commands) == 2 && commands[1].Operation == "finalise" && commands[1].Acknowledged
	if a.Finalized != finalised {
		return bad()
	}
	var last autocalibration.Status
	var lastErr error
	for _, p := range a.CalibrationPolls {
		raw, err := hex.DecodeString(p.Hex)
		if p.Time.IsZero() || err != nil || len(raw) != 5 {
			return bad()
		}
		last, lastErr = autocalibration.DecodeStatus(raw)
		if a.Result == "verified" && (lastErr != nil || last.Phase == autocalibration.Faulted) {
			return bad()
		}
	}
	if a.CalibrationReadbackSHA256 != "" {
		digest, err := hex.DecodeString(a.CalibrationReadbackSHA256)
		if err != nil || len(digest) != 32 || !a.Reconnected {
			return bad()
		}
	}
	if a.Result == "verified" || a.Result == "cancelled" {
		if a.Result == "verified" && (a.CompletedAt == nil || a.CompletedAt.IsZero() || a.CompletedAt.Before(a.Time)) {
			return bad()
		}
		if !a.Started || !a.Reconnected || a.CalibrationReadbackSHA256 == "" || len(commands) != 2 || !commands[1].Acknowledged {
			return bad()
		}
		if a.Result == "verified" && (!a.Finalized || len(a.CalibrationPolls) == 0 || lastErr != nil || last.Phase != autocalibration.NeedsFinalising) {
			return bad()
		}
		if a.Result == "cancelled" && (a.Finalized || commands[1].Operation != "stop") {
			return bad()
		}
	}
	return nil
}
