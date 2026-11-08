package protocol

import (
	"encoding/binary"
	"fmt"
)

// WriteFuelControlFlags permits only the two control bits used by AEB's normal
// fuel switch. All other flag bits must be preserved by the caller's fresh read.
// Captured legacy vector3 writes use command34 and a validated empty ACK.
func (c *Client) WriteFuelControlFlags(before, after []byte) error {
	if c.Version > 1 {
		return fmt.Errorf("fuel control is unverified for protocol version %d", c.Version)
	}
	if len(before) != 4 || len(after) != 4 {
		return fmt.Errorf("fuel control requires four flag bytes")
	}
	if (binary.LittleEndian.Uint32(before)^binary.LittleEndian.Uint32(after)) & ^uint32(0x1800) != 0 {
		return fmt.Errorf("fuel control cannot change unrelated flags")
	}
	if binary.LittleEndian.Uint16(before) == binary.LittleEndian.Uint16(after) {
		return nil
	}
	body := append([]byte{0x34, 3}, after...)
	reply, err := c.exchange(body)
	if err != nil {
		return fmt.Errorf("write fuel control: %w", err)
	}
	if len(reply) != 0 {
		return fmt.Errorf("unexpected fuel-control acknowledgement payload %x", reply)
	}
	return nil
}
