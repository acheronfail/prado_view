package gui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/acheronfail/prado_view/internal/acquisition"
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

type injectorReader interface {
	StartInjectorCheck(context.Context, string) error
	RestoreInjectorCheck() error
	InjectorStatus() telemetry.InjectorStatus
	DrainInjectorActions() []telemetry.InjectorAction
}
type injectorRequest struct {
	calibration     *calibrationJob
	ctx             context.Context
	recording       *bool
	channel         string
	restore         bool
	clearFaults     bool
	resetStarts     *byte
	fuel            string
	bank            int
	bankPetrol      bool
	configuration   *configurationResult
	channelOverride string
	reply           chan error
}

// InjectorCheck queues work for the recording owner. No caller touches serial
// I/O; the recording token prevents a delayed click affecting a later session.
func (c *Controller) InjectorCheck(ctx context.Context, session, channel string, restore bool) error {
	return c.queueAction(ctx, session, injectorRequest{ctx: ctx, channel: channel, restore: restore, reply: make(chan error, 1)})
}
func (c *Controller) ResetEmergencyStarts(ctx context.Context, session string, expected byte) error {
	return c.queueAction(ctx, session, injectorRequest{ctx: ctx, resetStarts: &expected, reply: make(chan error, 1)})
}
func (c *Controller) ClearFaults(ctx context.Context, session string) error {
	return c.queueAction(ctx, session, injectorRequest{ctx: ctx, clearFaults: true, reply: make(chan error, 1)})
}
func (c *Controller) SetFuel(ctx context.Context, session, fuel string) error {
	return c.queueAction(ctx, session, injectorRequest{ctx: ctx, fuel: fuel, reply: make(chan error, 1)})
}
func (c *Controller) SetBankPetrol(ctx context.Context, session string, bank int, enabled bool) error {
	return c.queueAction(ctx, session, injectorRequest{ctx: ctx, bank: bank, bankPetrol: enabled, reply: make(chan error, 1)})
}
func (c *Controller) SetChannelPetrol(ctx context.Context, session, channel string, enabled bool) error {
	return c.queueAction(ctx, session, injectorRequest{ctx: ctx, channelOverride: channel, bankPetrol: enabled, reply: make(chan error, 1)})
}
func (c *Controller) queueAction(ctx context.Context, session string, q injectorRequest) error {
	c.mu.Lock()
	if c.state.Calibration != nil && c.state.Calibration.Active && q.calibration == nil {
		c.mu.Unlock()
		return fmt.Errorf("stop calibration before using ECU controls")
	}
	if (c.state.Status != "recording" && c.state.Status != "live") || session == "" || c.state.Session != session || c.commands == nil {
		c.mu.Unlock()
		return fmt.Errorf("connect to the ECU first")
	}
	queue, done := c.commands, c.done
	c.mu.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return fmt.Errorf("connection has closed")
	case queue <- q:
	default:
		return fmt.Errorf("an injector action is already waiting")
	}
	select {
	case err := <-q.reply:
		return err
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		select {
		case err := <-q.reply:
			return err
		default:
			return fmt.Errorf("connection has closed")
		}
	}
}

func (c *Controller) saveInjector(r reader, enc *json.Encoder) error {
	return c.saveInjectorAndSync(r, enc, nil)
}

