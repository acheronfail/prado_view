package gui

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/acheronfail/prado_view/internal/obd"
	"github.com/acheronfail/prado_view/internal/updater"
)

// A separate JSONL journal keeps diagnostic traffic out of the telemetry
// decoder. Each line can be read even if a later operation was interrupted.
type diagnosticLog struct {
	file             *os.File
	name, id, device string
	err              error
	sent             bool
	receiving        bool
	raw              strings.Builder
	label            string
	trace            []obd.DiagnosticExchange
}

type srsComparison struct {
	Before  obd.SRSReport `json:"before"`
	Clear   obd.SRSReport `json:"clear"`
	Outcome string        `json:"outcome"`
}

func (c *Controller) startSRSLog(device string, req srsRequest) (*diagnosticLog, error) {
	action := "read"
	if req.availability {
		action = "availability"
	}
	if req.clearID != "" {
		action = "clear"
	}
	return c.startDiagnosticLog(device, "srs", req.label, map[string]any{"action": action, "snapshot_id": req.clearID, "scan_only": req.scanOnly})
}

func (c *Controller) startDiagnosticLog(device, kind, label string, fields map[string]any) (*diagnosticLog, error) {
	c.mu.Lock()
	session := c.state.Session
	recording := ""
	if c.recording != nil {
		recording = filepath.Base(c.file)
	}
	state := c.obdState
	c.mu.Unlock()
	dir := filepath.Join(c.options.DataDir, "sessions", "diagnostics")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	var file *os.File
	var err error
	id := time.Now().UTC().Format("20060102T150405.000000000Z")
	if recording != "" {
		file, err = os.OpenFile(filepath.Join(dir, strings.TrimSuffix(recording, ".jsonl")+"."+kind+".jsonl"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	} else {
		file, err = os.CreateTemp(dir, "unrecorded-"+id+"-*."+kind+".jsonl")
	}
	if err != nil {
		return nil, err
	}
	log := &diagnosticLog{file: file, name: filepath.Base(file.Name()), id: id, device: device, label: label}
	fields["schema"], fields["version"] = 1, updater.Version
	fields["session"], fields["recording"], fields["device"], fields["obd"] = session, recording, device, state
	fields["label"] = label
	log.event("start", fields)
	log.sync()
	if log.err != nil {
		file.Close()
		return nil, log.err
	}
	return log, nil
}

func (l *diagnosticLog) event(kind string, fields map[string]any) {
	if l.err != nil {
		return
	}
	fields["event"] = kind
	if _, ok := fields["time"]; !ok {
		fields["time"] = time.Now().UTC()
	}
	fields["operation_id"] = l.id
	l.err = json.NewEncoder(l.file).Encode(fields)
}
func (l *diagnosticLog) sync() {
	if l.err == nil {
		l.err = l.file.Sync()
	}
}

// The OBD worker is the sole reader/writer. Attach only for diagnostic work,
// including the engine speed checks that precede a confirmed clear.
type diagnosticPort struct {
	io.ReadWriter
	log      *diagnosticLog
	progress func(string)
	sampling bool
}

func (p *diagnosticPort) Write(b []byte) (int, error) {
	l := p.log
	if l == nil {
		return p.ReadWriter.Write(b)
	}
	clear := bytes.Equal(b, []byte("14\r"))
	if clear {
		l.event("clear_intent", map[string]any{"request": "14"})
		l.sync()
		if l.err != nil {
			return 0, fmt.Errorf("clear blocked by diagnostic log error: %w", l.err)
		}
	}
	// Expose only the current operation on the shared connection. The
	// interleaved engine sampler is not another requested diagnostic row.
	if p.progress != nil {
		if p.sampling {
			p.progress("sampling")
		} else {
			p.progress(string(bytes.TrimSpace(b)))
		}
	}
	n, err := p.ReadWriter.Write(b)
	l.receiving = clear && n > 0
	if l.receiving {
		l.sent = true
	}
	l.wire("tx", b[:n], err)
	if clear {
		l.sync()
	}
	return n, err
}

func (p *diagnosticPort) Read(b []byte) (int, error) {
	n, err := p.ReadWriter.Read(b)
	if l := p.log; l != nil {
		l.wire("rx", b[:n], err)
		if l.receiving {
			l.raw.Write(b[:n])
			if bytes.Contains(b[:n], []byte(">")) || err != nil {
				l.sync()
				l.receiving = false
			}
		}
	}
	return n, err
}

func (l *diagnosticLog) wire(kind string, b []byte, err error) {
	chunk := obd.DiagnosticExchange{Time: time.Now().UTC().Format(time.RFC3339Nano), Direction: kind, Hex: hex.EncodeToString(b), Text: string(b)}
	fields := map[string]any{"hex": chunk.Hex, "text": chunk.Text, "time": chunk.Time}
	if err != nil {
		chunk.Error = err.Error()
		fields["error"] = chunk.Error
	}
	l.trace = append(l.trace, chunk)
	fields["direction"] = kind
	l.event(kind, fields)
}

func (l *diagnosticLog) stamp(r *obd.SRSReport) {
	r.Label = l.label
	r.OperationID = l.id
	r.LogFile = l.name
	r.CapturedAt = time.Now().UTC().Format(time.RFC3339Nano)
}

func (c *Controller) finishSRSLog(l *diagnosticLog, req srsRequest, before obd.SRSReport, r *obd.SRSReport, opErr error) error {
	if r.OperationID == "" {
		l.stamp(r)
	}
	fields := map[string]any{"report": r}
	if opErr != nil {
		fields["error"] = opErr.Error()
		r.Error = opErr.Error()
	}
	if req.ctx.Err() != nil {
		fields["context_error"] = req.ctx.Err().Error()
	}
	c.mu.Lock()
	prior := c.srsComparisons[l.device]
	if req.clearID != "" {
		outcome := "blocked"
		switch {
		case r.ClearReply != nil && r.ClearReply.Negative != "":
			outcome = "negative_response"
		case r.ClearReply != nil:
			outcome = "acknowledged"
		case l.sent:
			outcome = "unknown"
		}
		r.ClearRaw = l.raw.String()
		fields["outcome"] = outcome
		if before.SnapshotID == req.clearID {
			fields["before"] = before
			if l.sent {
				if c.srsComparisons == nil {
					c.srsComparisons = make(map[string]*srsComparison)
				}
				c.srsComparisons[l.device] = &srsComparison{before, *r, outcome}
			}
		}
	}
	c.mu.Unlock()
	if !req.availability && req.clearID == "" && prior != nil {
		changes := map[string]string{}
		for _, old := range prior.Before.Reads {
			changes[old.Request] = "missing"
			for _, next := range r.Reads {
				if next.Request == old.Request {
					status := "changed"
					if slices.Equal(old.Frames, next.Frames) {
						status = "unchanged"
					}
					changes[old.Request] = status
				}
			}
		}
		fields["comparison"] = prior
		fields["frame_changes"] = changes
	}
	// Keep a concise, searchable account of each completed operation.
	var summary []string
	if req.label != "" {
		summary = append(summary, req.label)
	}
	for _, read := range r.Reads {
		summary = append(summary, read.Request+" "+strings.Join(read.Frames, " / "))
		summary = append(summary, read.Candidates...)
	}
	if req.clearID != "" {
		summary = append(summary, fmt.Sprint("clear ", fields["outcome"]))
	}
	if r.Error != "" {
		summary = append(summary, r.Error)
	}
	fields["summary"] = strings.Join(summary, " · ")
	l.event("result", fields)
	// The journal already contains one record per byte chunk. Only duplicate
	// the trace in the live response, never in subsequent comparisons.
	r.Trace = l.trace
	l.sync()
	if err := errors.Join(l.err, l.file.Close()); err != nil {
		r.SnapshotID = ""
		r.Error = errors.Join(opErr, fmt.Errorf("diagnostic log incomplete: %w", err)).Error()
		return errors.New(r.Error)
	}
	return opErr
}
