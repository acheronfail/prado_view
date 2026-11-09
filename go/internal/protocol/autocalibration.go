package protocol

import "fmt"

// RequestCalibrationStart sends the native legacy calibration start request.
// The returned bytes are the transport reply, not interpreted ECU acceptance.
// This is an internal protocol primitive: the acquisition owner must establish
// capabilities, preserve a complete backup and own the entire runtime lifecycle.
// GUI calibration actions use the acquisition owner, never these calls directly.
func (c *Client) RequestCalibrationStart() ([]byte, error) {
	return c.calibrationExchange(0x13, nil, 2)
}

// ReadCalibrationStatus returns a complete native five-byte poll buffer. It
// rejects short replies rather than supplying AEB's ASCII initialiser bytes.
func (c *Client) ReadCalibrationStatus() ([]byte, error) {
	b, err := c.calibrationExchange(0x14, nil, 5)
	if err != nil {
		return nil, err
	}
	if len(b) != 5 {
		return nil, fmt.Errorf("calibration status requires five bytes; received %d", len(b))
	}
	return b, nil
}

// RequestCalibrationStop retains the unclassified native reply. A successful
// exchange alone does not prove cancellation or restore the original settings.
func (c *Client) RequestCalibrationStop() ([]byte, error) {
	return c.calibrationExchange(0x15, nil, 2)
}

// RequestCalibrationFinalise is distinct from FinalizeConfiguration: it sends
// the calibration finalise request without configuration's captured disconnect.
// Reconnect, readiness and full configuration readback belong to the owner.
func (c *Client) RequestCalibrationFinalise() ([]byte, error) {
	return c.calibrationExchange(0x12, []byte{0}, 2)
}

func (c *Client) calibrationExchange(operation byte, payload []byte, capacity int) ([]byte, error) {
	if c.Version != 0 {
		return nil, fmt.Errorf("calibration requires the researched legacy protocol")
	}
	// Native ProtoAeb.dll 418368 emits the outgoing byte count and operation,
	// followed by that many payload bytes. Its other argument is RX capacity.
	body := append([]byte{byte(len(payload)), operation}, payload...)
	reply, err := c.exchange(body)
	if err != nil {
		return nil, fmt.Errorf("calibration operation 0x%02x: %w", operation, err)
	}
	if len(reply) > capacity {
		return nil, fmt.Errorf("calibration operation 0x%02x returned %d bytes; native capacity %d", operation, len(reply), capacity)
	}
	return reply, nil
}
