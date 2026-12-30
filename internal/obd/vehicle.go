package obd

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var vehicleInfo = map[int]string{
	1: "VIN message count", 2: "Vehicle identification number", 3: "Calibration message count", 4: "Calibration ID",
	5: "CVN message count", 6: "Calibration verification", 7: "Performance message count",
	8: "Monitor counters", 9: "ECU name message count", 10: "ECU name",
}

func (s *diagnosticScan) vehicle() {
	s.ask("adapter", "Adapter identification", "ATI", nil)
	s.ask("adapter", "Selected protocol", "ATDP", nil)
	s.ask("adapter", "Adapter supply", "ATRV", nil)
	ids := s.pages("vehicle", 9, 0, "", true)
	counts := map[int]int{}
	for id, available := range ids {
		if !available || id%32 == 0 {
			continue
		}
		name := vehicleInfo[id]
		if name == "" {
			name = fmt.Sprintf("Information ID %02X", id)
		}
		s.ask("vehicle", name, fmt.Sprintf("09%02X", id), func(r *DiagnosticRead, frames [][]byte) error {
			if vehicleInfo[id] == "" {
				r.raw("Unmapped information type")
				return nil
			}
			if id%2 == 1 {
				if len(frames) != 1 || len(frames[0]) != 1 {
					return errors.New("expected a single message count")
				}
				counts[id+1] = int(frames[0][0])
				r.number(r.Name, float64(frames[0][0]), "")
				return nil
			}
			if n, ok := counts[id]; ok && n != len(frames) {
				return fmt.Errorf("expected %d messages, received %d", n, len(frames))
			}
			return decodeVehicle(r, id, frames)
		})
	}
}

var voltagePattern = regexp.MustCompile(`^[0-9]{1,2}(\.[0-9]+)?V$`)

func decodeAdapter(r *DiagnosticRead) {
	if len(r.Lines) != 1 || r.Lines[0] == "?" || r.Lines[0] == "NO DATA" || strings.Contains(r.Lines[0], "ERROR") {
		r.Status = "adapter_error"
		r.Note = "Adapter response unavailable"
		return
	}
	v := r.Lines[0]
	switch r.Request {
	case "ATRV":
		if !voltagePattern.MatchString(v) {
			r.Status = "invalid"
			r.Note = "Expected an adapter voltage"
			return
		}
		r.Fields = []DiagnosticField{{Label: r.Name, Value: strings.TrimSuffix(v, "V"), Unit: "V"}}
		r.Note = "Measured at the adapter. Separate from ECU voltage"
	case "ATI":
		if !strings.Contains(v, "ELM") {
			r.raw("Unrecognised adapter identification")
			return
		}
		r.field(r.Name, v)
	case "ATDP":
		r.field(r.Name, v)
		r.Note = "Adapter protocol name. The Prado profile overrides the default speed to 9600 baud"
	}
}

var vinPattern = regexp.MustCompile(`^[A-HJ-NPR-Z0-9]{17}$`)

func identifier(data []byte) (string, error) {
	data = bytes.TrimRight(data, "\x00")
	if len(data) == 0 {
		return "", errors.New("empty identifier")
	}
	for _, b := range data {
		if b < 0x20 || b > 0x7e {
			return "", errors.New("invalid identifier text")
		}
	}
	return string(data), nil
}

// Non-CAN 09 uses a message counter and four bytes per line. Check the
// complete sequence before displaying a VIN or attributing a calibration.
func decodeVehicle(r *DiagnosticRead, id int, frames [][]byte) error {
	var data []byte
	for i, frame := range frames {
		if len(frame) != 5 || int(frame[0]) != i+1 {
			return errors.New("missing or out-of-order information message")
		}
		data = append(data, frame[1:]...)
	}
	switch id {
	case 2:
		if len(data) != 20 || !bytes.Equal(data[:3], []byte{0, 0, 0}) || !vinPattern.Match(data[3:]) {
			return errors.New("incomplete or invalid K-line VIN")
		}
		r.field("VIN", string(data[3:]))
	case 4:
		if len(data)%16 != 0 {
			return errors.New("incomplete calibration identifier")
		}
		for i := 0; i < len(data); i += 16 {
			v, err := identifier(data[i : i+16])
			if err != nil {
				return err
			}
			r.field(fmt.Sprintf("Calibration %d", i/16+1), v)
		}
	case 6:
		for i := 0; i < len(data); i += 4 {
			r.field(fmt.Sprintf("CVN %d", i/4+1), fmt.Sprintf("%X", data[i:i+4]))
		}
	case 8:
		if len(data) != 32 && len(data) != 40 {
			return errors.New("expected 16 or 20 petrol monitor counters")
		}
		labels := []string{"OBD conditions", "Ignition cycles"}
		for _, name := range []string{"Catalyst B1", "Catalyst B2", "O₂ B1", "O₂ B2", "EGR", "Secondary air", "EVAP", "Secondary O₂ B1", "Secondary O₂ B2"} {
			labels = append(labels, name+" completions", name+" conditions")
		}
		for i := 0; i < len(data); i += 2 {
			r.number(labels[i/2], word(data[i:]), "")
		}
	case 10:
		if len(data) != 20 || data[4] != '-' {
			return errors.New("expected a 20-byte ECU name")
		}
		acronym, err := identifier(data[:4])
		if err != nil {
			return err
		}
		name, err := identifier(data[5:])
		if err != nil {
			return err
		}
		r.field("ECU", acronym+" · "+name)
	}
	return nil
}
