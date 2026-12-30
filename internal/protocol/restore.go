package protocol

import (
	"errors"
	"fmt"
)

// ConfigurationWrite is an already validated legacy restore-plan operation.
// The acquisition owner must derive Data from a fresh read and a reviewed file.
// Unrepresented runtime bytes must be retained. No ECU address discovery or
// retry is performed here. Row/Column use -1 when absent.
type ConfigurationWrite struct {
	Record      uint16
	Row, Column int
	Vector      bool
	Data        []byte
}

// ConfigurationWriteBody follows the native short/variable payload encodings
// independently observed throughout the 2026-11-09 AEB bulk-load capture.
func ConfigurationWriteBody(w ConfigurationWrite) ([]byte, error) {
	if w.Record >= 255 || w.Row < -1 || w.Row > 255 || w.Column < -1 || w.Column > 255 || (w.Column >= 0 && (w.Row < 0 || w.Vector)) || len(w.Data) == 0 {
		return nil, fmt.Errorf("invalid legacy configuration write")
	}
	var payload []byte
	if w.Row >= 0 {
		payload = append(payload, byte(w.Row))
	}
	if w.Column >= 0 {
		payload = append(payload, byte(w.Column))
	}
	payload = append(payload, w.Data...)
	op := byte(0x10)
	if w.Vector {
		op = 0x30
	}
	if len(payload) > 253 {
		return nil, fmt.Errorf("configuration write too large")
	}
	if len(payload) <= 6 {
		return append([]byte{op | byte(len(payload)), byte(w.Record)}, payload...), nil
	}
	return append([]byte{op | 7, byte(w.Record), byte(len(payload) + 1)}, payload...), nil
}

func (c *Client) WriteConfiguration(w ConfigurationWrite) error {
	if c.Version != 0 {
		return fmt.Errorf("configuration restore requires the verified legacy profile")
	}
	body, err := ConfigurationWriteBody(w)
	if err != nil {
		return err
	}
	ack, err := c.exchange(body)
	if err != nil {
		return fmt.Errorf("write configuration record %d: %w", w.Record, err)
	}
	if len(ack) != 0 {
		return fmt.Errorf("unexpected configuration-write acknowledgement")
	}
	return nil
}

// BeginConfiguration is the mode0x10 preamble captured before native core writes.
func (c *Client) BeginConfiguration() error {
	if c.Version != 0 {
		return fmt.Errorf("configuration restore requires the verified legacy profile")
	}
	reply, err := c.exchange([]byte{1, 0x11, 0})
	if err != nil {
		return fmt.Errorf("begin configuration: %w", err)
	}
	if len(reply) != 1 || reply[0] != 1 {
		return fmt.Errorf("ECU did not accept configuration preamble")
	}
	return nil
}

// FinalizeConfiguration sends the captured finalisation and disconnect.
// Any failure stops the caller: never retry finalisation after an uncertain ACK.
// The owner waits before ReconnectConfiguration, then verifies identity/settings.
func (c *Client) FinalizeConfiguration() error {
	if c.Version != 0 {
		return fmt.Errorf("configuration restore requires the verified legacy profile")
	}
	ack, err := c.exchange([]byte{1, 0x12, 0})
	if err != nil {
		return fmt.Errorf("finalise configuration: %w", err)
	}
	if len(ack) != 0 {
		return fmt.Errorf("unexpected finalisation acknowledgement")
	}
	_, err = c.exchange([]byte{0, 1})
	var status *StatusError
	if !errors.As(err, &status) || status.Status != 0x96 || len(status.Payload) != 0 {
		return fmt.Errorf("unexpected configuration disconnect response: %v", err)
	}
	return nil
}

func (c *Client) ReconnectConfiguration() error {
	version, err := c.Connect()
	if err != nil {
		return err
	}
	if version != 0 {
		return fmt.Errorf("ECU protocol changed during restore")
	}
	return nil
}
