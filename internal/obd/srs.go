package obd

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"reflect"
	"strings"
)

// SRSRead is one completed KWP read. Keep the frames even for negative
// responses. E1/E2 layouts have not been confirmed on the Australian J120.
type SRSRead struct {
	Request    string           `json:"request"`
	Frames     []string         `json:"frames"`
	LocalData  []string         `json:"local_data,omitempty"`
	Count      *int             `json:"possible_count,omitempty"`
	Negative   string           `json:"negative_response,omitempty"`
	Candidates []string         `json:"candidate_dtcs,omitempty"`
	Codes      []DiagnosticCode `json:"codes,omitempty"`
}

type DiagnosticExchange struct {
	Time      string `json:"time"`
	Direction string `json:"direction"`
	Hex       string `json:"hex"`
	Text      string `json:"text"`
	Error     string `json:"error,omitempty"`
}

type SRSReport struct {
	Label          string               `json:"label,omitempty"`
	Trace          []DiagnosticExchange `json:"trace,omitempty"`
	OperationID    string               `json:"operation_id,omitempty"`
	LogFile        string               `json:"log_file,omitempty"`
	CapturedAt     string               `json:"captured_at,omitempty"`
	ClearRaw       string               `json:"clear_raw,omitempty"`
	SnapshotID     string               `json:"snapshot_id,omitempty"`
	ClearAttempted bool                 `json:"clear_attempted,omitempty"`
	ClearReply     *SRSRead             `json:"clear_reply,omitempty"`
	Error          string               `json:"error,omitempty"`
	Adapter        string               `json:"adapter"`
	Reads          []SRSRead            `json:"reads"`
	Note           string               `json:"note"`
}

// ReadPradoSRS is a single experimental session. Never return an engine
// polling client for this address. No caller-supplied headers or services.
func ReadPradoSRS(ctx context.Context, transport io.ReadWriter) (SRSReport, error) {
	return pradoSRS(ctx, transport, nil, false)
}

// ClearPradoSRS is only for a confirmed, saved snapshot on the same connection.
// Check speed and RPM on the engine profile before switching physical targets.
func (engine *Client) ClearPradoSRS(ctx context.Context, transport io.ReadWriter, before SRSReport) (SRSReport, error) {
	if before.Error != "" || len(before.Reads) != 3 || len(before.Reads[2].Candidates) == 0 {
		return SRSReport{}, fmt.Errorf("read the SRS codes before clearing")
	}
	for _, pid := range []struct {
		id   byte
		size int
	}{{0x0d, 1}, {0x0c, 2}} {
		data, err := engine.readPID(ctx, pid.id, pid.size)
		if err != nil || len(data) != pid.size {
			return SRSReport{}, fmt.Errorf("cannot verify speed and RPM, clear blocked")
		}
		for _, b := range data {
			if b != 0 {
				return SRSReport{}, fmt.Errorf("park with the engine off before clearing SRS codes")
			}
		}
	}
	return pradoSRS(ctx, transport, &before, false)
}

// ReadPradoSRSAvailability asks only for local identifier 00. The GRJ
// returned B0 FE 00 00. The optional data scan is a separate request.
func ReadPradoSRSAvailability(ctx context.Context, transport io.ReadWriter) (SRSReport, error) {
	return pradoSRS(ctx, transport, nil, true)
}

