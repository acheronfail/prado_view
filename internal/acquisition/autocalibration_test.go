package acquisition

import (
	"github.com/acheronfail/prado_view/internal/autocalibration"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

type calibrationPeer struct {
	modeRejection []byte
	features      []byte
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
	failPacket      byte
	afterPacket     func(byte)
	stream          []string
}

func (p *calibrationPeer) reply(b, payload []byte) (int, error) {
	r := append([]byte{0x53, byte(len(payload))}, payload...)
	p.rx.Write(append(r, protocol.Sum(r)))
	return len(b), nil
}
func (p *calibrationPeer) Write(b []byte) (int, error) {
	if b[0] == 0x48 {
		p.stream = append(p.stream, fmt.Sprintf("packet%d", b[1]))
		if p.failPacket == b[1] && len(p.commands) > 0 {
			return len(b), nil
		}
		payload := make([]byte, 20)
		if b[1] == 1 {
			payload = make([]byte, 30)
			binary.LittleEndian.PutUint16(payload, p.rpm)
			payload[11] = 0x90
		} else {
			for i := range payload {
				payload[i] = 0xff
			}
			for _, i := range []int{0, 1, 2, 4, 5, 6} {
				raw := uint16(1000 + i*10)
				if b[1] == 5 {
					raw += 1000
				}
				binary.LittleEndian.PutUint16(payload[i*2:], raw)
			}
		}
		n, err := p.reply(b, payload)
		if p.afterPacket != nil && len(p.commands) > 0 {
			p.afterPacket(b[1])
		}
		return n, err
	}
	if b[0] == 0 && b[1] >= 0x13 && b[1] <= 0x15 {
		op := map[byte]string{0x13: "start", 0x14: "poll", 0x15: "stop"}[b[1]]
		p.commands = append(p.commands, op)
		p.stream = append(p.stream, op)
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
	if b[0] == 40 && b[1] == 194 && p.features != nil {
		return p.reply(b, p.features)
	}
	if b[0] == 40 && b[1] == 217 {
		if p.modeRejection != nil {
			reply := append([]byte{0xca, byte(len(p.modeRejection))}, p.modeRejection...)
			p.rx.Write(append(reply, protocol.Sum(reply)))
			return len(b), nil
		}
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

func TestBasicCalibrationSamplesShareSerialOwnerAndTimingScale(t *testing.T) {
	s, p, before := basicCalibrationSession(t)
	p.rpm = 1200
	var samples []telemetry.Snapshot
	_, err := s.RunBasicCalibration(context.Background(), before, func(config.Readback, telemetry.ECUAction) (string, error) { return "backup.ml8", nil }, func(progress CalibrationProgress) {
		if progress.Sample != nil {
			samples = append(samples, *progress.Sample)
		}
	})
	if err != nil || len(samples) != 3 {
		t.Fatal(err, len(samples))
	}
	for _, sample := range samples {
		if sample.Main.RPM != 1200 || sample.Timebase != 2560 || len(sample.Packets) != 3 || sample.Petrol[0].Milliseconds == nil || *sample.Petrol[0].Milliseconds != 2.56 || sample.Gas[0].Milliseconds == nil || *sample.Gas[0].Milliseconds != 5.12 {
			t.Fatal("incomplete or wrongly scaled sample", sample)
		}
		for i, id := range []byte{1, 4, 5} {
			if sample.Packets[i].Record != id {
				t.Fatal(sample.Packets)
			}
		}
	}
	start := 0
	for i, event := range p.stream {
		if event == "start" {
			start = i
			break
		}
	}
	if got := strings.Join(p.stream[start:], ","); got != "start,packet1,packet4,packet5,poll,packet1,packet4,packet5,poll,packet1,packet4,packet5,poll" {
		t.Fatal("interleaved or missing reads", got)
	}
}

func TestBasicCalibrationTelemetryFailureStopsWithoutAnotherCommand(t *testing.T) {
	for _, id := range []byte{1, 4, 5} {
		s, p, before := basicCalibrationSession(t)
		p.failPacket = id
		published := 0
		_, err := s.RunBasicCalibration(context.Background(), before, func(config.Readback, telemetry.ECUAction) (string, error) { return "backup.ml8", nil }, func(progress CalibrationProgress) {
			if progress.Sample != nil {
				published++
			}
		})
		if err == nil || s.streamUsable || published != 0 || strings.Join(p.commands, ",") != "start" {
			t.Fatal(id, err, s.streamUsable, p.commands, published)
		}
		if a := s.DrainInjectorActions()[0]; a.Result != "unverified" {
			t.Fatal(a.Result)
		}
	}
}

func TestBasicCalibrationCancellationBetweenTelemetryPacketsIsAligned(t *testing.T) {
	s, p, before := basicCalibrationSession(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p.afterPacket = func(id byte) {
		if id == 4 {
			cancel()
		}
	}
	published := 0
	_, err := s.RunBasicCalibration(ctx, before, func(config.Readback, telemetry.ECUAction) (string, error) { return "backup.ml8", nil }, func(progress CalibrationProgress) {
		if progress.Sample != nil {
			published++
		}
	})
	if !errors.Is(err, context.Canceled) || !s.streamUsable || published != 0 || strings.Join(p.commands, ",") != "start,stop" {
		t.Fatal(err, s.streamUsable, p.commands, published)
	}
}

func TestBasicCalibrationRuntimeModeGuardPreservesOpaqueBits(t *testing.T) {
	for _, value := range []byte{0, 1, 2, 3, 254, 255} {
		t.Run(fmt.Sprint(value), func(t *testing.T) {
			s, p, _ := basicCalibrationSession(t)
			p.mode = []byte{value, 17, 34, 51, 68, 85, 102, 119, 136, 255}
			original := bytes.Clone(p.mode)
			event := telemetry.ECUAction{}
			err := s.basicCalibrationPreflight(context.Background(), &event)
			if (err != nil) != (value&1 != 0) {
				t.Fatal("incorrect advanced runtime guard", value, err)
			}
			if !bytes.Equal(p.mode, original) || len(p.commands) != 0 || len(p.writes) != 0 {
				t.Fatal("read-only preflight changed runtime mode")
			}
			found := false
			for _, parameter := range event.Parameters {
				if parameter.Record == 217 {
					found = true
					if parameter.Hex != fmt.Sprintf("%x", original) {
						t.Fatal("opaque runtime bytes lost")
					}
				}
			}
			if !found {
				t.Fatal("runtime mode audit missing")
			}
		})
	}
}
