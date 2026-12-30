package obd

import (
	"encoding/binary"
	"fmt"
	"strings"
)

// Legacy J1979 Appendix B. The Prado uses Toyota-specific identifiers at
// the top of the range. Do not apply a contemporary generic PID database.
type pidFormat struct {
	fourBanks bool
	locations byte
	ranges    [4]byte // 4F overrides lambda, O2 voltage/current and MAP
	maf       byte    // 50 overrides the MAF range
}

type scalarPID struct {
	name           string
	size           int
	unit           string
	factor, offset float64
}

const percent = 100.0 / 255

var scalars = map[byte]scalarPID{
	0x04: {"Calculated load", 1, "%", percent, 0},
	0x05: {"Coolant temperature", 1, "°C", 1, -40},
	0x06: {"Short-term trim · Bank 1", 1, "%", 100.0 / 128, -100},
	0x07: {"Long-term trim · Bank 1", 1, "%", 100.0 / 128, -100},
	0x08: {"Short-term trim · Bank 2", 1, "%", 100.0 / 128, -100},
	0x09: {"Long-term trim · Bank 2", 1, "%", 100.0 / 128, -100},
	0x0a: {"Fuel pressure · Gauge", 1, "kPa", 3, 0},
	0x0b: {"Intake manifold pressure", 1, "kPa", 1, 0},
	0x0c: {"Engine speed", 2, "rpm", 0.25, 0},
	0x0d: {"Vehicle speed", 1, "km/h", 1, 0},
	0x0e: {"Ignition advance", 1, "°", 0.5, -64},
	0x0f: {"Intake air temperature", 1, "°C", 1, -40},
	0x10: {"Mass airflow", 2, "g/s", 0.01, 0},
	0x11: {"Throttle position", 1, "%", percent, 0},
	0x1f: {"Engine run time", 2, "s", 1, 0},
	0x21: {"Distance with MIL on", 2, "km", 1, 0},
	0x22: {"Fuel rail pressure · Relative to intake", 2, "kPa", 0.079, 0},
	0x23: {"Fuel rail pressure · Gauge", 2, "kPa", 10, 0},
	0x2c: {"EGR command", 1, "%", percent, 0},
	0x2d: {"EGR error", 1, "%", 100.0 / 128, -100},
	0x2e: {"EVAP purge command", 1, "%", percent, 0},
	0x2f: {"Fuel level", 1, "%", percent, 0},
	0x30: {"Warm-ups since clear", 1, "", 1, 0},
	0x31: {"Distance since clear", 2, "km", 1, 0},
	0x32: {"EVAP vapour pressure", 2, "Pa", 0.25, 0},
	0x33: {"Barometric pressure", 1, "kPa", 1, 0},
	0x3c: {"Catalyst temperature · B1S1", 2, "°C", 0.1, -40},
	0x3d: {"Catalyst temperature · B2S1", 2, "°C", 0.1, -40},
	0x3e: {"Catalyst temperature · B1S2", 2, "°C", 0.1, -40},
	0x3f: {"Catalyst temperature · B2S2", 2, "°C", 0.1, -40},
	0x42: {"Control module voltage", 2, "V", 0.001, 0},
	0x43: {"Absolute load", 2, "%", percent, 0},
	0x44: {"Commanded equivalence ratio", 2, "λ", 1.0 / 32768, 0},
	0x45: {"Relative throttle", 1, "%", percent, 0},
	0x46: {"Ambient temperature", 1, "°C", 1, -40},
	0x47: {"Throttle position B", 1, "%", percent, 0},
	0x48: {"Throttle position C", 1, "%", percent, 0},
	0x49: {"Accelerator position D", 1, "%", percent, 0},
	0x4a: {"Accelerator position E", 1, "%", percent, 0},
	0x4b: {"Accelerator position F", 1, "%", percent, 0},
	0x4c: {"Throttle actuator command", 1, "%", percent, 0},
	0x4d: {"Run time with MIL on", 2, "min", 1, 0},
	0x4e: {"Time since clear", 2, "min", 1, 0},
	0x52: {"Ethanol content", 1, "%", percent, 0},
	0x53: {"Absolute EVAP pressure", 2, "kPa", 0.005, 0},
	0x54: {"EVAP vapour pressure", 2, "Pa", 1, 0},
	0x59: {"Absolute fuel rail pressure", 2, "kPa", 10, 0},
	0x5a: {"Relative accelerator position", 1, "%", percent, 0},
	0x5b: {"Hybrid battery life", 1, "%", percent, 0},
	0x5c: {"Engine oil temperature", 1, "°C", 1, -40},
	0x5d: {"Fuel injection timing", 2, "°", 1.0 / 128, -210},
	0x5e: {"Fuel rate", 2, "L/h", 0.05, 0},
	0x61: {"Requested torque", 1, "%", 1, -125},
	0x62: {"Engine torque", 1, "%", 1, -125},
	0x63: {"Reference torque", 2, "N·m", 1, 0},
}

