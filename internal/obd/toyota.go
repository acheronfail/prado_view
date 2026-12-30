package obd

import (
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// P3 data lists span many Toyota variants. Only the two A/C bits have
// been isolated on this Prado. Keep hints out of telemetry and interlocks.
type p3Data struct {
	r *DiagnosticRead
	d []byte
}

func (p p3Data) value(label, value, unit, source string) {
	p.r.Fields = append(p.r.Fields, DiagnosticField{
		Label: label, Value: value, Unit: unit, Source: source, Candidate: true,
	})
}

func (p p3Data) bit(i, shift int, label, zero, one string) {
	v := zero
	if p.d[i]&(1<<shift) != 0 {
		v = one
	}
	p.value(label, v, "", fmt.Sprintf("%c.%d", 'A'+i, shift))
}

// Flag names are in ascending bit order, starting with mask 01.
func (p p3Data) flags(i int, names ...string) {
	for shift, name := range names {
		if name != "" {
			p.bit(i, shift, name, "Off", "On")
		}
	}
}

func (p p3Data) scaled(name, source string, raw, factor, offset float64, unit string) {
	if factor != 1 {
		source += fmt.Sprintf(" × %g", factor)
	}
	if offset != 0 {
		source += fmt.Sprintf(" %+g", offset)
	}
	n := math.Round((raw*factor+offset)*1e8) / 1e8
	p.value(name, strconv.FormatFloat(n, 'f', -1, 64), unit, source)
}

func (p p3Data) scalar(i int, name string, factor float64, unit string) {
	p.scaled(name, string(rune('A'+i)), float64(p.d[i]), factor, 0, unit)
}

func (p p3Data) signed(i int, name string, factor float64, unit string) {
	raw := int16(binary.BigEndian.Uint16(p.d[i:]))
	p.scaled(name, fmt.Sprintf("signed %c%c", 'A'+i, 'B'+i), float64(raw), factor, 0, unit)
}

// These scales come from matching P3 data-list entries. Keep them separate
// from SAE scalars even when a similarly named channel exists in both.
var toyotaScalars = map[byte]scalarPID{
	0x81: {"Battery voltage", 1, "V", 0.078125, 0},
	0x82: {"Injector pulse", 1, "ms", 0.256, 0},
	0x83: {"Injection correction factor", 1, "", 0.03125, 0},
	0x84: {"Fuel feedback coefficient", 1, "", 1.0 / 128, 0},
	0x85: {"Air/fuel learning", 1, "%", 100.0 / 128, -100},
	0x86: {"Purge learning", 1, "%", 100.0 / 128, -100},
	0x87: {"Knock feedback", 1, "°", 0.5, -64},
	0x88: {"Requested engine power", 1, "kW", 0.5, 0},
	0x93: {"Fuel temperature", 1, "°C", 1, -40},
	0x94: {"Accelerator position", 1, "%", percent, 0},
	0x95: {"Throttle position", 1, "steps", 1, 0},
	0x9b: {"Ambient temperature", 1, "°C", 1, -40},
	0xa9: {"Injection volume", 2, "mL", 0.00003125, 0},
	0xbc: {"Transmission input speed · NIN", 1, "rpm", 50, 0},
	0xbd: {"Transmission output speed · NOUT", 1, "rpm", 50, 0},
	0xbe: {"Oil pressure", 1, "MPa", 0.04, 0},
	0xd5: {"Vapour pressure", 2, "kPa", 3.125 / 32768, -4.125},
	0xe3: {"Fuel pressure", 2, "MPa", 1.0 / 80, 0},
	0xe4: {"Injection duration", 1, "ms", 0.128, 0},
	0xe5: {"Idle control", 1, "steps", 1, 0},
	0xe6: {"Idle control duty", 1, "%", 0.391, 0},
	0xe7: {"EGR position", 1, "steps", 1, 0},
	0xeb: {"Ignition counter", 2, "", 1, 0},
	0xed: {"EGR gas temperature", 1, "°C", 0.625, 0},
	0xee: {"Air bypass valve", 1, "steps", 1, 0},
	0xf4: {"Engine run time", 1, "s", 1.048, 0},
	0xf5: {"EGR valve position", 1, "%", percent, 0},
	0xf7: {"Turbine speed · NT", 1, "rpm", 50, 0},
	0xfa: {"SP2 speed", 1, "km/h", 1, 0},
	0xfc: {"NC0 speed", 1, "rpm", 50, 0},
	0xfd: {"NC2 speed", 1, "rpm", 50, 0},
	0xfe: {"NC speed", 1, "rpm", 50, 0},
	0xff: {"Cylinder count", 1, "", 1, 0},
}

var toyotaNames = map[byte]string{
	0x89: "Engine run signals", 0xb1: "Judder", 0xb2: "Accelerator and throttle", 0xb3: "Electronic throttle",
	0xb4: "Transmission fluid", 0xb6: "Cruise control", 0xb7: "Lean sensor · B1S1", 0xb8: "Lean sensor · B1S2",
	0xcb: "Toyota data · CB", 0xd1: "EGR type", 0xd3: "Toyota data · D3",
	0xd8: "Toyota flags · D8", 0xda: "Variable valve timing · Bank 1", 0xdb: "Variable valve timing · Bank 2",
	0xe1: "Toyota fault counts",
	0xe2: "Misfire conditions", 0xe8: "Switch inputs", 0xe9: "Misfires · 1–4",
	0xea: "Misfires · 5–6", 0xec: "Check mode and monitor tests", 0xef: "Control outputs",
	0xf0: "Total fuel trim factors", 0xf1: "O₂ lean to rich", 0xf2: "O₂ rich to lean",
	0xf6: "Air/fuel tests", 0xf8: "Transmission status", 0xf9: "Selector switches",
	0xfb: "Transmission solenoids",
}

func decodeToyota(r *DiagnosticRead, id byte, d []byte) error {
	p := p3Data{r, d}
	if def, ok := toyotaScalars[id]; ok {
		if len(d) != def.size {
			return lengthError(len(d), def.size)
		}
		source, raw := "A", float64(d[0])
		if def.size == 2 {
			source, raw = "AB", word(d)
		}
		p.scaled(def.name, source, raw, def.factor, def.offset, def.unit)
		if id == 0xa9 {
			r.Note = "P3 volume scale AB ÷ 32,000 mL. The interval and number of injections are unknown. Use 01E4 for duration"
		}
		return nil
	}
	if toyotaNames[id] == "" {
		r.raw("No Prado mapping for this identifier")
		return nil
	}
	width := 1
	switch id {
	case 0xb2, 0xb3, 0xda, 0xdb:
		width = 6
	case 0xb6, 0xd3:
		width = 5
	case 0xcb, 0xe9, 0xea, 0xf2:
		width = 4
	case 0x89, 0xb7, 0xb8, 0xe8, 0xef:
		width = 3
	case 0xb4, 0xe2, 0xf0, 0xf1:
		width = 2
	case 0xe1, 0xf9:
		if len(d) == 2 {
			width = 2
		}
	}
	if len(d) != width {
		return lengthError(len(d), width)
	}
	switch id {
	case 0x89:
		p.flags(0, "Engine run permitted", "Warming up", "Accelerator racing signal", "Engine running", "RAM monitor")
		p.value("Fuel cut status", strconv.Itoa(int(d[1]&15)), "raw", "B.3–0")
		p.value("Engine stop limit", strconv.Itoa(int(d[2]&15)), "raw", "C.3–0")
	case 0xb1:
		if d[0] > 1 {
			r.raw("Outside the P3 judder enumeration")
			return nil
		}
		p.value("Judder", []string{"OK", "NG"}[d[0]], "", "A")
	case 0xb7, 0xb8:
		p.scalar(0, "Lean sensor", 0.005, "V")
		p.scaled("Fuel trim", "B", float64(d[1]), 0.781, -100, "%")
		p.scaled("Current magnitude", "C.6–0", float64(d[2]&127), 0.14, 0, "mA")
		r.Note = "P3 lean sensor profile. Current polarity is unverified"
	case 0xb2:
		for i, name := range []string{"Accelerator 1", "Accelerator 2", "Throttle 2", "Requested throttle"} {
			p.scalar(i, name, 0.02, "V")
		}
		p.scalar(4, "Motor open duty", 1, "%")
		p.scalar(5, "Motor close duty", 1, "%")
	case 0xb3:
		p.flags(0, "Throttle motor", "Magnetic clutch", "ETCS power", "Accelerator idle", "Throttle idle", "Fail-safe mode", "Main CPU fail-safe")
		p.scalar(1, "Throttle step", percent, "%")
		p.scalar(2, "Learned throttle", 0.02, "V")
		p.scalar(3, "Learned accelerator", 0.49, "°")
		p.scalar(4, "Motor current", 0.078, "A")
		p.scalar(5, "Clutch current", 0.0098, "A")
	case 0xb4:
		// Toyota RM1017E, 05-287. The A340F data list ends at 215 °C.
		if word(d) > 255*250 {
			r.raw("Outside the A340F temperature range")
			return nil
		}
		p.scaled("ATF temperature", "AB", word(d), 0.004, -40, "°C")
		if word(d) == 0 || word(d) == 255*250 {
			r.Note = "Range limit. Check the ATF sensor circuit before relying on this reading"
		}
	case 0xb6:
		p.scalar(0, "Cruise speed", 1, "km/h")
		p.scalar(1, "Stored cruise speed", 1, "km/h")
		p.scalar(2, "Throttle angle", 0.488, "°")
		p.flags(3, "Main switch", "Secondary switch", "Main ready", "Secondary ready", "Secondary indicator", "Cruise indicator", "Cruise control")
		p.flags(4, "Brake switch 1", "Brake switch 2", "Main brake switch 2", "Resume / accelerate", "Set / coast", "Cancel")
	case 0xd1:
		// Engine_P3 T10 enum 18, matched by wire value in T14 in
		// both editions. The display order differs from the wire order.
		p.value("EGR type", enum(d[0], map[byte]string{1: "No EGR", 2: "EGR gas", 3: "MAP", 4: "Other"}), "", "A")
	case 0xd3:
		printableGroup(r, d)
	case 0xd8:
		// T17 contains eight individual bit tests. They do not name
		// equipment, so keep their positions visible without guessing.
		var bits []string
		for bit := range 8 {
			if d[0]&(1<<bit) != 0 {
				bits = append(bits, fmt.Sprintf("A.%d", bit))
			}
		}
		value := "No bits set"
		if len(bits) > 0 {
			value = "Set " + strings.Join(bits, ", ")
		}
		r.field("Set bits", value)
		r.raw("Toyota tests these bits individually. Their meanings are unverified")
	case 0xda, 0xdb:
		// JP Engine_P3 T10/T13 in both editions defines three big-endian
		// words, with maxima 0x1800, 0x1800 and 0x4000. EU only lists
		// individual bytes. The GRJ examples track the VVT bits in 01EF.
		if word(d) > 0x1800 || word(d[2:]) > 0x1800 || word(d[4:]) > 0x4000 {
			r.raw("Outside the Toyota VVT profile range. No angles or duty calculated")
			return nil
		}
		p.scaled("Target angle", "AB", word(d), 125.0/128/100, 0, "°")
		p.scaled("Change angle", "CD", word(d[2:]), 125.0/128/100, 0, "°")
		p.scaled("Oil control valve duty", "EF", word(d[4:]), 625.0/1024/100, 0, "%")
		r.Note = "Japanese P3 profile. Cross-check VVT control in 01EF"
	case 0xcb:
		r.raw("Advertised by the engine ECU. Neither P3 catalogue names this signal")
		if binary.BigEndian.Uint32(d) == 0 {
			r.Note = "All 32 bits are zero. The meaning of this group is unknown"
		}
	case 0xe1:
		p.scalar(0, "Possible present codes", 1, "")
		if len(d) == 2 {
			p.scalar(1, "Possible past codes", 1, "")
		}
		r.Note = "Toyota counts are separate from the emission code count"
	case 0xe2:
		p.scalar(0, "Misfire engine speed", 25, "rpm")
		p.scalar(1, "Misfire load", 0.0156, "g/rev")
	case 0xe8:
		p.bit(0, 5, "A/C request", "Off", "On")
		r.Fields[0].Candidate = false
		p.flags(0, "", "Steering pressure switch", "Stop light switch", "Electrical load", "Park / neutral input", "", "Idle signal", "Starter signal")
		p.flags(1, "TAU fuel cut", "Idle fuel cut", "Gravity fuel cut")
		p.flags(2, "Power steering signal", "", "", "", "", "Stop light switch 1", "Engine stop signal")
	case 0xe9, 0xea:
		// P3 variants use different count multipliers. Preserve the actual
		// counter bytes, and don't show nonexistent cylinders on this V6.
		start, end := 1, 4
		if id == 0xea {
			start, end = 5, 6
		}
		for cyl := start; cyl <= end; cyl++ {
			p.scalar(cyl-start, fmt.Sprintf("Cylinder %d misfire counter", cyl), 1, "raw")
		}
	case 0xec:
		r.Note = "Toyota test flags. Completion alone does not indicate a pass"
		p.bit(0, 7, "Check mode", "Off", "On")
		for i, name := range []string{"O₂ 1", "O₂ 2", "Misfire", "Secondary air", "Neutral switch", "Speed signal", "40 cycles"} {
			p.bit(0, i, name, "Complete", "Incomplete")
		}
	case 0xef:
		p.bit(1, 3, "A/C clutch command", "Off", "On")
		r.Fields[0].Candidate = false
		p.flags(0, "A/C cut", "Variable intake", "Fuel pressure up", "EGR", "Intake valve 1", "Fuel pump relay", "Secondary air", "Swirl valve")
		p.flags(1, "Idle up", "", "Purge cut", "", "Purge valve command", "Vapour pressure valve", "VVT control · Bank 2", "Intake valve 2")
		p.bit(1, 1, "Fuel pump control", "Off / lower", "On / high")
		p.bit(2, 1, "VVT control · Bank 1", "Off", "On")
	case 0xf0:
		p.scaled("Total trim factor · Bank 1", "A", float64(d[0]), 0.004, 0.5, "")
		p.scaled("Total trim factor · Bank 2", "B", float64(d[1]), 0.004, 0.5, "")
	case 0xf1, 0xf2:
		sensors := []string{"B1S1", "B2S1"}
		if id == 0xf2 {
			sensors = []string{"B1S1", "B1S2", "B2S1", "B2S2"}
		}
		for i, sensor := range sensors {
			p.scalar(i, sensor, 65.5, "ms")
		}
	case 0xf6:
		r.Note = "Toyota air/fuel test flags. Standard oxygen test results are separate"
		p.bit(0, 0, "Air/fuel sensor 1", "Complete", "Incomplete")
		p.bit(0, 1, "Air/fuel sensor 2", "Complete", "Incomplete")
	case 0xf8:
		gear := d[0] & 7
		if gear <= 4 {
			p.value("Gear indication", []string{"Off", "1", "2", "3", "4"}[gear], "", "A.2–0")
		} else {
			r.Note = "Gear bits outside the A340F range"
		}
		p.flags(0, "", "", "", "Lock-up control", "Overdrive cut", "C/D control", "Line pressure up", "Slip control")
	case 0xf9:
		p.flags(0, "Low", "Second", "Reverse", "ECT power", "Overdrive cut 2", "Kickdown", "", "Overdrive cut 1")
		if len(d) == 2 {
			p.flags(1, "Third", "Fourth / manual drive", "Drive", "Snow mode")
		}
	case 0xfb:
		p.flags(0, "SLN", "SLU", "SLT", "SLD", "SLC", "SLS", "DSU")
	}
	return nil
}

// Text is a representation of the payload, not evidence of a part
// number, firmware version or a measurement.
func printableGroup(r *DiagnosticRead, d []byte) {
	r.raw("Unknown data format. Expected five printable bytes")
	if len(d) != 5 {
		return
	}
	for _, v := range d {
		if v < 0x20 || v > 0x7e {
			return
		}
	}
	r.Fields = append(r.Fields, DiagnosticField{Label: "Printable text", Value: string(d), Source: "A–E · ASCII"})
	r.raw("Printable bytes only. The meaning of this text is unverified")
}
