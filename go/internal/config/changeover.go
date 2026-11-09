package config

import (
	"encoding/binary"
	"fmt"
)

// Changeover is the exact pair of native scalar values, including record 16's
// mode bit. Keep these raw values for optimistic concurrency checks.
type Changeover struct {
	Speed uint16 `json:"speed"`
	Delay uint16 `json:"delay"`
}

func (c Changeover) Validate() error {
	rpm := c.Speed & 0xfffe
	if rpm < 400 || rpm > 3000 || rpm%50 != 0 || c.Delay > 250 {
		return fmt.Errorf("choose 400–3000 rpm in steps of 50, and a delay of 0–250 seconds")
	}
	return nil
}

func ReadChangeover(reads []ReadResult) (*Changeover, error) {
	var speed, delay []byte
	for _, r := range reads {
		if !r.Available || r.Row != -1 || r.Column != -1 || r.Vector {
			continue
		}
		switch r.Record {
		case 16:
			speed = r.Data
		case 17:
			delay = r.Data
		}
	}
	if len(speed) != 2 || len(delay) != 1 {
		return nil, fmt.Errorf("changeover settings are unavailable; read the ECU again")
	}
	return &Changeover{Speed: binary.LittleEndian.Uint16(speed), Delay: uint16(delay[0])}, nil
}
