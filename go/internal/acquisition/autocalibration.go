package acquisition

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"aeb.local/client/internal/autocalibration"
	"aeb.local/client/internal/config"
	"aeb.local/client/internal/protocol"
	"aeb.local/client/internal/telemetry"
)

type CalibrationProgress struct {
	Sample  *telemetry.Snapshot     `json:"-"`
	Stage   string                  `json:"stage"`
	Percent int                     `json:"percent"`
	Status  *autocalibration.Status `json:"status,omitempty"`
}

// RunBasicCalibration runs synchronously on the exclusive acquisition owner.
// The GUI queues this workflow; it never opens a second reader. Advanced acquisition is a
// separate workflow. No restart, reset, rollback or uncertain command retry is
// inferred from AEB's error messages or percentage display.
func (s *Session) RunBasicCalibration(ctx context.Context, expected []byte, preserve func(config.Readback, telemetry.ECUAction) (string, error), progress func(CalibrationProgress)) (result config.Readback, err error) {
	event := telemetry.ECUAction{Kind: "calibration_action", Operation: "basic_calibration", Time: s.clock(), Result: "rejected"}
	defer func() {
		if err != nil {
			if event.WriteAttempted && event.Result != "cancelled" && event.Result != "failed" {
				event.Result = "unverified"
				if s.streamUsable {
					err = s.failControl(err)
				}
			}
			event.Error = err.Error()
		}
		if event.Result == "verified" {
			completed := s.clock()
			event.CompletedAt = &completed
		}
		s.actions = append(s.actions, event)
	}()
	report := func(stage string, percent int, status *autocalibration.Status) {
		if progress != nil {
			if status != nil {
				observed := *status
				status = &observed
			}
			progress(CalibrationProgress{Stage: stage, Percent: percent, Status: status})
		}
	}
	if !s.CanSaveConfiguration() || preserve == nil {
		return result, fmt.Errorf("calibration requires an exclusive supported session and a complete saved backup")
	}
	if _, err = config.OpenDocument(expected); err != nil {
		return
	}
	if err = s.basicCalibrationPreflight(ctx, &event); err != nil {
		return
	}
	report("Backing up configuration", 0, nil)
	before, e := s.InspectConfiguration(ctx, "GasScope-before-calibration.ml8")
	if e != nil {
		return result, e
	}
	if err = unchangedConfiguration(expected, before.Data); err != nil {
		return
	}
	serial, e := s.client.ReadParameter(0, -1, -1, true)
	if e != nil {
		return result, s.failControl(e)
	}
	if len(serial) == 0 {
		return result, fmt.Errorf("cannot verify ECU serial number")
	}
	prepared := event
	prepared.Result = "prepared"
	event.Backup, err = preserve(before, prepared)
	if err != nil {
		return result, fmt.Errorf("save calibration backup: %w", err)
	}
	if event.Backup == "" {
		return result, fmt.Errorf("calibration backup was not saved")
	}
	fresh, e := s.InspectConfiguration(ctx, "GasScope-before-calibration.ml8")
	if e != nil {
		return result, e
	}
	if err = unchangedConfiguration(before.Data, fresh.Data); err != nil {
		return
	}
	if err = s.basicCalibrationPreflight(ctx, &event); err != nil {
		return
	}
	if err = s.verifyCalibrationIdentity(serial); err != nil {
		return
	}
	if err = ctx.Err(); err != nil {
		return
	}
	event.Result = "unverified"
	event.WriteAttempted = true
	if err = s.calibrationCommand(&event, "start", s.client.RequestCalibrationStart); err != nil {
		return
	}
	event.Started = true
	event.Acknowledged = true
	ctx, stopTimer := context.WithTimeout(ctx, 10*time.Minute)
	defer stopTimer()
	// Ten minutes at 4Hz is a bounded operating window, not a firmware timeout.
	// The UI can cancel earlier; no percentage is fabricated while waiting.
	for poll := 0; poll < 2400; poll++ {
		if e = ctx.Err(); e != nil {
			result, err = s.finishBasicCalibration(context.WithoutCancel(ctx), serial, &event, false, report)
			if err == nil {
				event.Result = "cancelled"
				if errors.Is(e, context.DeadlineExceeded) {
					event.Result = "failed"
				}
				err = e
			}
			return
		}
		// AEB's display timer reads live packets before its calibration-status
		// poll. Keep the same reader on this owner, including existing diagnosis
		// cadence and engineering conversions; never create a parallel sampler.
		sample, e := s.Next(ctx)
		if e != nil {
			if (e == context.Canceled || e == context.DeadlineExceeded) && s.streamUsable {
				continue
			}
			return result, s.failControl(e)
		}
		if progress != nil {
			progress(CalibrationProgress{Sample: &sample})
		}
		if ctx.Err() != nil {
			continue
		}
		raw, e := s.client.ReadCalibrationStatus()
		if e != nil {
			return result, s.failControl(e)
		}
		event.CalibrationPolls = append(event.CalibrationPolls, telemetry.CalibrationPoll{Time: s.clock(), Hex: hex.EncodeToString(raw)})
		status, e := autocalibration.DecodeStatus(raw)
		if e != nil {
			// The frame is aligned, but this stage is unknown. Stop through the
			// established cancellation path; retain the original parse error.
			result, err = s.finishBasicCalibration(context.WithoutCancel(ctx), serial, &event, false, report)
			if err == nil {
				event.Result = "failed"
				err = e
			}
			return
		}
		report("Calibrating", status.Progress, &status)
		if status.Phase == autocalibration.Faulted {
			// Native fault dispatch exits without another stop/finalise command.
			// Do not reset the ECU or guess which partial settings were changed.
			event.Result = "failed"
			return result, &autocalibration.FaultError{Status: status}
		}
		if e = ctx.Err(); e != nil {
			continue
		}
		if status.Phase == autocalibration.NeedsFinalising {
			result, err = s.finishBasicCalibration(context.WithoutCancel(ctx), serial, &event, true, report)
			if err == nil {
				event.Result = "verified"
				report("Completed", 100, &status)
			}
			return
		}
		s.fuelPause(250 * time.Millisecond)
	}
	result, err = s.finishBasicCalibration(context.WithoutCancel(ctx), serial, &event, false, report)
	if err == nil {
		event.Result = "failed"
		err = fmt.Errorf("calibration exceeded its ten-minute operating window")
	}
	return
}

