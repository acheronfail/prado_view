package acquisition

import (
	"aeb.local/client/internal/autocalibration"
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"aeb.local/client/internal/config"
	"aeb.local/client/internal/protocol"
	"aeb.local/client/internal/telemetry"
)

type calibrationPeer struct {
	*changeoverPeer
	commands        []string
	statuses        [][]byte
	polls           int
	mode            []byte
	ready           byte
	lose            string
	done            bool
	serialChanged   bool
	identityChanged bool
	unstable        bool
	postReads       int
	onFinalise      func()
}

func (p *calibrationPeer) reply(b, payload []byte) (int, error) {
	r := append([]byte{0x53, byte(len(payload))}, payload...)
	p.rx.Write(append(r, protocol.Sum(r)))
	return len(b), nil
}
func (p *calibrationPeer) Write(b []byte) (int, error) {
	if b[0] == 0 && b[1] >= 0x13 && b[1] <= 0x15 {
		op := map[byte]string{0x13: "start", 0x14: "poll", 0x15: "stop"}[b[1]]
		p.commands = append(p.commands, op)
		if p.lose == op {
			return len(b), nil
		}
		if op == "stop" {
			p.done = true
		}
		if op == "poll" {
			i := p.polls
			if i >= len(p.statuses) {
				i = len(p.statuses) - 1
			}
			p.polls++
			return p.reply(b, p.statuses[i])
		}
		return p.reply(b, []byte{0, 0})
	}
	if b[0] == 1 && b[1] == 0x12 {
		p.commands = append(p.commands, "finalise")
		if p.lose == "finalise" {
			return len(b), nil
		}
		p.done = true
		if p.onFinalise != nil {
			p.onFinalise()
		}
		return p.reply(b, []byte{0, 0})
	}
	if b[0] == 40 && b[1] == 217 {
		return p.reply(b, p.mode)
	}
	if b[0] == 8 && b[1] == 2 {
		return p.reply(b, []byte{p.ready})
	}
	if b[0] == 0 && b[1] == 2 && p.identityChanged {
		return p.reply(b, []byte{0, 0x39, 0x34, 0xb})
	}
	if b[0] == 40 && b[1] == 0 && p.serialChanged {
		return p.reply(b, []byte("OTHER ECU SERIAL"))
	}
	if b[0] == 8 && b[1] == 17 && p.done {
		p.postReads++
		if p.unstable && p.postReads == 2 {
			p.settings.Delay++
		}
	}
	return p.changeoverPeer.Write(b)
}

func basicCalibrationSession(t *testing.T) (*Session, *calibrationPeer, []byte) {
	t.Helper()
	s, base := changeoverSession()
	p := &calibrationPeer{changeoverPeer: base, mode: make([]byte, 10), ready: 0xac, statuses: [][]byte{{0, 0, 0, 0, 0}, {2, 0, 0, 0, 0}, {12, 0, 0, 0, 0}}}
	s.port = p
	s.client.Transport = p
	before, err := s.InspectConfiguration(context.Background(), "before.ml8")
	if err != nil {
		t.Fatal(err)
	}
	return s, p, before.Data
}

func TestBasicCalibrationOwnerBacksUpFinalisesAndVerifies(t *testing.T) {
	s, p, before := basicCalibrationSession(t)
	backed := false
	var stages []CalibrationProgress
	back, err := s.RunBasicCalibration(context.Background(), before, func(data config.Readback, a telemetry.ECUAction) (string, error) {
		if len(p.commands) != 0 || a.Operation != "basic_calibration" || a.Result != "prepared" || a.WriteAttempted {
			t.Fatal("command before backup", a, p.commands)
		}
		if err := unchangedConfiguration(before, data.Data); err != nil {
			t.Fatal(err)
		}
		backed = true
		return "before-calibration.ml8", nil
	}, func(p CalibrationProgress) { stages = append(stages, p) })
	if err != nil || !backed || len(back.Data) == 0 || !s.streamUsable {
		t.Fatal(err, backed, s.streamUsable)
	}
	if strings.Join(p.commands, ",") != "start,poll,poll,poll,finalise" {
		t.Fatal(p.commands)
	}
	if len(p.writes) != 0 {
		t.Fatal("unexpected configuration writes", p.writes)
	}
	for _, stage := range stages[:len(stages)-1] {
		if stage.Percent >= 100 {
			t.Fatal("premature completion", stage)
		}
	}
	if last := stages[len(stages)-1]; last.Stage != "Completed" || last.Percent != 100 {
		t.Fatal(last)
	}
	actions := s.DrainInjectorActions()
	if len(actions) != 1 || actions[0].Result != "verified" || !actions[0].Reconnected || actions[0].CalibrationReadbackSHA256 == "" {
		t.Fatal(actions)
	}
	if _, err := telemetry.RecordingAction(actionJSON(t, actions[0])); err != nil {
		t.Fatal(err)
	}
}