var parameterNames = map[byte]string{
	1: "Readiness since clear", 2: "Freeze frame cause", 3: "Fuel system",
	0x12: "Secondary air command", 0x13: "Oxygen sensor locations", 0x1c: "OBD standard",
	0x1d: "Oxygen sensor locations", 0x1e: "Power take-off", 0x41: "Readiness this drive",
	0x4f: "Sensor scaling", 0x50: "Airflow scaling", 0x51: "ECU fuel type",
	0x55: "Short-term secondary trim", 0x56: "Long-term secondary trim", 0x57: "Short-term secondary trim", 0x58: "Long-term secondary trim",
	0x5f: "Emissions standard", 0x64: "Torque limits", 0x65: "Auxiliary inputs and outputs",
	0x66: "Airflow sensors", 0x67: "Coolant sensors", 0x68: "Intake air sensors",
}

func pidName(id byte, f pidFormat) string {
	if def, ok := scalars[id]; ok {
		return def.name
	}
	if name, ok := parameterNames[id]; ok {
		return name
	}
	switch {
	case id >= 0x14 && id <= 0x1b:
		return "Oxygen sensor · " + f.location(id-0x14)
	case id >= 0x24 && id <= 0x2b:
		return "Air/fuel sensor · " + f.location(id-0x24)
	case id >= 0x34 && id <= 0x3b:
		return "Air/fuel current · " + f.location(id-0x34)
	case id >= 0x81:
		if def, ok := toyotaScalars[id]; ok {
			return def.name
		}
		if name := toyotaNames[id]; name != "" {
			return name
		}
		return fmt.Sprintf("Toyota PID %02X", id)
	default:
		return fmt.Sprintf("PID %02X", id)
	}
}

func (f pidFormat) location(index byte) string {
	size := byte(4)
	if f.fourBanks {
		size = 2
	}
	return fmt.Sprintf("B%dS%d", index/size+1, index%size+1)
}
func (f pidFormat) lambdaScale() float64 {
	if f.ranges[0] != 0 {
		return float64(f.ranges[0]) / 65535
	}
	return 1.0 / 32768
}

func lengthError(got, want int) error {
	return fmt.Errorf("expected %d data byte(s), received %d", want, got)
}
func word(data []byte) float64 { return float64(binary.BigEndian.Uint16(data)) }