func (s *Session) calibrationCommand(event *telemetry.ECUAction, operation string, send func() ([]byte, error)) error {
	i := len(event.CalibrationCommands)
	event.CalibrationCommands = append(event.CalibrationCommands, telemetry.CalibrationCommand{Operation: operation, Time: s.clock()})
	reply, err := send()
	event.CalibrationCommands[i].ReplyHex = hex.EncodeToString(reply)
	if err != nil {
		return s.failControl(err)
	}
	event.CalibrationCommands[i].Acknowledged = true
	return nil
}

func (s *Session) basicCalibrationPreflight(ctx context.Context, event *telemetry.ECUAction) error {
	if err := s.configurationPreflight(ctx, event, true); err != nil {
		return err
	}
	// Native enum217/row0 reads the cache filled from vector217. Bit0 means
	// advanced calibration is active; never run basic calibration over it.
	mode, err := s.client.ReadParameter(217, -1, -1, true)
	if err != nil {
		var status *protocol.StatusError
		if errors.As(err, &status) && status.Status == 0xca && bytes.Equal(status.Payload, []byte{0x10}) {
			event.CalibrationModeRejections = append(event.CalibrationModeRejections, telemetry.CalibrationModeRejection{Time: s.clock(), Status: status.Status, PayloadHex: hex.EncodeToString(status.Payload)})
			if s.identification != "0038340b" || s.client.Version != 0 {
				return fmt.Errorf("unverified ECU profile for unavailable calibration mode")
			}
			features, e := s.client.ReadParameter(194, -1, -1, true)
			if e != nil {
				return s.failControl(fmt.Errorf("read calibration capabilities: %w", e))
			}
			event.Parameters = append(event.Parameters, telemetry.Parameter{Record: 194, Vector: true, Time: s.clock(), Hex: hex.EncodeToString(features)})
			capabilities, e := autocalibration.DecodeCapabilities(features)
			if e != nil {
				return s.failControl(e)
			}
			if capabilities.UsesAdvancedResetCommand {
				return fmt.Errorf("advanced calibration capability conflicts with unavailable runtime mode")
			}
			// AEB's native eligibility helper disables the advanced path on this
			// aligned unavailable reply. A separate fresh194 check corroborates the
			// captured ordinary profile; no missing mode bytes are synthesized.
			return ctx.Err()
		}
		return s.failControl(err)
	}
	event.Parameters = append(event.Parameters, telemetry.Parameter{Record: 217, Vector: true, Time: s.clock(), Hex: hex.EncodeToString(mode)})
	runtimeMode, err := autocalibration.DecodeRuntimeMode(mode)
	if err != nil {
		return err
	}
	if runtimeMode.AdvancedActive {
		return fmt.Errorf("finish advanced calibration in AEB before starting basic calibration")
	}
	return ctx.Err()
}

