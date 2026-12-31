package obd

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// DiagnosticPlan selects fixed read-only services. There is deliberately
// no raw command or user-selectable address.
type DiagnosticPlan struct {
	Scope string `json:"scope"`
	Label string `json:"label,omitempty"`
	PIDs  []int  `json:"pids,omitempty"`
}

func (p DiagnosticPlan) Validate() error {
	if len([]rune(p.Label)) > 100 {
		return errors.New("capture label is too long")
	}
	if p.Scope != "watch" && len(p.PIDs) != 0 {
		return errors.New("choose PIDs only for a watch")
	}
	switch p.Scope {
	case "all", "codes", "sensors", "toyota", "monitors", "vehicle", "atf-cruise":
	case "watch":
		if len(p.PIDs) < 1 || len(p.PIDs) > 8 {
			return errors.New("watch one to eight returned PIDs")
		}
		for i, id := range p.PIDs {
			if id < 1 || id > 255 || id%32 == 0 || slices.Contains(p.PIDs[:i], id) {
				return errors.New("invalid watch PID")
			}
		}
	default:
		if !p.IsModule() {
			return errors.New("unknown diagnostics selection")
		}
	}
	return nil
}

type DiagnosticReport struct {
	DiagnosticPlan
	Target      string               `json:"target"`
	Adapter     string               `json:"adapter,omitempty"`
	Device      string               `json:"device"`
	OperationID string               `json:"operation_id,omitempty"`
	LogFile     string               `json:"log_file,omitempty"`
	Started     time.Time            `json:"started"`
	Finished    time.Time            `json:"finished"`
	Reads       []DiagnosticRead     `json:"reads"`
	Trace       []DiagnosticExchange `json:"trace,omitempty"`
	Error       string               `json:"error,omitempty"`
}

type DiagnosticRead struct {
	Request         string            `json:"request"`
	Name            string            `json:"name"`
	Group           string            `json:"group"`
	Time            time.Time         `json:"time"`
	DurationMS      int64             `json:"duration_ms"`
	Status          string            `json:"status"`
	Availability    string            `json:"availability,omitempty"`
	Note            string            `json:"note,omitempty"`
	Lines           []string          `json:"lines"`
	InitialLines    []string          `json:"initial_lines,omitempty"`
	SlowInitLines   []string          `json:"slow_init_lines,omitempty"`
	FastInitLines   []string          `json:"fast_init_lines,omitempty"`
	SelectorOmitted bool              `json:"selector_omitted,omitempty"`
	Data            []string          `json:"data,omitempty"`
	Page            bool              `json:"page,omitempty"`
	Supported       []string          `json:"supported,omitempty"`
	Fields          []DiagnosticField `json:"fields,omitempty"`
	Codes           []DiagnosticCode  `json:"codes,omitempty"`
	DTCCount        *int              `json:"dtc_count,omitempty"`
	MIL             *bool             `json:"mil,omitempty"`
	Watchable       bool              `json:"watchable,omitempty"`
}

type DiagnosticField struct {
	Label     string `json:"label"`
	Value     string `json:"value"`
	Unit      string `json:"unit,omitempty"`
	Candidate bool   `json:"candidate,omitempty"`
	Source    string `json:"source,omitempty"`
}

func (r *DiagnosticRead) field(label, value string) {
	r.Fields = append(r.Fields, DiagnosticField{Label: label, Value: value})
}

func (r *DiagnosticRead) number(label string, value float64, unit string) {
	r.Fields = append(r.Fields, DiagnosticField{Label: label, Value: strconv.FormatFloat(value, 'f', -1, 64), Unit: unit})
}

func (r *DiagnosticRead) raw(note string) { r.Status = "raw"; r.Note = note }

type diagnosticScan struct {
	ctx       context.Context
	c         *Client
	report    *DiagnosticReport
	progress  func(DiagnosticRead) error
	err       error
	source    byte // zero for the normal engine profile, which has headers off
	bodyRetry bool
}

