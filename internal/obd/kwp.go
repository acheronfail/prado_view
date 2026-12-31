package obd

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// initModule is used only with the fixed, physical P3 targets. After the
// read, the port owner must reinitialise the engine before sampling again.
func (c *Client) initModule(ctx context.Context, address byte) (adapter string, err error) {
	banner, err := c.diagnosticCommand(ctx, "ATZ")
	if err != nil {
		return adapter, err
	}
	adapter = strings.Join(banner, " ")
	if !strings.Contains(adapter, "ELM327") {
		return adapter, fmt.Errorf("expected ELM327 banner, got %q", banner)
	}
	// Use the existing adapter's 9600 baud slow init, with a different
	// physical target. TP4 has no automatic protocol search. H1 keeps
	// addresses and checksums. ATAL allows longer diagnostic replies.
	for _, cmd := range []string{"ATE0", "ATL0", "ATH1", "ATM0", "ATIB96", fmt.Sprintf("ATIIA%02X", address), fmt.Sprintf("ATSH81%02XF0", address), "ATTP4", "ATAL"} {
		if err := c.adapterOK(ctx, cmd); err != nil {
			return adapter, err
		}
	}
	return adapter, nil
}

func (c *Client) adapterOK(ctx context.Context, cmd string) error {
	lines, err := c.diagnosticCommand(ctx, cmd)
	if err != nil {
		return err
	}
	if len(lines) != 1 || lines[0] != "OK" {
		return fmt.Errorf("adapter rejected %s: %q", cmd, lines)
	}
	return nil
}

// Both P3 catalogues use the same 9600-baud physical addresses but
// longer timing values for Body and Driver Door (250 vs 55). Only
// retry their first standalone BUS INIT error. Keep the target, header,
// service, and checksum validation unchanged. ELM327 ST 50 gives 320 ms
// and KW0 permits older ISO protocol keyword variants during init.
// ATZ in ResumePrado restores the engine's normal adapter settings.
func (s *diagnosticScan) retryBodyInit(r *DiagnosticRead) ([]string, error) {
	// Close the adapter protocol and let the previous session expire on
	// the wire. Both P3 T15 records have 5000 at offset 36. The quiet
	// interval and post-init delay are experiments, not ELM register values.
	for _, cmd := range []string{"ATPC", "ATTP4", "ATIB96", fmt.Sprintf("ATIIA%02X", s.source), fmt.Sprintf("ATSH81%02XF0", s.source), "ATST50", "ATAT0", "ATKW0"} {
		lines, err := s.c.diagnosticCommand(s.ctx, cmd)
		if err != nil {
			return nil, err
		}
		if len(lines) != 1 || lines[0] != "OK" {
			return lines, fmt.Errorf("%w: first handshake failed and the adapter rejected %s", errTarget, cmd)
		}
	}
	s.bodyRetry = true
	select {
	case <-s.ctx.Done():
		return nil, s.ctx.Err()
	case <-time.After(5100 * time.Millisecond):
	}
	// Separate initialization from the read so the journal distinguishes
	// a failed handshake from a silent first request. Older adapters may
	// reject SI itself. Only '?' permits falling back to implicit slow init.
	lines, err := s.c.diagnosticCommand(s.ctx, "ATSI")
	r.SlowInitLines = lines
	if err != nil {
		return nil, err
	}
	if len(lines) != 1 {
		return lines, fmt.Errorf("%w: unexpected slow-init response from adapter", errTarget)
	}
	switch strings.Join(strings.Fields(lines[0]), "") {
	case "OK", "BUSINIT:...OK":
		select {
		case <-s.ctx.Done():
			return nil, s.ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	case "?":
	case "BUSINIT:...ERROR":
		return s.fastBodyInit(r)
	default:
		return lines, fmt.Errorf("%w: separate slow initialization failed for 0x%02X before %s", errTarget, s.source, r.Request)
	}
	return s.c.diagnosticCommand(s.ctx, r.Request)
}

// The recorded 40 and A1 sessions failed both slow starts before any
// data request reached the controller. Try one temporary KWP fast start.
// AT FI owns StartCommunication. Never send a second 81 or search addresses.
func (s *diagnosticScan) fastBodyInit(r *DiagnosticRead) ([]string, error) {
	for _, cmd := range []string{"ATPC", "ATKW1", "ATTP5", "ATIB96", fmt.Sprintf("ATSH81%02XF0", s.source), "ATAT0", "ATST50"} {
		lines, err := s.c.diagnosticCommand(s.ctx, cmd)
		if err != nil {
			return lines, err
		}
		if len(lines) != 1 || lines[0] != "OK" {
			return lines, fmt.Errorf("%w: slow initialization failed and the adapter rejected %s before fast initialization", errTarget, cmd)
		}
	}
	lines, err := s.c.diagnosticCommand(s.ctx, "ATFI")
	r.FastInitLines = lines
	if err != nil {
		return lines, err
	}
	if len(lines) == 1 {
		switch strings.Join(strings.Fields(lines[0]), "") {
		case "OK", "BUSINIT:...OK":
			select {
			case <-s.ctx.Done():
				return nil, s.ctx.Err()
			case <-time.After(250 * time.Millisecond):
				return s.c.diagnosticCommand(s.ctx, r.Request)
			}
		case "?":
			return lines, fmt.Errorf("%w: adapter rejected AT FI after both slow starts failed", errTarget)
		}
	}
	return lines, fmt.Errorf("%w: slow and fast initialization failed for 0x%02X before %s", errTarget, s.source, r.Request)
}

// Decode the short, physically addressed KWP frames returned with ATH1.
func kwpPayload(s string, source byte) ([]byte, error) {
	frame, err := hex.DecodeString(s)
	if err != nil || len(frame) < 5 || frame[0]&0xc0 != 0x80 || int(frame[0]&0x3f) != len(frame)-4 {
		return nil, fmt.Errorf("missing or malformed KWP frame %q", s)
	}
	if frame[1] != 0xf0 || frame[2] != source {
		return nil, fmt.Errorf("unexpected KWP destination/source %02X/%02X", frame[1], frame[2])
	}
	var sum byte
	for _, b := range frame[:len(frame)-1] {
		sum += b
	}
	if sum != frame[len(frame)-1] {
		return nil, fmt.Errorf("invalid KWP checksum in %q", s)
	}
	data := frame[3 : len(frame)-1]
	return data, nil
}