func (f *pidFormat) decode(r *DiagnosticRead, id byte, d []byte) error {
	if len(d) == 0 {
		return fmt.Errorf("no parameter data")
	}
	if def, ok := scalars[id]; ok {
		if len(d) != def.size {
			return lengthError(len(d), def.size)
		}
		value := float64(d[0])
		if def.size == 2 {
			value = word(d)
		}
		switch id {
		case 0x0b:
			if f.ranges[3] != 0 {
				def.factor = float64(f.ranges[3]) * 10 / 255
			}
		case 0x10:
			if f.maf != 0 {
				def.factor = float64(f.maf) * 10 / 65535
			}
		case 0x32, 0x54:
			value = float64(int16(binary.BigEndian.Uint16(d)))
		case 0x44:
			def.factor = f.lambdaScale()
		}
		r.number(def.name, value*def.factor+def.offset, def.unit)
		return nil
	}
	if id >= 0x81 {
		return decodeToyota(r, id, d)
	}
	if id >= 0x69 || id == 0x60 {
		r.raw("No verified mapping for this ECU")
		return nil
	}
	// This GRJ returns just byte A to 01 01. Both P3 catalogues put
	// the MIL and emission count entirely in that byte. B–D are absent,
	// so there is no evidence about monitor support or completion.
	if id == 1 && r.Request == "0101" && len(d) == 1 {
		readiness(r, d, false)
		return nil
	}
	width := 1
	switch {
	case id == 1 || id == 0x41 || id == 0x4f || id == 0x50 || id >= 0x24 && id <= 0x2b || id >= 0x34 && id <= 0x3b:
		width = 4
	case id == 2 || id == 3 || id >= 0x14 && id <= 0x1b || id == 0x65:
		width = 2
	case id == 0x64 || id == 0x66:
		width = 5
	case id == 0x67:
		width = 3
	case id == 0x68:
		width = 7
	case id >= 0x55 && id <= 0x58:
		if len(d) == 2 {
			width = 2
		}
	}
	if len(d) != width {
		return lengthError(len(d), width)
	}
	a := d[0]
	switch {
	case id == 1 || id == 0x41:
		readiness(r, d, id == 0x41)
	case id == 2:
		if word(d) == 0 {
			r.field(r.Name, "No frame stored")
		} else {
			r.Codes = []DiagnosticCode{diagnosticCode(a, d[1])}
		}
	case id == 3:
		for i, value := range d {
			r.field(fmt.Sprintf("Fuel system · Bank %d", i+1), enum(value, loopStates))
		}
	case id == 0x12:
		r.field(r.Name, enum(a, map[byte]string{1: "Upstream", 2: "Downstream", 4: "Off", 8: "Pump on for diagnostics"}))
	case id == 0x13 || id == 0x1d:
		f.locations = a
		f.fourBanks = id == 0x1d
		var positions []string
		for bit := range byte(8) {
			if a&(1<<bit) != 0 {
				positions = append(positions, f.location(bit))
			}
		}
		if len(positions) == 0 {
			positions = []string{"None indicated"}
		}
		r.field(r.Name, strings.Join(positions, ", "))
	case id >= 0x14 && id <= 0x1b:
		r.number("O₂ voltage", float64(a)/200, "V")
		if d[1] == 0xff {
			r.field("Sensor trim", "Not used")
		} else {
			r.number("Sensor trim", (float64(d[1])-128)*100/128, "%")
		}
	case id == 0x1c:
		r.field(r.Name, enum(a, obdStandards))
		if a == 5 {
			r.Note = "This ECU reports no OBD certification. It may answer only some standard requests"
		}
	case id == 0x1e:
		r.field(r.Name, onOff(a&1 != 0))
	case id >= 0x24 && id <= 0x2b || id >= 0x34 && id <= 0x3b:
		r.number("Equivalence ratio", word(d)*f.lambdaScale(), "λ")
		if id <= 0x2b {
			scale := 1.0 / 8192
			if f.ranges[1] != 0 {
				scale = float64(f.ranges[1]) / 65535
			}
			r.number("Sensor voltage", word(d[2:])*scale, "V")
		} else {
			scale := 1.0 / 256
			if f.ranges[2] != 0 {
				scale = float64(f.ranges[2]) / 32768
			}
			r.number("Sensor current", (word(d[2:])-32768)*scale, "mA")
		}
	case id == 0x4f:
		copy(f.ranges[:], d)
		for i, name := range []string{"Ratio", "Voltage", "Current", "MAP"} {
			if d[i] == 0 {
				r.field(name, "Default")
			} else {
				n := float64(d[i])
				if i == 3 {
					n *= 10
				}
				r.number(name+" range", n, []string{"λ", "V", "mA", "kPa"}[i])
			}
		}
	case id == 0x50:
		f.maf = a
		if a == 0 {
			r.field(r.Name, "Default")
		} else {
			r.number("MAF range", float64(a)*10, "g/s")
		}
	case id == 0x51:
		r.field(r.Name, enum(a, fuelTypes))
		r.Note = "Reported by the petrol ECU. The LPG controller can supply a different fuel"
	case id >= 0x55 && id <= 0x58:
		bank := 1
		if id >= 0x57 {
			bank = 2
		}
		for i, b := range d {
			r.number(fmt.Sprintf("Bank %d", bank+i*2), (float64(b)-128)*100/128, "%")
		}
	case id == 0x5f:
		r.field(r.Name, enum(a, map[byte]string{0x0e: "Euro IV B1", 0x0f: "Euro V B2", 0x10: "Euro EEV C"}))
	case id == 0x64:
		for i, label := range []string{"Idle", "Point 2", "Point 3", "Point 4", "Point 5"} {
			r.number(label, float64(d[i])-125, "%")
		}
	case id >= 0x65 && id <= 0x68:
		// The support byte determines which following values are meaningful.
		// An absent sensor's placeholder byte can look like a real reading.
		for i := range 6 {
			if a&(1<<i) == 0 {
				continue
			}
			switch {
			case id == 0x65 && i < 4:
				states := [][3]string{
					{"Power take-off", "Off", "On"},
					{"Automatic transmission", "Park / neutral", "Forward / reverse"},
					{"Manual transmission", "Neutral / clutch in", "In gear"},
					{"Glow plug light", "Off", "On"},
				}
				r.field(states[i][0], states[i][1+(d[1]>>i)&1])
			case id == 0x66 && i < 2:
				r.number(fmt.Sprintf("Airflow %c", 'A'+i), word(d[1+i*2:])/32, "g/s")
			case id == 0x67 && i < 2:
				r.number(fmt.Sprintf("Coolant %d", i+1), float64(d[1+i])-40, "°C")
			case id == 0x68:
				r.number(fmt.Sprintf("Intake air · B%dS%d", i/3+1, i%3+1), float64(d[1+i])-40, "°C")
			}
		}
		if len(r.Fields) == 0 {
			r.raw("No supported inputs identified")
		}
	default:
		r.raw("No verified mapping for this ECU")
	}
	return nil
}