func pradoSRS(ctx context.Context, transport io.ReadWriter, before *SRSReport, availability bool) (report SRSReport, err error) {
	defer func() {
		if err != nil {
			report.Error = err.Error()
		}
	}()
	report.Note = "21E1 and 21E2 may count present and past faults. The status of each code is unknown. This snapshot cannot confirm the system is fault-free."
	requests := []string{"21E1", "21E2", "13"}
	if availability {
		requests = []string{"2100"}
		report.Note = "Experimental identifier availability request. A response does not establish live sensor support."
	}
	c := &Client{input: bufio.NewReader(transport), output: transport}
	report.Adapter, err = c.initModule(ctx, 0x58)
	if err != nil {
		return report, err
	}
	// End the adapter's periodic K-line traffic even on a malformed reply.
	defer func() {
		if closeErr := c.adapterOK(context.WithoutCancel(ctx), "ATPC"); err == nil {
			err = closeErr
		}
	}()
	// Toyota current/history candidates, then ISO 14230 ReadDTC.
	// Each is requested once. No retries or fallback to other controllers.
	positive := false
	for _, request := range requests {
		lines, e := c.diagnosticCommand(ctx, request)
		if e != nil {
			return report, e
		}
		read, e := parseSRS(request, lines)
		if e != nil {
			return report, fmt.Errorf("SRS %s: %w", request, e)
		}
		report.Reads = append(report.Reads, read)
		if read.Negative == "" {
			positive = true
		} else if read.Negative != "11" && read.Negative != "12" && read.Negative != "31" {
			return report, fmt.Errorf("SRS %s rejected (NRC %s)", request, read.Negative)
		}
	}
	if !positive && !availability {
		return report, fmt.Errorf("SRS controller declined all reads")
	}
	if before != nil {
		if before.Adapter != report.Adapter || !reflect.DeepEqual(before.Reads, report.Reads) {
			return report, fmt.Errorf("SRS responses changed, read again before clearing")
		}
		for _, r := range report.Reads {
			if r.Negative != "" || len(r.Frames) != 1 {
				return report, fmt.Errorf("clear blocked by incomplete or ambiguous snapshot")
			}
		}
		if err := ctx.Err(); err != nil {
			return report, err
		}
		// ISO 14230-3 §8.5. One physically addressed request without a
		// manufacturer-specific group. Never retry, even on a lost reply.
		report.ClearAttempted = true
		lines, e := c.diagnosticCommand(ctx, "14")
		if e != nil {
			return report, fmt.Errorf("clear outcome unknown: %w", e)
		}
		reply, e := parseSRS("14", lines)
		if e != nil || len(reply.Frames) != 1 {
			return report, fmt.Errorf("unverified clear reply %q, outcome unknown", lines)
		}
		report.ClearReply = &reply
		if reply.Negative != "" {
			return report, fmt.Errorf("clear not acknowledged (NRC %s)", reply.Negative)
		}
	}
	return report, nil
}

// Both 13 and the optional list selectors returned 53 91 53 on the
// GRJ. That single pair agrees with lamp code 25. Other uncounted
// pairs could be truncated counted lists and must stay unconfirmed.
func srsCodePairs(d []byte) []byte {
	switch {
	case len(d) == 2 && d[0] == 0x91 && d[1] == 0x53:
		return d
	case len(d) >= 1 && len(d) == 1+2*int(d[0]):
		return d[1:]
	}
	return nil
}

func parseSRS(request string, lines []string) (SRSRead, error) {
	read := SRSRead{Request: request}
	for _, line := range lines {
		s := strings.Join(strings.Fields(line), "")
		if init, found := strings.CutPrefix(s, "BUSINIT:"); found {
			tail, ok := strings.CutPrefix(strings.TrimLeft(init, "."), "OK")
			if !ok {
				return read, fmt.Errorf("K-line initialization failed (%s), compatibility unknown", line)
			}
			s = tail
		}
		if s == "NODATA" {
			return read, fmt.Errorf("adapter returned NO DATA, SRS support unknown")
		}
		if s == "" {
			continue
		}
		data, err := kwpPayload(s, 0x58)
		if err != nil {
			return read, err
		}
		if read.Negative != "" || (data[0] == 0x7f && len(read.Frames) > 0) {
			return read, fmt.Errorf("ambiguous KWP responses %q", lines)
		}
		switch {
		case len(data) == 3 && data[0] == 0x7f && fmt.Sprintf("%02X", data[1]) == request[:2]:
			read.Negative = fmt.Sprintf("%02X", data[2])
		case request == "14" && len(data) == 1 && data[0] == 0x54:
			// Acknowledgement only. A new snapshot is needed to check the result.
		case request == "13" && data[0] == 0x53:
			pairs := srsCodePairs(data[1:])
			for len(pairs) > 0 {
				a, b := pairs[0], pairs[1]
				pairs = pairs[2:]
				if a == 0 && b == 0 {
					continue
				}
				code := diagnosticCode(a, b)
				code.Candidate = true
				read.Candidates = append(read.Candidates, code.Code)
				read.Codes = append(read.Codes, code)
			}
		case len(data) >= 3 && data[0] == 0x61 && fmt.Sprintf("21%02X", data[1]) == request:
			// Slots 7 and 8 use byte A. Keep the second byte and all
			// frames intact. Do not infer per-code status or clearability.
			if (request == "21E1" || request == "21E2") && len(data) == 4 && len(read.Frames) == 0 {
				count := int(data[2])
				read.Count = &count
			} else {
				read.Count = nil
			}
			read.LocalData = append(read.LocalData, fmt.Sprintf("% X", data[2:]))
		default:
			return read, fmt.Errorf("unexpected KWP service or identifier in %q", line)
		}
		read.Frames = append(read.Frames, s)
	}
	if len(read.Frames) == 0 {
		return read, fmt.Errorf("no KWP response")
	}
	return read, nil
}