// ReadDiagnostics runs on the port owner. The callback can interleave ordinary
// trim sampling between complete engine responses. A module plan always needs
// engine reinitialisation. A failed transport must not be reused.
func (c *Client) ReadDiagnostics(ctx context.Context, plan DiagnosticPlan, progress func(DiagnosticRead) error) (DiagnosticReport, error) {
	r := DiagnosticReport{DiagnosticPlan: plan, Target: plan.Target(), Started: time.Now().UTC(), Reads: []DiagnosticRead{}}
	if err := plan.Validate(); err != nil {
		return r, err
	}
	s := diagnosticScan{ctx: ctx, c: c, report: &r, progress: progress}
	switch plan.Scope {
	case "watch":
		for _, id := range plan.PIDs {
			if !c.watchable[id] {
				return r, fmt.Errorf("read PID %02X on this connection before watching it", id)
			}
		}
		for _, id := range plan.PIDs {
			s.sensor(1, byte(id), &c.format)
		}
	case "vehicle":
		s.vehicle()
	case "atf-cruise":
		// The recorded A0 page is too short to advertise B4 or B6.
		// A separate, explicit read of just the two P3 data-list entries
		// keeps automatic captures strictly mask-driven.
		s.sensor(1, 0xb4, &c.format)
		s.sensor(1, 0xb6, &c.format)
	default:
		if plan.IsModule() {
			s.module(plan.Scope)
		} else {
			s.powertrain(plan.Scope)
		}
	}
	r.Finished = time.Now().UTC()
	if s.err == nil {
		s.err = ctx.Err()
	}
	if s.err != nil {
		r.Error = s.err.Error()
	}
	return r, s.err
}

// A transport failure can leave the ELM between prompts. Protocol errors that
// ended at a prompt are kept as individual results, so other groups can run.
var ErrDiagnosticLink = errors.New("diagnostic link interrupted")

// A failed K-line initialisation or untrusted envelope makes the rest of
// this target's results unreliable. The ELM prompt itself is still usable.
var errTarget = errors.New("cannot verify controller")

type decoder func(*DiagnosticRead, [][]byte) error

func (s *diagnosticScan) ask(group, name, command string, decode decoder) DiagnosticRead {
	if s.err != nil {
		return DiagnosticRead{}
	}
	if s.err = s.ctx.Err(); s.err != nil {
		return DiagnosticRead{}
	}
	// A corrupt bitmap must not turn an inspection into an unbounded poll.
	if len(s.report.Reads) >= 256 {
		s.err = errors.New("capture reached 256 requests. Read individual groups to continue")
		return DiagnosticRead{}
	}
	r := DiagnosticRead{Request: command, Name: name, Group: group, Time: time.Now().UTC(), Status: "ok"}
	lines, err := s.c.diagnosticCommand(s.ctx, command)
	if err == nil && len(s.report.Reads) == 0 && (s.source == 0x40 || s.source == 0xa1) &&
		len(lines) == 1 && strings.Join(strings.Fields(lines[0]), "") == "BUSINIT:...ERROR" && s.ctx.Err() == nil {
		r.InitialLines = lines
		lines, err = s.retryBodyInit(&r)
	}
	r.Lines = lines
	r.DurationMS = time.Since(r.Time).Milliseconds()
	if err != nil {
		r.Status = "interrupted"
		r.Note = err.Error()
		s.err = err
		if errors.Is(err, errTarget) {
			r.Status = "init_failed"
		} else if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
			s.err = fmt.Errorf("%w: %w", ErrDiagnosticLink, err)
		}
	} else if strings.HasPrefix(command, "AT") {
		decodeAdapter(&r)
	} else {
		payloads, parseErr := diagnosticPayloads(&r, s.source)
		if parseErr == nil && r.Status == "no_data" {
			s.explainSilence(&r)
		}
		if parseErr == nil && r.Status == "ok" {
			for _, data := range payloads {
				r.Data = append(r.Data, fmt.Sprintf("% X", data))
			}
			parseErr = decode(&r, payloads)
		}
		if parseErr != nil {
			r.Fields = nil
			r.Codes = nil
			r.Supported = nil
			r.DTCCount = nil
			r.MIL = nil
			r.SelectorOmitted = false
			r.Availability = ""
			if r.Status != "init_failed" {
				r.Status = "invalid"
			}
			r.Note = parseErr.Error()
			if s.source != 0 && errors.Is(parseErr, errTarget) {
				s.err = parseErr
			}
		}
		// A legacy handshake on its own isn't proof of a connection.
		// Only continue with other body requests after a valid KWP frame.
		if len(r.InitialLines) != 0 && s.err == nil && (r.Status == "no_data" || r.Status == "adapter_error" || r.Status == "invalid") {
			s.err = fmt.Errorf("%w: no verified reply from 0x%02X after initialization retries", errTarget, s.source)
		}
		if len(command) == 4 && command[:2] == "01" && !r.Page && (r.Status == "ok" || r.Status == "raw") {
			id, _ := strconv.ParseUint(command[2:], 16, 8)
			r.Watchable = true
			s.c.watchable[id] = true
		}
	}
	s.report.Reads = append(s.report.Reads, r)
	if s.progress != nil && s.err == nil {
		s.err = s.progress(r)
	}
	return r
}

