package gui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/acheronfail/prado_view/internal/acquisition"
	"github.com/acheronfail/prado_view/internal/autocalibration"
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

func (d *demo) RunBasicCalibration(ctx context.Context, expected []byte, preserve func(config.Readback, telemetry.ECUAction) (string, error), progress func(acquisition.CalibrationProgress)) (result config.Readback, err error) {
	event := telemetry.ECUAction{Kind: "calibration_action", Operation: "basic_calibration", Time: time.Now().UTC(), Result: "rejected", Simulated: true}
	defer func() {
		if err != nil {
			event.Error = err.Error()
		}
		if event.Result == "verified" {
			completed := time.Now().UTC()
			event.CompletedAt = &completed
		}
		d.actions = append(d.actions, event)
	}()
	if err = ctx.Err(); err != nil {
		return
	}
	if d.check.Mask != 0 || preserve == nil {
		return result, fmt.Errorf("finish injector overrides before calibrating")
	}
	before, e := d.InspectConfiguration(ctx, "demo.ml8")
	if e != nil {
		return result, e
	}
	cmp, e := config.CompareConfigurations(expected, before.Data)
	if e != nil {
		return result, e
	}
	if len(cmp.Differences) > 0 {
		return result, fmt.Errorf("demo settings changed; read the ECU again")
	}
	prepared := event
	prepared.Result = "prepared"
	event.Backup, err = preserve(before, prepared)
	if err != nil {
		return
	}
	if event.Backup == "" {
		return result, fmt.Errorf("calibration backup was not saved")
	}
	if err = ctx.Err(); err != nil {
		return
	}
	event.WriteAttempted = true
	event.Started = true
	event.Acknowledged = true
	event.CalibrationCommands = append(event.CalibrationCommands, telemetry.CalibrationCommand{Operation: "start", Time: time.Now().UTC(), Acknowledged: true})
sampling:
	for _, stage := range []byte{0, 2, 3, 6, 10, 12} {
		for round := 0; round < 3; round++ {
			sample, e := d.Next(ctx)
			if e != nil {
				if ctx.Err() != nil {
					break sampling
				}
				event.Result = "unverified"
				return result, e
			}
			if progress != nil {
				progress(acquisition.CalibrationProgress{Sample: &sample})
			}
			if ctx.Err() != nil {
				break sampling
			}
			status, _ := autocalibration.DecodeStatus([]byte{stage, 0, 0, 0, 0})
			event.CalibrationPolls = append(event.CalibrationPolls, telemetry.CalibrationPoll{Time: time.Now().UTC(), Hex: hex.EncodeToString(status.Raw[:])})
			if progress != nil {
				progress(acquisition.CalibrationProgress{Stage: "Calibrating", Percent: status.Progress, Status: &status})
			}
			if stage == 12 {
				break sampling
			}
			timer := time.NewTimer(200 * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
			case <-timer.C:
			}
			if ctx.Err() != nil {
				break sampling
			}
		}
	}

	operation := "finalise"
	if ctx.Err() != nil {
		operation = "stop"
		event.Result = "cancelled"
		err = ctx.Err()
	} else {
		event.Finalized = true
		event.Result = "verified"
	}
	if progress != nil {
		label := "Saving calibration"
		if operation == "stop" {
			label = "Stopping calibration"
		}
		progress(acquisition.CalibrationProgress{Stage: label, Percent: 95})
	}
	event.CalibrationCommands = append(event.CalibrationCommands, telemetry.CalibrationCommand{Operation: operation, Time: time.Now().UTC(), Acknowledged: true})
	event.Reconnected = true
	result, e = d.InspectConfiguration(context.WithoutCancel(ctx), "demo.ml8")
	if e != nil {
		event.Result = "unverified"
		return result, e
	}
	digest := sha256.Sum256(result.Data)
	event.CalibrationReadbackSHA256 = hex.EncodeToString(digest[:])
	return
}
