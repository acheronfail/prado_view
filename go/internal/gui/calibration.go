package gui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"aeb.local/client/internal/acquisition"
	"aeb.local/client/internal/config"
	"aeb.local/client/internal/telemetry"
)

type CalibrationState struct {
	TargetRPM *uint16  `json:"target_rpm,omitempty"`
	RPM       *uint16  `json:"rpm,omitempty"`
	ECUStage  *int8    `json:"ecu_stage,omitempty"`
	ID        string   `json:"id"`
	Active    bool     `json:"active"`
	Stage     string   `json:"stage"`
	Percent   int      `json:"percent"`
	CanStop   bool     `json:"can_stop"`
	Result    string   `json:"result,omitempty"`
	Error     string   `json:"error,omitempty"`
	Backup    string   `json:"backup,omitempty"`
	After     string   `json:"after,omitempty"`
	Problems  []string `json:"problems,omitempty"`
}

type calibrationJob struct {
	ownerStarted bool
	previous     struct {
		CanChangeFuel, CanClearFaults, CanSaveConfiguration, CanResetEmergencyStarts bool
		Injector                                                                     telemetry.InjectorStatus
	}
	id, session    string
	cancel         context.CancelFunc
	expected       []byte
	data           config.Readback
	backup, after  string
	simulated      bool
	persistenceErr error
}

type calibrationRunner interface {
	RunBasicCalibration(context.Context, []byte, func(config.Readback, telemetry.ECUAction) (string, error), func(acquisition.CalibrationProgress)) (config.Readback, error)
}

func (c *Controller) StartCalibration(session string, expected []byte) error {
	if _, err := config.OpenDocument(expected); err != nil {
		return err
	}
	c.mu.Lock()
	if session == "" || session != c.state.Session || c.state.Status != "live" && c.state.Status != "recording" || c.state.ConfigurationProgress != nil || c.state.Calibration != nil && c.state.Calibration.Active {
		c.mu.Unlock()
		return fmt.Errorf("connect to the ECU and finish the current operation first")
	}
	ctx, cancel := context.WithCancel(context.Background())
	job := &calibrationJob{id: time.Now().Format("2006-01-02_15-04-05.000000000"), session: session, cancel: cancel, expected: append([]byte(nil), expected...), simulated: c.state.Simulated}
	job.previous.CanChangeFuel = c.state.CanChangeFuel
	job.previous.CanClearFaults = c.state.CanClearFaults
	job.previous.CanResetEmergencyStarts = c.state.CanResetEmergencyStarts
	job.previous.CanSaveConfiguration = c.state.CanSaveConfiguration
	job.previous.Injector = c.state.Injector
	c.state.CanChangeFuel = false
	c.state.CanClearFaults = false
	c.state.CanResetEmergencyStarts = false
	c.state.CanSaveConfiguration = false
	c.state.Injector.Supported = false
	c.calibrationJob = job
	c.state.Calibration = &CalibrationState{ID: job.id, Active: true, Stage: "Preparing calibration", CanStop: true}
	c.sendLocked("state", c.state)
	c.mu.Unlock()
	go func() {
		// Wait for the owner's reply even after Stop cancels its work context.
		// Otherwise cancellation could unlock controls before readback finishes.
		err := c.queueAction(context.Background(), session, injectorRequest{ctx: ctx, calibration: job, reply: make(chan error, 1)})
		cancel()
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.calibrationJob != job || c.state.Session != session {
			return
		}
		state := *c.state.Calibration
		if !job.ownerStarted {
			c.state.CanChangeFuel = job.previous.CanChangeFuel
			c.state.CanClearFaults = job.previous.CanClearFaults
			c.state.CanResetEmergencyStarts = job.previous.CanResetEmergencyStarts
			c.state.CanSaveConfiguration = job.previous.CanSaveConfiguration
			c.state.Injector = job.previous.Injector
		}
		state.Active = false
		state.CanStop = false
		state.Backup = filepath.Base(job.backup)
		if job.backup == "" {
			state.Backup = ""
		}
		state.After = filepath.Base(job.after)
		if job.after == "" {
			state.After = ""
		}
		switch {
		case errors.Is(err, context.Canceled) && job.persistenceErr == nil:
			state.Result = "cancelled"
			state.Stage = "Stopped"
			state.Percent = 0
		case err != nil:
			state.Result = "failed"
			state.Stage = "Calibration stopped"
			state.Error = err.Error()
			if job.persistenceErr != nil {
				state.Error = "Could not save calibration results: " + job.persistenceErr.Error()
			}
		default:
			state.Result = "verified"
			state.Stage = "Completed"
			state.Percent = 100
		}
		c.state.Calibration = &state
		c.sendLocked("state", c.state)
	}()
	return nil
}

