package obd

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"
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
