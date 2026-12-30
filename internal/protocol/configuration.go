package protocol

import (
	"github.com/acheronfail/prado_view/internal/temperature"
	"fmt"
)

// WriteChangeover permits only the verified scalar handlers. AEB 509d64
// writes record16 as a word; 509de3 writes record17 as a byte, through 550a1c
// and DLL419848. Parameter15 uses native inverse4f65c0 and a byte write. No generic configuration-write API is exposed.
func (c *Client) WriteChangeover(record, value uint16) error {
	if c.Version != 0 {
		return fmt.Errorf("changeover writes require the verified legacy profile")
	}
	var body []byte
	switch record {
	case 16:
		rpm := value & 0xfffe
		if rpm < 400 || rpm > 3000 || rpm%50 != 0 {
			return fmt.Errorf("invalid changeover speed")
		}
		body = []byte{0x12, 16, byte(value), byte(value >> 8)}
	case 15:
		if !temperature.ValidDefaultRaw(value) {
			return fmt.Errorf("invalid reducer-temperature threshold")
		}
		body = []byte{0x11, 15, byte(value)}
	case 17:
		if value > 250 {
			return fmt.Errorf("invalid changeover delay")
		}
		body = []byte{0x11, 17, byte(value)}
	default:
		return fmt.Errorf("unsupported configuration write")
	}
	ack, err := c.exchange(body)
	if err != nil {
		return fmt.Errorf("write changeover record %d: %w", record, err)
	}
	if len(ack) != 0 {
		return fmt.Errorf("unexpected configuration-write acknowledgement")
	}
	return nil
}