func (c *Controller) saveInjectorAndSync(r reader, enc *json.Encoder, sync func() error) error {
	ir, ok := r.(injectorReader)
	if !ok {
		return nil
	}
	events := ir.DrainInjectorActions()
	// Persist before publishing success; a sample write alone cannot retain a
	// failed start/close action. The owner syncs the recording when closing.
	for _, a := range events {
		if err := enc.Encode(a); err != nil {
			return fmt.Errorf("save injector action: %w", err)
		}
	}
	if sync != nil {
		if err := sync(); err != nil {
			return err
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	canClear := false
	if cr, ok := r.(faultReader); ok {
		canClear = cr.CanClearFaults()
	}
	status := ir.InjectorStatus()
	canConfig := false
	if cr, ok := r.(configurationReader); ok {
		canConfig = cr.CanSaveConfiguration()
	}
	canFuel := false
	if fr, ok := r.(fuelReader); ok {
		canFuel = fr.CanChangeFuel()
	}
	canReset := false
	if cr, ok := r.(emergencyStartsReader); ok {
		canReset = cr.CanResetEmergencyStarts()
	}
	changed := canReset != c.state.CanResetEmergencyStarts || canConfig != c.state.CanSaveConfiguration || status != c.state.Injector || canClear != c.state.CanClearFaults || canFuel != c.state.CanChangeFuel || len(events) > 0
	c.state.CanResetEmergencyStarts = canReset
	c.state.CanSaveConfiguration = canConfig
	c.state.CanChangeFuel = canFuel
	c.state.CanClearFaults = canClear
	c.state.Injector = status
	for _, a := range events {
		c.appendActionLocked(a)
	}
	if changed {
		c.sendLocked("state", c.state)
	}
	return nil
}
func (c *Controller) appendActionLocked(a telemetry.InjectorAction) {
	c.state.Actions = append(c.state.Actions, a)
	if len(c.state.Actions) > 256 {
		c.state.Actions = append([]telemetry.InjectorAction(nil), c.state.Actions[len(c.state.Actions)-256:]...)
	}
}
func (c *Controller) runInjector(parent context.Context, q injectorRequest, r reader, enc *json.Encoder, sync func() error, captureLocked func(telemetry.Snapshot, bool) error) error {
	ctx, cancel := context.WithCancel(q.ctx)
	defer cancel()
	stop := context.AfterFunc(parent, cancel)
	defer stop()
	if parent.Err() != nil {
		cancel()
	}
	var err error
	if e := ctx.Err(); e != nil {
		q.reply <- e
		return nil
	}
	ir, ok := r.(injectorReader)
	if !ok && q.configuration == nil {
		q.reply <- fmt.Errorf("injector checks are unavailable for this source")
		return nil
	}
	var recordingErr error
	if q.calibration != nil {
		err, recordingErr = c.runCalibration(ctx, q.calibration, r, enc, sync, captureLocked)
	} else if q.configuration != nil {
		var finish func()
		ctx, finish = c.configurationProgress(ctx)
		defer finish()
		preserve := func(before config.Readback, event telemetry.ECUAction) (string, error) {
			prefix := "PradoView-before-changeover-"
			if q.configuration.restore != nil {
				prefix = "PradoView-before-restore-"
			}
			if q.configuration.levelCapture != nil || (q.configuration.restore != nil && q.configuration.restore.LevelRange != nil) {
				prefix = "PradoView-before-level-"
			}
			if event.Simulated {
				prefix = "PradoView-demo-" + prefix[len("PradoView-"):]
			}
			path, e := c.saveConfigurationBytes(prefix+time.Now().Format("2006-01-02_15-04-05.000000000")+".ml8", before.Data)
			if e != nil {
				return "", e
			}
			if q.configuration.levelCapture != nil || (q.configuration.restore != nil && q.configuration.restore.LevelRange != nil) {
				if e = c.saveLevelReferences(path, before, event); e != nil {
					return path, e
				}
			}
			q.configuration.backup = path
			event.Backup = path
			if recordingErr = enc.Encode(event); recordingErr != nil {
				return path, recordingErr
			}
			if recordingErr = sync(); recordingErr != nil {
				return path, recordingErr
			}
			return path, nil
		}

		if q.configuration.levelCapture != nil {
			request := q.configuration.levelCapture
			if cr, ok := r.(interface {
				CaptureLevelRange(context.Context, []byte, config.LevelRange, string, func(config.Readback, telemetry.ECUAction) (string, error)) (acquisition.LevelRangeCapture, error)
			}); ok {
				result, e := cr.CaptureLevelRange(ctx, request.Expected, request.References, request.Operation, preserve)
				err = e
				q.configuration.data = result.Configuration.Data
				q.configuration.reads = result.Configuration.Reads
			} else {
				err = fmt.Errorf("level capture is unavailable for this source")
			}
		} else if q.configuration.restore != nil && q.configuration.restore.Heating != nil {
			request := q.configuration.restore
			if cr, ok := r.(interface {
				RestoreHeating(context.Context, []byte, []byte, config.HeatingEdit, func(config.Readback, telemetry.ECUAction) (string, error)) (config.Readback, error)
			}); ok {
				result, e := cr.RestoreHeating(ctx, request.Expected, request.Target, *request.Heating, preserve)
				err = e
				q.configuration.data = result.Data
				q.configuration.reads = result.Reads
			} else {
				err = fmt.Errorf("heating loading is unavailable for this source")
			}
		} else if q.configuration.restore != nil && q.configuration.restore.Strategy != nil {
			request := q.configuration.restore
			if cr, ok := r.(interface {
				RestoreStrategy(context.Context, []byte, []byte, config.StrategyEdit, func(config.Readback, telemetry.ECUAction) (string, error)) (config.Readback, error)
			}); ok {
				result, e := cr.RestoreStrategy(ctx, request.Expected, request.Target, *request.Strategy, preserve)
				err = e
				q.configuration.data = result.Data
				q.configuration.reads = result.Reads
			} else {
				err = fmt.Errorf("strategy loading is unavailable for this source")
			}
		} else if q.configuration.restore != nil && q.configuration.restore.LevelRange != nil {
			request := q.configuration.restore
			if cr, ok := r.(interface {
				RestoreLevelRange(context.Context, []byte, []byte, config.LevelRange, func(config.Readback, telemetry.ECUAction) (string, error)) (config.Readback, error)
			}); ok {
				result, e := cr.RestoreLevelRange(ctx, request.Expected, request.Target, *request.LevelRange, preserve)
				err = e
				q.configuration.data = result.Data
				q.configuration.reads = result.Reads
			} else {
				err = fmt.Errorf("level calibration is unavailable for this source")
			}
		} else if q.configuration.restore != nil {
			if cr, ok := r.(interface {
				RestoreConfiguration(context.Context, []byte, []byte, func(config.Readback, telemetry.ECUAction) (string, error)) (config.Readback, error)
			}); ok {
				data, e := cr.RestoreConfiguration(ctx, q.configuration.restore.Expected, q.configuration.restore.Target, preserve)
				err = e
				q.configuration.data = data.Data
				q.configuration.reads = data.Reads
			} else {
				err = fmt.Errorf("configuration loading is unavailable for this source")
			}
		} else if q.configuration.desired != nil {
			if cr, ok := r.(interface {
				ApplyChangeover(context.Context, config.Changeover, config.Changeover, func(config.Readback, telemetry.ECUAction) (string, error)) (config.Readback, error)
			}); ok {
				data, e := cr.ApplyChangeover(ctx, *q.configuration.expected, *q.configuration.desired, preserve)
				err = e
				q.configuration.data = data.Data
				q.configuration.reads = data.Reads
			} else {
				err = fmt.Errorf("configuration editing is unavailable for this source")
			}
		} else if q.configuration.inspect {
			if cr, ok := r.(interface {
				InspectConfiguration(context.Context, string) (config.Readback, error)
			}); ok {
				var data config.Readback
				data, err = cr.InspectConfiguration(ctx, q.configuration.name)
				q.configuration.data = data.Data
				q.configuration.reads = data.Reads
			} else {
				err = fmt.Errorf("configuration inspection is unavailable for this source")
			}
		} else if cr, ok := r.(configurationReader); ok {
			q.configuration.data, err = cr.ExportConfiguration(ctx, q.configuration.name)
		} else {
			err = fmt.Errorf("configuration saving is unavailable for this source")
		}
	} else if q.channelOverride != "" {
		if cr, ok := r.(interface {
			SetChannelPetrol(context.Context, string, bool) error
		}); ok {
			err = cr.SetChannelPetrol(ctx, q.channelOverride, q.bankPetrol)
		} else {
			err = fmt.Errorf("channel overrides are unavailable for this source")
		}
	} else if q.bank != 0 {
		if br, ok := r.(bankReader); ok {
			err = br.SetBankPetrol(ctx, q.bank, q.bankPetrol)
		} else {
			err = fmt.Errorf("bank overrides are unavailable for this source")
		}
	} else if q.fuel != "" {
		if fr, ok := r.(fuelReader); ok {
			err = fr.SetFuel(ctx, q.fuel)
		} else {
			err = fmt.Errorf("fuel control is unavailable for this source")
		}
	} else if q.resetStarts != nil {
		if cr, ok := r.(emergencyStartsReader); ok {
			err = cr.ResetEmergencyStarts(ctx, *q.resetStarts, func(a telemetry.ECUAction) error {
				if recordingErr = enc.Encode(a); recordingErr != nil {
					return recordingErr
				}
				if recordingErr = sync(); recordingErr != nil {
					return recordingErr
				}
				c.mu.Lock()
				c.appendActionLocked(a)
				c.sendLocked("state", c.state)
				c.mu.Unlock()
				return nil
			})
		} else {
			err = fmt.Errorf("used-start reset is unavailable for this source")
		}
	} else if q.clearFaults {
		cr, supported := r.(faultReader)
		if !supported {
			err = fmt.Errorf("fault clearing is unavailable for this source")
		} else {
			err = cr.ClearFaults(ctx, func(a telemetry.ECUAction) error {
				if recordingErr = enc.Encode(a); recordingErr != nil {
					return recordingErr
				}
				if recordingErr = sync(); recordingErr != nil {
					return recordingErr
				}
				c.mu.Lock()
				c.appendActionLocked(a)
				c.sendLocked("state", c.state)
				c.mu.Unlock()
				return nil
			})
		}
	} else if q.restore {
		err = ir.RestoreInjectorCheck()
	} else {
		err = ir.StartInjectorCheck(ctx, q.channel)
	}
	var persistErr error
	if q.calibration != nil || q.resetStarts != nil || q.clearFaults {
		persistErr = c.saveInjectorAndSync(r, enc, sync)
	} else {
		persistErr = c.saveInjector(r, enc)
	}
	if q.calibration != nil && persistErr != nil {
		q.calibration.persistenceErr = errors.Join(q.calibration.persistenceErr, persistErr)
	}
	q.reply <- errors.Join(err, persistErr)
	var fatal *acquisition.FatalError
	if recordingErr != nil {
		return errors.Join(err, recordingErr, persistErr)
	}
	if persistErr != nil || errors.As(err, &fatal) || errors.Is(err, acquisition.ErrRestorationUnverified) || errors.Is(err, acquisition.ErrFuelPulseUnverified) {
		return errors.Join(err, persistErr)
	}
	return nil
}

type fuelReader interface {
	CanChangeFuel() bool
	SetFuel(context.Context, string) error
}
type bankReader interface {
	SetBankPetrol(context.Context, int, bool) error
}

type faultReader interface {
	CanClearFaults() bool
	ClearFaults(context.Context, func(telemetry.ECUAction) error) error
}

type emergencyStartsReader interface {
	CanResetEmergencyStarts() bool
	ResetEmergencyStarts(context.Context, byte, func(telemetry.ECUAction) error) error
}