func (s *Session) finishBasicCalibration(ctx context.Context, serial []byte, event *telemetry.ECUAction, finalise bool, report func(string, int, *autocalibration.Status)) (config.Readback, error) {
	var empty config.Readback
	if finalise {
		report("Saving calibration", 95, nil)
		if err := s.calibrationCommand(event, "finalise", s.client.RequestCalibrationFinalise); err != nil {
			return empty, err
		}
		event.Finalized = true
	} else {
		report("Stopping calibration", 0, nil)
		if err := s.calibrationCommand(event, "stop", s.client.RequestCalibrationStop); err != nil {
			return empty, err
		}
	}
	s.fuelPause(3 * time.Second)
	// Native reconnect helper first disconnects. The captured negative disconnect
	// status96 with empty payload is expected and fully consumed.
	if err := s.client.Disconnect(); err != nil {
		var status *protocol.StatusError
		if !errors.As(err, &status) || status.Status != 0x96 || len(status.Payload) != 0 {
			return empty, s.failControl(err)
		}
	}
	s.fuelPause(800 * time.Millisecond)
	report("Reconnecting to ECU", 95, nil)
	if err := s.client.ReconnectConfiguration(); err != nil {
		return empty, s.failControl(err)
	}
	ready := false
	readyCtx, stopReadinessTimer := context.WithTimeout(ctx, 30*time.Second)
	defer stopReadinessTimer()
	for i := 0; i <= 60; i++ {
		v, err := s.controlRead(readyCtx, 2, false, 1, event)
		if err != nil {
			return empty, err
		}
		if v[0] == 0xac {
			ready = true
			break
		}
		if i < 60 {
			s.fuelPause(500 * time.Millisecond)
		}
	}
	if !ready {
		return empty, fmt.Errorf("ECU did not become ready after calibration")
	}
	if err := s.verifyCalibrationIdentity(serial); err != nil {
		return empty, err
	}
	event.Reconnected = true
	report("Verifying configuration", 95, nil)
	after, err := s.InspectConfiguration(ctx, "GasScope-calibration.ml8")
	if err != nil {
		return empty, err
	}
	verify, err := s.InspectConfiguration(ctx, "GasScope-calibration.ml8")
	if err != nil {
		return empty, err
	}
	if err = unchangedConfiguration(after.Data, verify.Data); err != nil {
		return empty, fmt.Errorf("calibration readback did not stabilise: %w", err)
	}
	if len(after.Reads) != len(verify.Reads) {
		return empty, fmt.Errorf("calibration readback availability changed")
	}
	for i, a := range after.Reads {
		b := verify.Reads[i]
		if a.Query != b.Query || a.Available != b.Available || !bytes.Equal(a.Data, b.Data) {
			return empty, fmt.Errorf("calibration readback changed at record %d", a.Record)
		}
	}
	digest := sha256.Sum256(verify.Data)
	event.CalibrationReadbackSHA256 = hex.EncodeToString(digest[:])
	// Refresh the shared engineering context after ECU-computed map changes.
	if s.calibration != nil {
		for i, p := range s.calibration.Parameters {
			data, err := s.client.ReadParameter(p.Record, -1, -1, p.Vector)
			if err != nil {
				return empty, s.failControl(err)
			}
			s.calibration.Parameters[i].Hex = hex.EncodeToString(data)
			s.calibration.Parameters[i].Time = s.clock()
		}
	}
	s.diagnosis = nil
	s.diagnosisAt = time.Time{}
	return verify, nil
}

func (s *Session) verifyCalibrationIdentity(serial []byte) error {
	id, err := s.client.Identify()
	if err != nil {
		return s.failControl(err)
	}
	if hex.EncodeToString(id) != s.identification {
		return s.failControl(fmt.Errorf("ECU identification changed during calibration"))
	}
	back, err := s.client.ReadParameter(0, -1, -1, true)
	if err != nil {
		return s.failControl(err)
	}
	if !bytes.Equal(serial, back) {
		return s.failControl(fmt.Errorf("ECU serial number changed during calibration"))
	}
	return nil
}