func (c *Controller) StopCalibration(session string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if session != c.state.Session || c.calibrationJob == nil || c.state.Calibration == nil || !c.state.Calibration.Active {
		return fmt.Errorf("no calibration is running")
	}
	if !c.state.Calibration.CanStop {
		return fmt.Errorf("calibration is finishing; wait for verification")
	}
	c.calibrationJob.cancel()
	state := *c.state.Calibration
	state.CanStop = false
	state.Stage = "Stopping calibration"
	c.state.Calibration = &state
	c.sendLocked("state", c.state)
	return nil
}

func (c *Controller) runCalibration(ctx context.Context, job *calibrationJob, r reader, enc *json.Encoder, sync func() error) (error, error) {
	job.ownerStarted = true
	runner, ok := r.(calibrationRunner)
	if !ok {
		return fmt.Errorf("calibration is unavailable for this source"), nil
	}
	var storageErr error
	defer func() { job.persistenceErr = storageErr }()
	publish := func(p acquisition.CalibrationProgress) {
		if p.Sample != nil && storageErr == nil {
			storageErr = enc.Encode(*p.Sample)
			if storageErr != nil {
				job.cancel()
				return
			}
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.calibrationJob != job || c.state.Session != job.session {
			return
		}
		state := *c.state.Calibration
		if p.Sample != nil && storageErr == nil {
			sample := view(*p.Sample)
			c.addLocked(sample)
			if c.state.Recording {
				c.state.RecordingCount++
			}
			rpm := sample.RPM
			state.RPM = &rpm
			c.sendLocked("sample", sample)
		}
		if p.Stage != "" {
			state.Stage = p.Stage
			state.Percent = p.Percent
			state.Problems = nil
			state.ECUStage = nil
			if p.Status != nil {
				stage := p.Status.Stage
				state.ECUStage = &stage
				for _, problem := range p.Status.Problems() {
					state.Problems = append(state.Problems, problem.Message)
				}
			}
		}
		if p.Stage == "Saving calibration" || p.Stage == "Stopping calibration" || p.Stage == "Reconnecting to ECU" || p.Stage == "Verifying configuration" || p.Stage == "Completed" {
			state.CanStop = false
		}
		if state.Percent >= 100 {
			state.Percent = 95
			state.Stage = "Saving results"
		}
		c.state.Calibration = &state
		// Sample/progress updates are frequent. Avoid retransmitting the entire
		// action history with every live RPM update.
		c.sendLocked("calibration", struct {
			Session     string            `json:"session"`
			Calibration *CalibrationState `json:"calibration"`
		}{job.session, &state})
	}
	preserve := func(before config.Readback, event telemetry.ECUAction) (string, error) {
		prefix := "GasScope-before-calibration-"
		if job.simulated {
			prefix = "GasScope-demo-before-calibration-"
		}
		path, err := c.saveConfigurationBytes(prefix+job.id+".ml8", before.Data)
		if err != nil {
			return "", err
		}
		job.backup = path
		event.Backup = path
		if storageErr = enc.Encode(event); storageErr != nil {
			return path, storageErr
		}
		if storageErr = sync(); storageErr != nil {
			return path, storageErr
		}
		source := "ecu"
		if job.simulated {
			source = "demo"
		}
		projection, _ := projectConfiguration(before.Data, filepath.Base(path), source, job.session, before.Reads)
		c.mu.Lock()
		if c.calibrationJob == job && c.state.Session == job.session {
			state := *c.state.Calibration
			state.Backup = filepath.Base(path)
			state.TargetRPM = projection.CalibrationRPM
			c.state.Calibration = &state
			c.sendLocked("state", c.state)
		}
		c.mu.Unlock()
		return path, nil
	}
	data, err := runner.RunBasicCalibration(ctx, job.expected, preserve, publish)
	job.data = data
	if len(data.Data) > 0 {
		prefix := "GasScope-after-calibration-"
		if job.simulated {
			prefix = "GasScope-demo-after-calibration-"
		}
		var fileErr error
		job.after, fileErr = c.saveConfigurationBytes(prefix+job.id+".ml8", data.Data)
		storageErr = errors.Join(storageErr, fileErr)
		if fileErr != nil {
			return errors.Join(err, fmt.Errorf("could not save calibration readback: %w", fileErr), storageErr), storageErr
		}
	}
	return errors.Join(err, storageErr), storageErr
}

func (c *Controller) CalibrationResult() (configurationView, error) {
	c.mu.Lock()
	job := c.calibrationJob
	if job == nil || c.state.Calibration == nil || c.state.Calibration.Active || job.session != c.state.Session || job.after == "" {
		c.mu.Unlock()
		return configurationView{}, fmt.Errorf("no completed calibration readback is available")
	}
	data, name, session, simulated := job.data, filepath.Base(job.after), job.session, job.simulated
	c.mu.Unlock()
	source := "ecu"
	if simulated {
		source = "demo"
	}
	return projectConfiguration(data.Data, name, source, session, data.Reads)
}

func (c *Controller) CalibrationFile(name string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.state.Calibration
	if state == nil || name == "" || filepath.Base(name) != name || name != state.Backup && name != state.After {
		return "", fmt.Errorf("calibration file is unavailable")
	}
	return filepath.Join(c.options.ExportDir, name), nil
}
