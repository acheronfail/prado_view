package config

import (
	"github.com/acheronfail/prado_view/internal/temperature"
	"encoding/binary"
	"fmt"
)

// Changeover retains native scalar values for optimistic concurrency checks.
// A nil temperature means the client is not editing that optional setting.
type Changeover struct {
	Speed       uint16  `json:"speed"`
	Delay       uint16  `json:"delay"`
	Temperature *uint16 `json:"temperature,omitempty"`
}

func (c Changeover) Validate() error {
	rpm := c.Speed & 0xfffe
	if rpm < 400 || rpm > 3000 || rpm%50 != 0 || c.Delay > 250 {
		return fmt.Errorf("choose 400–3000 rpm in steps of 50, and a delay of 0–250 seconds")
	}
	if c.Temperature != nil && !temperature.ValidDefaultRaw(*c.Temperature) {
		return fmt.Errorf("choose a reducer temperature from −40 to 120°C")
	}
	return nil
}

// Matches compares supplied settings with an observed snapshot. Older clients
// can omit temperature, preserving it while changing only speed and delay.
func (c Changeover) Matches(actual Changeover) bool {
	return c.Speed == actual.Speed && c.Delay == actual.Delay && (c.Temperature == nil || (actual.Temperature != nil && *c.Temperature == *actual.Temperature))
}

type ChangeoverWrite struct{ Record, Value uint16 }

func (c Changeover) ChangesFrom(before Changeover) []ChangeoverWrite {
	var writes []ChangeoverWrite
	if c.Speed != before.Speed {
		writes = append(writes, ChangeoverWrite{16, c.Speed})
	}
	if c.Delay != before.Delay {
		writes = append(writes, ChangeoverWrite{17, c.Delay})
	}
	if c.Temperature != nil && (before.Temperature == nil || *c.Temperature != *before.Temperature) {
		writes = append(writes, ChangeoverWrite{15, *c.Temperature})
	}
	return writes
}
func DefaultTemperatureProfile(flags, selector []byte) bool {
	if len(flags) != 4 || (len(selector) != 1 && len(selector) != 2) || flags[2]&4 != 0 {
		return false
	}
	for _, b := range selector {
		if b != 0 {
			return false
		}
	}
	return true
}
func ReadChangeover(reads []ReadResult) (*Changeover, error) {
	var speed, delay, threshold, flags, selector []byte
	for _, r := range reads {
		if !r.Available || r.Row != -1 || r.Column != -1 {
			continue
		}
		if r.Record == 3 && r.Vector {
			flags = r.Data
			continue
		}
		if r.Vector {
			continue
		}
		switch r.Record {
		case 16:
			speed = r.Data
		case 17:
			delay = r.Data
		case 15:
			threshold = r.Data
		case 134:
			selector = r.Data
		}
	}
	if len(speed) != 2 || len(delay) != 1 {
		return nil, fmt.Errorf("changeover settings are unavailable; read the ECU again")
	}
	result := &Changeover{Speed: binary.LittleEndian.Uint16(speed), Delay: uint16(delay[0])}
	if len(threshold) == 1 && DefaultTemperatureProfile(flags, selector) && temperature.ValidDefaultRaw(uint16(threshold[0])) {
		raw := uint16(threshold[0])
		result.Temperature = &raw
	}
	return result, nil
}
