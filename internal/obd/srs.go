package obd

import (
	"bufio"
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
)

// SRSRead is one completed KWP read. Keep the frames even for negative
// responses. E1/E2 layouts have not been confirmed on the Australian J120.
type SRSRead struct {
	Request    string   `json:"request"`
	Frames     []string `json:"frames"`
	Negative   string   `json:"negative_response,omitempty"`
	Candidates []string `json:"candidate_dtcs,omitempty"`
}

type SRSReport struct {
	Error   string    `json:"error,omitempty"`
	Adapter string    `json:"adapter"`
	Reads   []SRSRead `json:"reads"`
	Note    string    `json:"note"`
}

// ReadPradoSRS is a single experimental session. Never return an engine
// polling client for this address. No caller-supplied headers or services.
func ReadPradoSRS(ctx context.Context, transport io.ReadWriter) (report SRSReport, err error) {
	defer func() {
		if err != nil {
			report.Error = err.Error()
		}
	}()
	report.Note = "Experimental Toyota K-line profile. Compare with the SRS lamp. This snapshot cannot confirm the system is fault-free."
	c := &Client{input: bufio.NewReader(transport), output: transport}
	banner, err := c.srsCommand(ctx, "ATZ")
	if err != nil {
		return report, err
	}
	report.Adapter = strings.Join(banner, " ")
	if !strings.Contains(report.Adapter, "ELM327") {
		return report, fmt.Errorf("expected ELM327 banner, got %q", banner)
	}
	// Use the existing adapter's 9600 baud slow init, with a different
	// physical target. TP4 has no automatic protocol search. H1 keeps
	// addresses and checksums. ATAL allows longer diagnostic replies.
	for _, cmd := range []string{"ATE0", "ATL0", "ATH1", "ATM0", "ATIB96", "ATIIA58", "ATSH8158F0", "ATTP4", "ATAL"} {
		if err := c.srsOK(ctx, cmd); err != nil {
			return report, err
		}
	}
	// End the adapter's periodic K-line traffic even on a malformed reply.
	defer func() {
		if closeErr := c.srsOK(ctx, "ATPC"); err == nil {
			err = closeErr
		}
	}()
	// Toyota current/history candidates, then ISO 14230 ReadDTC.
	// Each is requested once. No retries or fallback to other controllers.
	positive := false
	for _, request := range []string{"21E1", "21E2", "13"} {
		lines, e := c.srsCommand(ctx, request)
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
	if !positive {
		return report, fmt.Errorf("SRS controller declined all reads")
	}
	return report, nil
}

// A shared adapter must be at a prompt before engine polling can resume.
// Honor cancellation between commands, draining the bounded transport reply
// for a command already in flight.
func (c *Client) srsCommand(ctx context.Context, cmd string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return c.command(context.WithoutCancel(ctx), cmd)
}

func (c *Client) srsOK(ctx context.Context, cmd string) error {
	lines, err := c.srsCommand(ctx, cmd)
	if err != nil {
		return err
	}
	if len(lines) != 1 || lines[0] != "OK" {
		return fmt.Errorf("adapter rejected %s: %q", cmd, lines)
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
		frame, err := hex.DecodeString(s)
		if err != nil || len(frame) < 6 || frame[0]&0xc0 != 0x80 || int(frame[0]&0x3f) != len(frame)-4 {
			return read, fmt.Errorf("missing or malformed KWP frame %q", line)
		}
		if frame[1] != 0xf0 || frame[2] != 0x58 {
			return read, fmt.Errorf("unexpected KWP destination/source %02X/%02X", frame[1], frame[2])
		}
		var sum byte
		for _, b := range frame[:len(frame)-1] {
			sum += b
		}
		if sum != frame[len(frame)-1] {
			return read, fmt.Errorf("invalid KWP checksum in %q", line)
		}
		data := frame[3 : len(frame)-1]
		if read.Negative != "" || (data[0] == 0x7f && len(read.Frames) > 0) {
			return read, fmt.Errorf("ambiguous KWP responses %q", lines)
		}
		switch {
		case len(data) == 3 && data[0] == 0x7f && fmt.Sprintf("%02X", data[1]) == request[:2]:
			read.Negative = fmt.Sprintf("%02X", data[2])
		case request == "13" && data[0] == 0x53:
			// Only interpret complete counted J2012 pairs. Other Toyota
			// layouts (including uncounted pairs) remain raw evidence.
			if len(data) == 2+2*int(data[1]) {
				for i := 2; i < len(data); i += 2 {
					a, b := data[i], data[i+1]
					if a == 0 && b == 0 {
						continue
					}
					code := fmt.Sprintf("%c%02X%02X", "PCBU"[a>>6], a&63, b)
					read.Candidates = append(read.Candidates, code)
				}
			}
		case len(data) >= 3 && data[0] == 0x61 && fmt.Sprintf("21%02X", data[1]) == request:
			// Preserve vendor-specific payload without assigning status bits.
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
