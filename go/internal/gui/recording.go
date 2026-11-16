package gui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"aeb.local/client/internal/telemetry"
)

// liveWriter belongs exclusively to the acquisition goroutine. Live telemetry
// goes to disk only while recording. Maintenance actions retain separate audit
// evidence even when telemetry recording is off (including before fault clear).
type liveWriter struct {
	c     *Controller
	file  *recordingFile
	audit *os.File
}

func (w *liveWriter) Write(p []byte) (int, error) {
	if w.file != nil {
		return w.file.Write(p)
	}
	var tag struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(p, &tag); err != nil {
		return 0, err
	}
	if tag.Kind == "" {
		return len(p), nil
	}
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
	var err error
	if w.file != nil {
		err = w.file.Sync()
	}
	if w.audit != nil {
		err = errors.Join(err, w.audit.Sync())
	}
	return err
}

func (c *Controller) captureSample(s telemetry.Snapshot, w *liveWriter, enc *json.Encoder, publish bool) error {
	c.mu.Lock()
	if c.state.Source == "serial" && c.obdState.Status == "connected" {
		engine := c.obdState.Sample
		if engine != nil && !s.Time.Before(engine.Time) && s.Time.Sub(engine.Time) <= 5*time.Second {
			s.Engine = engine
		}
	}
	c.mu.Unlock()
	var offset int64
	if w.file != nil {
		offset = w.file.offset
	}
	if err := enc.Encode(s); err != nil {
		return err
	}
	sample := view(s)
	c.mu.Lock()
	defer c.mu.Unlock()
	if w.file != nil {
		c.recordingIndex.addSample(s.Time, offset, w.file.offset)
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
	c.addLocked(sample)
	if publish {
		c.sendLocked("sample", sample)
	}
	return nil
}

func (w *liveWriter) setRecording(enabled bool) error {
	if (w.file != nil) == enabled {
		return fmt.Errorf("recording state has already changed")
	}
	if enabled {
		f, err := os.CreateTemp(filepath.Join(w.c.options.DataDir, "sessions"), "session-"+time.Now().Format("20060102-150405")+"-*.jsonl")
		if err != nil {
			return err
		}
		w.file = &recordingFile{File: f}
		w.c.mu.Lock()
		w.c.file = f.Name()
		w.c.recordingIndex = recordingIndex{}
		w.c.state.Timeline = nil
		w.c.state.Recording = true
		w.c.state.HasRecording = true
		w.c.state.RecordingStarted = time.Now().UTC()
		w.c.state.RecordingCount = 0
		w.c.state.Markers = nil
		w.c.state.Status = "recording"
		w.c.sendLocked("state", w.c.state)
		w.c.mu.Unlock()
		return nil
	}
	err := errors.Join(w.file.Sync(), w.file.Close())
	w.file = nil
	w.c.mu.Lock()
	if len(w.c.state.Markers) > 0 {
		err = errors.Join(err, appendMarkers(w.c.file, w.c.state.Markers))
	}
	w.c.state.Recording = false
	w.c.state.Status = "live"
	w.c.sendLocked("state", w.c.state)
	w.c.mu.Unlock()
	return err
}
func (w *liveWriter) Close() error {
	err := w.Sync()
	if w.file != nil {
		err = errors.Join(err, w.file.Close())
		w.file = nil
	}
	if w.audit != nil {
		err = errors.Join(err, w.audit.Close())
		w.audit = nil
	}
	return err
}
func (c *Controller) SetRecording(ctx context.Context, session string, enabled bool) error {
	return c.queueAction(ctx, session, injectorRequest{ctx: ctx, recording: &enabled, reply: make(chan error, 1)})
}
func (c *Controller) runCommand(ctx context.Context, q injectorRequest, r reader, w *liveWriter, enc *json.Encoder) error {
	if q.recording != nil {
		if err := ctx.Err(); err != nil {
			q.reply <- err
			return nil
		}
		if err := q.ctx.Err(); err != nil {
			q.reply <- err
			return nil
		}
		q.reply <- w.setRecording(*q.recording)
		return nil
	}
	return c.runInjector(ctx, q, r, enc, w.Sync)
}
