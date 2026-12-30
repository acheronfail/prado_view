package gui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/acheronfail/prado_view/internal/telemetry"
)

// liveWriter persists ECU actions from the gas acquisition goroutine. Actions
// retain separate audit evidence when telemetry recording is off.
type liveWriter struct {
	c     *Controller
	audit *os.File
}

func (w *liveWriter) Write(p []byte) (int, error) {
	var action telemetry.ECUAction
	if err := json.Unmarshal(p, &action); err != nil {
		return 0, err
	}
	w.c.mu.Lock()
	if f := w.c.recording; f != nil {
		n, err := f.Write(p)
		if err == nil {
			w.c.recordingIndex.addAction(action)
		}
		w.c.mu.Unlock()
		return n, err
	}
	w.c.mu.Unlock()
	if w.audit == nil {
		dir := filepath.Join(w.c.options.DataDir, "actions")
		if err := os.MkdirAll(dir, 0700); err != nil {
			return 0, err
		}
		f, err := os.CreateTemp(dir, "actions-*.jsonl")
		if err != nil {
			return 0, err
		}
		w.audit = f
	}
	n, err := w.audit.Write(p)
	if err == nil {
		err = w.audit.Sync()
	}
	return n, err
}
func (w *liveWriter) Sync() error {
	w.c.mu.Lock()
	defer w.c.mu.Unlock()
	if w.c.recording != nil {
		return w.c.recording.Sync()
	}
	return nil // Audit writes are synced in Write.
}

func (c *Controller) captureSample(s telemetry.Snapshot, publish bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.captureSampleLocked(s, publish)
}

func (c *Controller) captureSampleLocked(s telemetry.Snapshot, publish bool) error {
	if !s.EngineOnly && c.state.Source == "serial" && c.obdState.Status == "connected" {
		engine := c.obdState.Sample
		if engine != nil && !s.Time.Before(engine.Time) && s.Time.Sub(engine.Time) <= 5*time.Second {
			s.Engine = engine
		}
	}
	if len(c.history) != 0 {
		last := c.history[(c.historyHead+len(c.history)-1)%len(c.history)]
		// The sources can complete a read in a different order from their
		// timestamps, especially while joining or leaving a capture.
		if !s.Time.After(last.Time) {
			return nil
		}
	}
	if f := c.recording; f != nil {
		offset := f.offset
		if err := json.NewEncoder(f).Encode(s); err != nil {
			err = errors.Join(err, c.finishRecordingLocked())
			c.sendLocked("state", c.state)
			return err
		}
		c.recordingIndex.addSample(s.Time, offset, f.offset)
		if c.state.Timeline == nil {
			c.state.Timeline = &recordingRange{ID: filepath.Base(c.file), Start: s.Time, End: s.Time}
			if publish {
				c.sendLocked("state", c.state)
			}
		} else {
			timeline := *c.state.Timeline
			timeline.End = s.Time
			c.state.Timeline = &timeline
		}
		c.state.RecordingCount++
	}
	sample := view(s)
	c.addLocked(sample)
	if publish {
		c.sendLocked("sample", sample)
	}
	return nil
}

func (c *Controller) resetRecordingLocked() {
	c.discardReplayLocked()
	c.file = ""
	c.recordingIndex = recordingIndex{}
	c.history = nil
	c.historyHead = 0
}

func (c *Controller) beginRecordingLocked(started time.Time) error {
	f, err := os.CreateTemp(filepath.Join(c.options.DataDir, "sessions"), "session-"+time.Now().Format("20060102-150405")+"-*.jsonl")
	if err != nil {
		return err
	}
	c.recording = &recordingFile{File: f}
	c.file = f.Name()
	c.recordingIndex = recordingIndex{}
	c.state.Timeline = nil
	c.state.Recording = true
	c.state.HasRecording = true
	c.state.RecordingStarted = started
	c.state.RecordingCount = 0
	c.state.Markers = nil
	if c.state.Status == "live" {
		c.state.Status = "recording"
	}
	return nil
}

func (c *Controller) finishRecordingLocked() error {
	err := errors.Join(c.recording.Sync(), c.recording.Close())
	c.recording = nil
	if len(c.state.Markers) > 0 {
		err = errors.Join(err, appendMarkers(c.file, c.state.Markers))
	}
	c.state.Recording = false
	if c.state.Status == "recording" {
		c.state.Status = "live"
	}
	return err
}

func (w *liveWriter) Close() error {
	if w.audit != nil {
		return w.audit.Close()
	}
	return nil
}

func (c *Controller) setRecordingLocked(enabled bool) error {
	if (c.recording != nil) == enabled {
		return fmt.Errorf("recording state has already changed")
	}
	var err error
	if enabled {
		err = c.beginRecordingLocked(time.Now().UTC())
		if err == nil && c.obdState.Status == "connected" {
			c.obdState.Error = ""
		}
	} else {
		err = c.finishRecordingLocked()
	}
	c.sendLocked("state", c.state)
	return err
}

func (c *Controller) SetRecording(ctx context.Context, session string, enabled bool) error {
	c.mu.Lock()
	if c.cancel == nil && c.obdState.Status == "connected" && !c.closed {
		defer c.mu.Unlock()
		if err := ctx.Err(); err != nil {
			return err
		}
		if session == "" || session != c.state.Session {
			return fmt.Errorf("the recording has changed")
		}
		return c.setRecordingLocked(enabled)
	}
	c.mu.Unlock()
	return c.queueAction(ctx, session, injectorRequest{ctx: ctx, recording: &enabled, reply: make(chan error, 1)})
}

func (c *Controller) runCommand(ctx context.Context, q injectorRequest, r reader, w *liveWriter, enc *json.Encoder) error {
	if q.recording != nil {
		c.mu.Lock()
		defer c.mu.Unlock()
		if err := ctx.Err(); err != nil {
			q.reply <- err
			return nil
		}
		if err := q.ctx.Err(); err != nil {
			q.reply <- err
			return nil
		}
		q.reply <- c.setRecordingLocked(*q.recording)
		return nil
	}
	return c.runInjector(ctx, q, r, enc, w.Sync, c.captureSampleLocked)
}