// Look up evidence from this operation only. An absent read has no status.
func (s *diagnosticScan) previousRead(request string) DiagnosticRead {
	for _, r := range s.report.Reads {
		if r.Request == request {
			return r
		}
	}
	return DiagnosticRead{}
}

// NO DATA is silence, even if a separate counter reports zero. Keep that
// distinction visible in the journal, filters and the code summary.
func (s *diagnosticScan) explainSilence(r *DiagnosticRead) {
	// Use only the recorded NO DATA results for the matching profile.
	// Never suppress the request or infer unsupported from silence. For
	// service 03 require an independently observed zero count as well.
	known := s.grjEngine()
	if known {
		switch r.Request {
		case "0180", "0600", "050001", "050002", "050010", "050020":
			r.Availability = "profile_silence"
		}
	}
	switch r.Request {
	case "03":
		for _, prev := range s.report.Reads {
			if prev.Request == "0101" && prev.MIL != nil && prev.DTCCount != nil {
				if known && *prev.DTCCount == 0 {
					r.Availability = "profile_silence"
				}
				r.Note = fmt.Sprintf("0101 reported %d stored emission codes. No separate list was received", *prev.DTCCount)
				return
			}
		}
	case "0180":
		r.Note = "No availability page for 81–9F. Later Toyota pages are checked separately"
	case "0600":
		r.Note = "No standard component test list returned. Test outcomes are unknown"
	case "01B1", "01B7", "01B8", "01BC", "01BD", "01BE":
		if known && s.shortA0() {
			r.Availability = "profile_silence"
			r.Note = "Also silent in the 31 Dec capture with the same short 01A0 page. Support remains unknown"
		}
	case "01B4", "01B6":
		r.Note = "No response to this Toyota data-list request. Support on this vehicle is unknown"
	default:
		if r.Group == "oxygen" {
			r.Note = "No oxygen test list returned for this position. Live sensor readings use a separate service"
		}
	}
}

// Check KWP envelopes when enabled, the positive service, every
// echoed identifier and (for Mode 02/05) the frame or sensor number.
// One documented exception is the Prado's untagged SRS list response.
func diagnosticPayloads(r *DiagnosticRead, source byte) ([][]byte, error) {
	req, err := hex.DecodeString(r.Request)
	if err != nil || len(req) == 0 {
		return nil, errors.New("invalid request")
	}
	positive := slices.Clone(req)
	positive[0] += 0x40
	var payloads [][]byte
	pending := false
	for _, line := range r.Lines {
		line = strings.TrimPrefix(strings.Join(strings.Fields(line), ""), "SEARCHING...")
		if init, ok := strings.CutPrefix(line, "BUSINIT:"); ok {
			line, ok = strings.CutPrefix(strings.TrimLeft(init, "."), "OK")
			if !ok {
				if source != 0 {
					r.Status = "init_failed"
					return nil, fmt.Errorf("%w: K-line handshake with 0x%02X failed before data transfer", errTarget, source)
				}
				return nil, fmt.Errorf("%w: K-line initialisation failed", errTarget)
			}
		}
		if line == "" {
			continue
		}
		if r.Status != "ok" {
			return nil, errors.New("mixed or repeated adapter responses")
		}
		if source != 0 && (line == "UNABLETOCONNECT" || line == "BUSERROR" || line == "FBERROR") {
			return nil, fmt.Errorf("%w: K-line connection failed", errTarget)
		}
		if line == "NODATA" || line == "?" || line == "STOPPED" || line == "UNABLETOCONNECT" || strings.Contains(line, "ERROR") || line == "BUFFERFULL" {
			if len(payloads) > 0 {
				return nil, errors.New("incomplete response followed by an adapter error")
			}
			r.Status = "adapter_error"
			r.Note = "Adapter did not complete this request"
			if line == "NODATA" {
				r.Status = "no_data"
				r.Note = "No reply. Support is unknown"
			}
			continue
		}
		var data []byte
		if source != 0 {
			data, err = kwpPayload(line, source)
			if err != nil {
				return nil, fmt.Errorf("%w: %w", errTarget, err)
			}
		} else {
			data, err = hex.DecodeString(line)
		}
		if err != nil {
			return nil, errors.New("unexpected adapter text")
		}
		if len(data) == 3 && data[0] == 0x7f && data[1] == req[0] {
			if len(payloads) > 0 {
				return nil, errors.New("mixed positive and negative replies")
			}
			// J1979 §5.2.4.3.3 allows repeated "response pending"
			// before calibration verification data in the same exchange.
			if r.Request == "0906" && data[2] == 0x78 {
				pending = true
				continue
			}
			r.Status = "negative"
			r.Note = fmt.Sprintf("ECU declined · NRC %02X", data[2])
			switch data[2] {
			case 0x11, 0x12:
				r.Availability = "unsupported"
				r.Note = fmt.Sprintf("Service or parameter unsupported · NRC %02X", data[2])
			case 0x22:
				r.Note = "Conditions not met · NRC 22"
			case 0x31:
				r.Note = "Request out of range · NRC 31"
			case 0x78:
				r.Status = "pending"
				r.Note = "Response pending · NRC 78"
			}
			continue
		}
		if source == 0x58 && (r.Request == "130000" || r.Request == "1300FF") &&
			data[0] == 0x53 && !bytes.HasPrefix(data, positive) && srsCodePairs(data[1:]) != nil {
			// Validate the same strict layout as the unqualified SRS
			// read. A mismatched echo (00 FF vs 00 00) never qualifies.
			if len(payloads) > 0 {
				return nil, errors.New("ambiguous SRS list replies")
			}
			r.Note = "Selector not echoed. This reply cannot distinguish current from stored faults"
			r.SelectorOmitted = true
			payloads = append(payloads, data[1:])
			continue
		}
		if !bytes.HasPrefix(data, positive) || len(data) == len(positive) && req[0] != 0x13 {
			return nil, fmt.Errorf("expected % X and data", positive)
		}
		if r.SelectorOmitted {
			return nil, errors.New("mixed SRS list formats")
		}
		payloads = append(payloads, data[len(positive):])
	}
	if len(payloads) == 0 && r.Status == "ok" {
		if pending {
			r.Status = "pending"
			r.Note = "Response pending · NRC 78"
			return nil, nil
		}
		return nil, errors.New("empty adapter reply")
	}
	return payloads, nil
}