func TestBasicCalibrationPreventsCommandsBeforeValidBackup(t *testing.T) {
	for _, kind := range []string{"backup_failure", "empty_backup", "stale", "advanced", "short_mode", "override", "cancelled", "changed_during_backup", "serial_during_backup", "identity_during_backup", "advanced_during_backup"} {
		t.Run(kind, func(t *testing.T) {
			s, p, before := basicCalibrationSession(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch kind {
			case "stale":
				p.settings.Delay++
			case "advanced":
				p.mode[0] = 1
			case "short_mode":
				p.mode = p.mode[:9]
			case "override":
				p.mask = 1
			case "cancelled":
				cancel()
			}
			_, err := s.RunBasicCalibration(ctx, before, func(config.Readback, telemetry.ECUAction) (string, error) {
				switch kind {
				case "backup_failure":
					return "", fmt.Errorf("disk full")
				case "empty_backup":
					return "", nil
				case "changed_during_backup":
					p.settings.Delay++
				case "serial_during_backup":
					p.serialChanged = true
				case "identity_during_backup":
					p.identityChanged = true
				case "advanced_during_backup":
					p.mode[0] = 1
				}
				return "backup.ml8", nil
			}, nil)
			if err == nil || len(p.commands) != 0 {
				t.Fatal(err, p.commands)
			}
		})
	}
}

func TestBasicCalibrationCancelStopsWithoutFinalising(t *testing.T) {
	s, p, before := basicCalibrationSession(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err := s.RunBasicCalibration(ctx, before, func(config.Readback, telemetry.ECUAction) (string, error) { return "backup.ml8", nil }, func(p CalibrationProgress) {
		if p.Status != nil {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) || strings.Join(p.commands, ",") != "start,poll,stop" || !s.streamUsable {
		t.Fatal(err, p.commands, s.streamUsable)
	}
	a := s.DrainInjectorActions()[0]
	if a.Result != "cancelled" || a.Finalized || !a.Reconnected {
		t.Fatal(a)
	}
	if _, err := telemetry.RecordingAction(actionJSON(t, a)); err != nil {
		t.Fatal(err)
	}
}

func TestBasicCalibrationFaultDoesNotResetOrFinalise(t *testing.T) {
	s, p, before := basicCalibrationSession(t)
	p.statuses = [][]byte{{12, 10, 0, 0, 0}}
	_, err := s.RunBasicCalibration(context.Background(), before, func(config.Readback, telemetry.ECUAction) (string, error) { return "backup.ml8", nil }, nil)
	if err == nil || !strings.Contains(err.Error(), "RPM signal missing") || strings.Join(p.commands, ",") != "start,poll" || !s.streamUsable {
		t.Fatal(err, p.commands, s.streamUsable)
	}
	a := s.DrainInjectorActions()[0]
	if a.Result != "failed" || a.Finalized {
		t.Fatal(a)
	}
	if _, err := telemetry.RecordingAction(actionJSON(t, a)); err != nil {
		t.Fatal(err)
	}
}

func TestBasicCalibrationNeverContinuesAfterUncertainTransaction(t *testing.T) {
	for _, kind := range []string{"start", "poll", "finalise", "short_poll", "not_ready", "identity", "serial", "unstable_readback"} {
		t.Run(kind, func(t *testing.T) {
			s, p, before := basicCalibrationSession(t)
			switch kind {
			case "start", "poll", "finalise":
				p.lose = kind
			case "short_poll":
				p.statuses = [][]byte{{0, 0, 0, 0}}
			case "not_ready":
				p.ready = 0
			case "identity":
				p.onFinalise = func() { p.identityChanged = true }
			case "serial":
				p.onFinalise = func() { p.serialChanged = true }
			case "unstable_readback":
				p.unstable = true
			}
			_, err := s.RunBasicCalibration(context.Background(), before, func(config.Readback, telemetry.ECUAction) (string, error) { return "backup.ml8", nil }, func(p CalibrationProgress) {
				if p.Percent == 100 {
					t.Fatal("false success")
				}
			})
			if err == nil || s.streamUsable {
				t.Fatal(err, s.streamUsable)
			}
			a := s.DrainInjectorActions()[0]
			if a.Result != "unverified" || bytes.Count([]byte(strings.Join(p.commands, ",")), []byte("start")) != 1 {
				t.Fatal(a.Result, p.commands)
			}
			for _, cmd := range p.commands {
				if cmd == "stop" {
					t.Fatal("command after uncertain exchange", p.commands)
				}
			}
			if _, err := telemetry.RecordingAction(actionJSON(t, a)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestBasicCalibrationFinishesVerificationAfterFinalise(t *testing.T) {
	s, p, before := basicCalibrationSession(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.onFinalise = cancel
	_, err := s.RunBasicCalibration(ctx, before, func(config.Readback, telemetry.ECUAction) (string, error) { return "backup.ml8", nil }, nil)
	if err != nil || s.DrainInjectorActions()[0].Result != "verified" {
		t.Fatal(err)
	}
}

func TestBasicCalibrationUnknownStageStopsThroughAlignedSession(t *testing.T) {
	s, p, before := basicCalibrationSession(t)
	p.statuses = [][]byte{{13, 0, 0, 0, 0}}
	_, err := s.RunBasicCalibration(context.Background(), before, func(config.Readback, telemetry.ECUAction) (string, error) { return "backup.ml8", nil }, nil)
	if err == nil || !strings.Contains(err.Error(), "unrecognised") || strings.Join(p.commands, ",") != "start,poll,stop" || !s.streamUsable {
		t.Fatal(err, p.commands, s.streamUsable)
	}
	a := s.DrainInjectorActions()[0]
	if a.Result != "failed" || a.Finalized {
		t.Fatal(a.Result)
	}
	if _, err := telemetry.RecordingAction(actionJSON(t, a)); err != nil {
		t.Fatal(err)
	}
}

func TestBasicCalibrationCancellationAtTerminalAndLostStopReply(t *testing.T) {
	for _, lose := range []bool{false, true} {
		s, p, before := basicCalibrationSession(t)
		p.statuses = [][]byte{{12, 0, 0, 0, 0}}
		if lose {
			p.lose = "stop"
		}
		ctx, cancel := context.WithCancel(context.Background())
		_, err := s.RunBasicCalibration(ctx, before, func(config.Readback, telemetry.ECUAction) (string, error) { return "backup.ml8", nil }, func(p CalibrationProgress) {
			if p.Status != nil {
				cancel()
			}
		})
		cancel()
		if err == nil || strings.Join(p.commands, ",") != "start,poll,stop" {
			t.Fatal(err, p.commands)
		}
		a := s.DrainInjectorActions()[0]
		if lose {
			if a.Result != "unverified" || s.streamUsable {
				t.Fatal(a.Result, s.streamUsable)
			}
		} else if a.Result != "cancelled" || !s.streamUsable {
			t.Fatal(a.Result, s.streamUsable)
		}
		if _, err := telemetry.RecordingAction(actionJSON(t, a)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBasicCalibrationBoundedOperatingWindow(t *testing.T) {
	s, p, before := basicCalibrationSession(t)
	p.statuses = [][]byte{{0, 0, 0, 0, 0}}
	_, err := s.RunBasicCalibration(context.Background(), before, func(config.Readback, telemetry.ECUAction) (string, error) { return "backup.ml8", nil }, nil)
	if err == nil || p.polls != 2400 || p.commands[len(p.commands)-1] != "stop" || !s.streamUsable {
		t.Fatal(err, p.polls, s.streamUsable)
	}
	a := s.DrainInjectorActions()[0]
	if a.Result != "failed" || a.Finalized {
		t.Fatal(a.Result)
	}
	if _, err := telemetry.RecordingAction(actionJSON(t, a)); err != nil {
		t.Fatal(err)
	}
}

func TestBasicCalibrationProgressCannotMutateControlDecisions(t *testing.T) {
	s, p, before := basicCalibrationSession(t)
	_, err := s.RunBasicCalibration(context.Background(), before, func(config.Readback, telemetry.ECUAction) (string, error) { return "backup.ml8", nil }, func(p CalibrationProgress) {
		if p.Status != nil {
			p.Status.Phase = autocalibration.NeedsFinalising
			p.Status.Raw[0] = 12
		}
	})
	if err != nil || p.polls != 3 {
		t.Fatal(err, p.polls)
	}
}
