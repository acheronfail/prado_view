package obd

import (
	"errors"
	"fmt"
)

func (s *diagnosticScan) monitorTests(f pidFormat) {
	// Service 06 before CAN uses manufacturer TIDs, component IDs and
	// unsigned values. The modern CAN monitor/unit tables do not apply.
	tests := s.pages("monitors", 6, 0, "", true)
	for id, available := range tests {
		if !available || id%32 == 0 {
			continue
		}
		s.ask("monitors", fmt.Sprintf("Monitor test %02X", id), fmt.Sprintf("06%02X", id), decodeMonitor)
	}
	// Mode 05 uses a one-hot sensor mask, not a numeric sensor index.
	// Never infer the installed sensors from a template of this engine.
	for index := range byte(8) {
		bit := byte(1 << index)
		if f.locations&bit == 0 {
			continue
		}
		suffix := fmt.Sprintf("%02X", bit)
		tests := s.pages("oxygen", 5, 0, suffix, true)
		for id, available := range tests {
			if !available || id%32 == 0 {
				continue
			}
			name := oxygenTests[id]
			if name == "" {
				name = fmt.Sprintf("O₂ test %02X", id)
			}
			s.ask("oxygen", f.location(index)+" · "+name, fmt.Sprintf("05%02X%s", id, suffix),
				one(func(r *DiagnosticRead, d []byte) error { return decodeOxygen(r, id, d) }))
		}
	}
}

func decodeMonitor(r *DiagnosticRead, frames [][]byte) error {
	var seen [256]bool
	for _, d := range frames {
		if len(d) != 5 {
			return lengthError(len(d), 5)
		}
		if seen[d[0]] {
			return errors.New("duplicate component and limit type")
		}
		seen[d[0]] = true
		kind := "max"
		if d[0]&0x80 != 0 {
			kind = "min"
		}
		r.field(fmt.Sprintf("Component %02X", d[0]&0x7f), fmt.Sprintf("%d · %s %d", int(word(d[1:])), kind, int(word(d[3:]))))
	}
	r.Note = "Raw counts and limits. Test meanings and completion depend on the ECU"
	return nil
}

var oxygenTests = map[int]string{
	1: "Rich → lean threshold", 2: "Lean → rich threshold",
	3: "Lower switching threshold", 4: "Upper switching threshold",
	5: "Rich → lean time", 6: "Lean → rich time", 7: "Minimum voltage", 8: "Maximum voltage",
	9: "Transition interval", 10: "Sensor period",
}

func decodeOxygen(r *DiagnosticRead, id int, d []byte) error {
	width := 3
	if id <= 4 {
		width = 1
	}
	if len(d) != width {
		return lengthError(len(d), width)
	}
	var scale float64
	var unit string
	switch {
	case id <= 4, id == 7, id == 8:
		scale = 0.005
		unit = "V"
	case id == 5, id == 6:
		scale = 0.004
		unit = "s"
	case id == 9, id == 10:
		scale = 0.04
		unit = "s"
	case id >= 0x21 && id <= 0x7f:
		// Appendix C specifies units and scale by manufacturer TID
		// range even though the individual test names are ECU specific.
		index := id/16 - 2
		scale = []float64{0.004, 0.04, 0.005, 0.05, 0.1, 1}[index]
		unit = []string{"s", "s", "V", "V", "Hz", "counts"}[index]
	default:
		r.raw("Manufacturer oxygen test")
		return nil
	}
	if width == 3 {
		if d[1] > d[2] {
			return errors.New("test minimum exceeds maximum")
		}
		r.Note = "Check monitor readiness before interpreting these limits"
	}
	for i, b := range d {
		r.number([]string{"Value", "Minimum", "Maximum"}[i], float64(b)*scale, unit)
	}
	return nil
}
