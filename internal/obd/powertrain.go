package obd

import (
	"fmt"
	"slices"
)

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
		s.ask("codes", "Toyota engine and transmission codes", "13", toyotaCodes)
	}
	if detailed {
		// The Prado answers 01E0 independently of the standard chain.
		// Ask the P3 pages once each. Never infer support from the database.
		if all || scope == "toyota" {
			for base := 0x80; base <= 0xe0; base += 32 {
				if !enabled[base] {
					page := s.pages("support", 1, byte(base), "", false)
					copy(enabled[base+1:min(256, base+32)], page[base+1:min(256, base+32)])
				}
			}
		}
		if scope != "toyota" {
			s.parameters(1, enabled, format)
		}
		if scope != "sensors" {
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
		}
		s.monitorTests(*format)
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
