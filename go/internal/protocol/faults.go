package protocol

import "fmt"

// ClearFaultByte implements the original diagnosis handler's zero write to
// normal fault-vector29 elements0..4. It never accepts another record or value.
// EXE505724 ->550b1c -> DLL419dfc/419f58 (legacy/v2).
func (c *Client) ClearFaultByte(index byte) error {
	if index >= 5 {
		return fmt.Errorf("fault byte index must be 0–4")
	}
	if c.Version > 2 {
		return fmt.Errorf("unsupported protocol version %d", c.Version)
	}
	body := []byte{0x12, 29, index, 0}
	if c.Version == 2 {
		body = []byte{0x13, 29, 0, index, 0}
	}
	return c.faultWrite(body)
}

// FinishFaultClear writes scalar78=0, the additional step at EXE4a9248..4a9257.
// This is not the operating-hours reset (records59/60 and86).
func (c *Client) FinishFaultClear() error {
	if c.Version > 2 {
		return fmt.Errorf("unsupported protocol version %d", c.Version)
	}
	body := []byte{0x11, 78, 0}
	if c.Version == 2 {
		body = []byte{0x12, 78, 0, 0}
	}
	return c.faultWrite(body)
}
func (c *Client) faultWrite(body []byte) error {
	payload, err := c.exchange(body)
	if err != nil {
		return fmt.Errorf("clear fault status: %w", err)
	}
	if len(payload) != 0 {
		return fmt.Errorf("unexpected fault-clear acknowledgement payload %x", payload)
	}
	return nil
}