func enum(v byte, values map[byte]string) string {
	if text, ok := values[v]; ok {
		return text
	}
	return fmt.Sprintf("Unknown · %02X", v)
}
func onOff(v bool) string {
	if v {
		return "On"
	}
	return "Off"
}

var loopStates = map[byte]string{
	0: "No status", 1: "Open loop", 2: "Closed loop", 4: "Open loop · Driving conditions", 8: "Open loop · Fault", 16: "Closed loop · Sensor fault",
}
var obdStandards = map[byte]string{
	1: "OBD II", 2: "OBD", 3: "OBD and OBD II", 4: "OBD I", 5: "No OBD certification", 6: "EOBD", 7: "EOBD and OBD II", 8: "EOBD and OBD", 9: "EOBD, OBD and OBD II", 10: "JOBD", 11: "JOBD and OBD II", 12: "JOBD and EOBD", 13: "JOBD, EOBD and OBD II",
}
var fuelTypes = map[byte]string{
	1: "Petrol", 2: "Methanol", 3: "Ethanol", 4: "Diesel", 5: "LPG", 6: "CNG", 7: "Propane", 8: "Electric", 9: "Bi-fuel · Petrol", 10: "Bi-fuel · Methanol", 11: "Bi-fuel · Ethanol", 12: "Bi-fuel · LPG", 13: "Bi-fuel · CNG", 14: "Bi-fuel · Propane", 15: "Bi-fuel · Electric", 16: "Bi-fuel · Combined", 17: "Hybrid · Petrol", 18: "Hybrid · Ethanol", 19: "Hybrid · Diesel", 20: "Hybrid · Electric", 21: "Hybrid · Combined", 22: "Hybrid · Regeneration",
}

func readiness(r *DiagnosticRead, d []byte, drive bool) {
	if !drive {
		mil, count := d[0]&0x80 != 0, int(d[0]&0x7f)
		r.MIL = &mil
		r.DTCCount = &count
		r.field("Check engine light", onOff(mil))
		r.number("Stored emission codes", float64(count), "")
		if len(d) == 1 {
			r.Note = "Only the light and count byte was returned. Standard monitor readiness is unavailable"
			return
		}
	}
	names := []string{"Catalyst", "Heated catalyst", "EVAP", "Secondary air", "A/C refrigerant", "Oxygen sensor", "Oxygen heater", "EGR / VVT"}
	if d[1]&8 != 0 {
		r.field("Monitor set", "Compression ignition")
		names = []string{"NMHC catalyst", "NOx treatment", "", "Boost", "", "Exhaust gas sensor", "Particle filter", "EGR / VVT"}
	} else {
		r.field("Monitor set", "Spark ignition")
	}
	state := func(name string, supported, incomplete bool) {
		switch {
		case name == "":
			return
		case !supported && drive:
			r.field(name, "Not enabled")
		case !supported:
			r.field(name, "Not supported")
		case incomplete:
			r.field(name, "Incomplete")
		default:
			r.field(name, "Complete")
		}
	}
	for i, label := range []string{"Misfire", "Fuel system", "Components"} {
		state(label, d[1]&(1<<i) != 0, d[1]&(0x10<<i) != 0)
	}
	for i, label := range names {
		state(label, d[2]&(1<<i) != 0, d[3]&(1<<i) != 0)
	}
}
