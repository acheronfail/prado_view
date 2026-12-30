package obd

import (
	"bytes"
	"fmt"
	"slices"
)

func (s *diagnosticScan) shortA0() bool {
	page := s.previousRead("01A0")
	return page.Status == "raw" && len(page.Data) == 1 && page.Data[0] == "E0 C1"
}

func (s *diagnosticScan) grjEngine() bool {
	page := s.previousRead("0100")
	return s.source == 0 && page.Status == "ok" && len(page.Data) == 1 && page.Data[0] == "BF 9F A8 91"
}

func (s *diagnosticScan) powertrain(scope string) {
	all := scope == "all"
	detailed := all || scope == "sensors" || scope == "toyota"
	enabled := s.pages("support", 1, 0, "", detailed || scope == "monitors")
	format := &s.c.format

	// Fetch the two readings used to check the fault report before longer
	// sensor lists. A missing count is not a zero count.
	var stored *int
	if scope != "toyota" && enabled[1] {
		status := s.sensor(1, 1, format)
		if status.Status == "ok" {
			stored = status.DTCCount
		}
	}
	if all || scope == "codes" {
		s.ask("codes", "Stored emission codes", "03", decodeCodes(stored))
		s.ask("codes", "Pending emission codes", "07", decodeCodes(nil))
	}
	// The Prado answers the P3 pages independently of the standard
	// chain. The codes and monitors views also need the E0 page.
	if scope != "sensors" {
		first := 0xe0
		if all || scope == "toyota" {
			first = 0x80
		}
		for base := first; base <= 0xe0; base += 32 {
			if !enabled[base] {
				page := s.pages("support", 1, byte(base), "", false)
				end := min(256, base+32)
				copy(enabled[base+1:end], page[base+1:end])
			}
		}
	}
	if all || scope == "codes" {
		var counts DiagnosticRead
		if enabled[0xe1] {
			counts = s.sensor(1, 0xe1, format)
			enabled[0xe1] = false
		}
		s.ask("codes", "Toyota engine and transmission codes", "13", engineCodes(counts))
	}
	if detailed {
		if scope != "toyota" {
			s.parameters(1, enabled, format)
		}
		if scope != "sensors" {
			// The recorded short page cannot address the whole range.
			// Directly check reviewed P3 signals without adding
			// synthetic supported bits to the ECU report.
			if s.shortA0() {
				// Respect a complete 0180 bitmap (even all zeroes) or an
				// explicit negative response. Probe only after recorded silence.
				if s.grjEngine() && s.previousRead("0180").Status == "no_data" {
					for _, id := range []byte{0x81, 0x82, 0x83, 0x84, 0x85, 0x86, 0x87, 0x88, 0x89, 0x94, 0x95, 0x9b} {
						s.sensor(1, id, format)
					}
				}
				for _, id := range []byte{0xa9, 0xb1, 0xb2, 0xb3, 0xb7, 0xb8, 0xbc, 0xbd, 0xbe} {
					s.sensor(1, id, format)
				}
			}
			for id := 0x81; id <= 0xff; id++ {
				if enabled[id] && id%32 != 0 {
					s.sensor(1, byte(id), format)
				}
			}
		}
	}
	if all || scope == "codes" {
		s.freezeFrame()
	}
	if all || scope == "vehicle" {
		s.vehicle()
	}
	if all || scope == "monitors" {
		if scope == "monitors" {
			if enabled[0x41] {
				s.sensor(1, 0x41, format)
			}
			s.oxygenLayout(enabled, format)
			for _, id := range []byte{0xec, 0xf6} {
				if enabled[id] {
					s.sensor(1, id, format)
				}
			}
		}
		s.monitorTests(*format)
	}
}

func engineCodes(counts DiagnosticRead) decoder {
	return func(r *DiagnosticRead, frames [][]byte) error {
		// The recorded engine reply contains three zero pairs. Require
		// the matching two zero counters from the SAME scan. A shorter
		// list, a different ECU or a missing count remains ambiguous.
		if counts.Status == "ok" && len(counts.Data) == 1 && counts.Data[0] == "00 00" &&
			len(frames) == 1 && bytes.Equal(frames[0], []byte{0, 0, 0, 0, 0, 0}) {
			r.field("Toyota code pairs", "0")
			r.Note = "Three empty pairs match both zero counts in 01E1. Applies only to this engine reply"
			return nil
		}
		return toyotaCodes(r, frames)
	}
}

func (s *diagnosticScan) freezeFrame() {
	ids := s.pages("freeze", 2, 0, "00", true)
	if !ids[2] {
		return
	}
	// J1979 frame 00 has no usable data when the cause is 0000. Never
	// populate an empty or unreadable frame with the ECU's placeholder bytes.
	f := s.c.format
	cause := s.sensor(2, 2, &f)
	if cause.Status != "ok" || len(cause.Codes) != 1 {
		return
	}
	s.parameters(2, ids, &f)
	for id := 0x81; id <= 0xff; id++ {
		if ids[id] && id%32 != 0 {
			s.sensor(2, byte(id), &f)
		}
	}
}

// Decode location and scaling information before the values which use it.
// 13 is a two-bank layout. 1D is the mutually exclusive four-bank layout.
func (s *diagnosticScan) oxygenLayout(ids support, f *pidFormat) {
	f.locations = 0
	f.fourBanks = ids[0x1d] && !ids[0x13]
	if ids[0x13] {
		s.sensor(1, 0x13, f)
	}
	if ids[0x1d] {
		s.sensor(1, 0x1d, f)
	}
	if ids[0x13] && ids[0x1d] {
		f.locations = 0
	}
}

func (s *diagnosticScan) parameters(service byte, ids support, f *pidFormat) {
	// Frame 00 inherits the current sensor layout and scale if the ECU
	// doesn't include separate configuration PIDs in freeze data.
	if service == 1 {
		*f = pidFormat{}
		s.oxygenLayout(ids, f)
	}
	for _, id := range []byte{0x4f, 0x50} {
		if ids[id] {
			s.sensor(service, id, f)
		}
	}
	for i := 1; i < 0x80; i++ {
		id := byte(i)
		if !ids[id] || id%32 == 0 || id == 0x4f || id == 0x50 {
			continue
		}
		if service == 1 && slices.Contains([]byte{1, 0x13, 0x1d}, id) || service == 2 && id == 2 {
			continue
		}
		s.sensor(service, id, f)
	}
}

func (s *diagnosticScan) sensor(service, id byte, f *pidFormat) DiagnosticRead {
	group := "sensors"
	cmd := fmt.Sprintf("%02X%02X", service, id)
	switch {
	case service == 2:
		group = "freeze"
		cmd += "00"
	case id == 1 || id == 0x41:
		group = "readiness"
	case id == 0xe1:
		group = "codes"
	case id >= 0x81:
		group = "toyota"
	}
	return s.ask(group, pidName(id, *f), cmd, one(func(r *DiagnosticRead, data []byte) error {
		err := f.decode(r, id, data)
		if service == 2 && id >= 0x81 {
			// Only live A/C signals have been checked against the car.
			for i := range r.Fields {
				r.Fields[i].Candidate = true
			}
		}
		return err
	}))
}