func one(fn func(*DiagnosticRead, []byte) error) decoder {
	return func(r *DiagnosticRead, frames [][]byte) error {
		if len(frames) != 1 {
			return fmt.Errorf("expected one reply, received %d", len(frames))
		}
		return fn(r, frames[0])
	}
}

// Each page contains 32 MSB-first bits. The low bit points to another
// availability page and is never a measurement. Stop at FF, without wrapping.
type support [256]bool

func (s *diagnosticScan) pages(group string, service, start byte, suffix string, follow bool) support {
	var ids support
	for base := int(start); base <= 0xe0; base += 32 {
		name := fmt.Sprintf("Supported IDs · %02X–%02X", base+1, min(base+32, 255))
		if service == 5 {
			for pos := range byte(8) {
				if suffix == fmt.Sprintf("%02X", 1<<pos) {
					name = "O₂ tests · " + s.c.format.location(pos) + " · " + name
					break
				}
			}
		}
		cmd := fmt.Sprintf("%02X%02X%s", service, base, suffix)
		r := s.ask(group, name, cmd, one(func(r *DiagnosticRead, data []byte) error {
			// K-line Mode 06 puts FF ahead of the mask and Mode 09 puts
			// message number 01 there. Never treat a CAN layout as K-line.
			if service == 6 || service == 9 {
				prefix := byte(0xff)
				if service == 9 {
					prefix = 1
				}
				if len(data) != 5 || data[0] != prefix {
					return fmt.Errorf("expected %02X and four mask bytes", prefix)
				}
				data = data[1:]
			}
			if cmd == "01A0" && len(data) == 2 {
				// Never zero-pad or shift the two observed bytes into a
				// made-up support mask. In particular don't enable a watch.
				r.Page = true
				r.raw("Only two of four mask bytes returned. A1–BF support unknown. Direct reads are independent of this mask")
				return nil
			}
			if len(data) != 4 {
				return errors.New("expected four mask bytes")
			}
			r.Page = true
			var unmapped []string
			for bit := 0; bit < 32 && base+bit+1 <= 255; bit++ {
				if data[bit/8]&(0x80>>(bit%8)) != 0 {
					id := base + bit + 1
					ids[id] = true
					r.Supported = append(r.Supported, fmt.Sprintf("%02X", id))
					// Keep every reported bit visible, including equipment
					// which has no reviewed read in this controller profile.
					if service == 0x21 && id%32 != 0 && id != 0xe1 && moduleSignals[s.report.Scope][byte(id)] == "" &&
						!(s.report.Scope == "srs-data" && srsDataID(id)) {
						unmapped = append(unmapped, fmt.Sprintf("21%02X", id))
					}
				}
			}
			if len(unmapped) > 0 {
				r.Note = "Advertised without a reviewed mapping. Skipped " + strings.Join(unmapped, ", ")
			}
			return nil
		}))
		if !follow || base == 0xe0 || r.Status != "ok" || !ids[base+32] {
			break
		}
	}
	return ids
}
