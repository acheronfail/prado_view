package obd

import (
	"fmt"
	"strconv"
)

var corners = []string{"Front right", "Front left", "Rear right", "Rear left"}

func (p p3Data) wheels(scale float64) {
	for i, name := range corners {
		p.scalar(i, name+" speed", scale, "km/h")
	}
}

func (p p3Data) supply(i int) {
	p.value("Ignition supply", enum(p.d[i], map[byte]string{0: "Normal", 1: "High", 2: "Low"}), "", string(rune('A'+i)))
}

func (p p3Data) brakes(id byte) error {
	d := p.d
	// Different P3 implementations can omit optional trailing sensors.
	// Never invent their values or decode an incomplete leading set.
	minimum := map[byte]int{
		1: 2, 3: 4, 5: 2, 0x0b: 2, 0x0d: 2, 0x0e: 2, 0x1a: 5, 0x1b: 6, 0x1c: 2,
		0x21: 3, 0x22: 5, 0x23: 2, 0x24: 2, 0x28: 4, 0x39: 3, 0x3b: 2, 0x3c: 4,
		0x41: 2, 0x42: 3, 0x43: 4, 0x44: 5, 0x45: 5, 0x55: 4, 0x59: 4, 0x5b: 2,
	}[id]
	if len(d) < minimum {
		return fmt.Errorf("expected at least %d bytes, received %d", minimum, len(d))
	}
	if id >= 0x41 {
		p.r.Note = "Possible freeze data. A stored event has not been verified"
	}
	switch id {
	case 1:
		p.flags(0, "Solenoid relay", "ABS motor relay", "Traction motor relay", "Precharge pump")
		p.flags(1, "Brake light", "Main idle", "Secondary idle", "VSC / TRC off", "Booster high", "Booster low", "Reservoir warning")
	case 2:
		p.flags(0, "ABS · Front right", "ABS · Front left", "ABS · Rear right", "ABS · Rear left")
	case 3, 0x59:
		p.wheels(1)
	case 4:
		p.scalar(0, "Deceleration switch", 1, "raw")
	case 5:
		p.scaled("Deceleration 1", "A", float64(d[0]), 0.0117, -1.5, "g")
		p.scaled("Deceleration 2", "B", float64(d[1]), 0.0117, -1.5, "g")
	case 6:
		p.supply(0)
	case 7:
		p.flags(0, "SFRR", "SFRH", "SFLR", "SFLH", "SRRR", "SRRH", "SRLR", "SRLH")
	case 8:
		p.flags(0, "SMFR", "SMFL", "SMR", "SPFR", "SPFL", "SRCF", "SRCR")
	case 9:
		p.scalar(0, "Throttle angle", 0.49, "°")
	case 10:
		p.scalar(0, "Secondary throttle", 0.0196, "V")
	case 0x0b:
		p.scaled("Engine speed", "AB", word(d), 1, 0, "rpm")
	case 0x0c:
		p.scalar(0, "Vehicle speed", 1, "km/h")
	case 0x0d:
		p.scaled("Yaw rate", "A", float64(d[0]), 1, -128, "°/s")
		p.scaled("Yaw reference", "B", float64(d[1]), 1, -128, "°/s")
	case 0x0e:
		// The J120 manual gives -1152 to +1150.875 degrees. Outside
		// that range this may be another P3 steering encoding.
		angle := word(d)*1.125 - 36864
		if len(d) != 2 || angle < -1152 || angle > 1150.875 {
			p.r.raw("Outside the Prado steering range")
			return nil
		}
		if angle == -1152 || angle == 1150.875 {
			p.r.raw(fmt.Sprintf("Display limit (%g°). The actual steering angle is unknown", angle))
			return nil
		}
		p.scaled("Steering angle", "AB", word(d), 1.125, -36864, "°")
	case 0x0f:
		p.scalar(0, "Master cylinder pressure", 0.098, "MPa")
	case 0x10:
		p.scalar(0, "Pedal stroke sensor", 0.02, "V")
	case 0x11:
		p.bit(0, 0, "Test mode", "Normal", "Test")
	case 0x1a:
		p.flags(0, "Solenoid relay", "ABS motor relay", "Booster motor relay")
		p.flags(1, "Ignition supply flag", "Brake light", "", "", "SMFR", "SMFL", "High hydraulic boost", "Low hydraulic boost")
		p.setting(2, 5, 3, "Deceleration switch")
		p.bit(2, 0, "Test mode", "Normal", "Test")
		p.scaled("Deceleration 1", "D", float64(d[3]), 0.0147, -1.88, "g")
		p.scaled("Deceleration 2", "E", float64(d[4]), 0.0147, -1.88, "g")
	case 0x1b:
		p.wheels(1.28)
		p.flags(4, "SFRH", "SFRR", "SFLH", "SFLR", "SRRH", "SRRR", "SRLH", "SRLR")
		p.scalar(5, "Vehicle speed", 1.28, "km/h")
	case 0x1c:
		p.scalar(0, "SLA current", 0.012, "A")
		p.scalar(1, "SLR current", 0.012, "A")
	case 0x21:
		p.flags(0, "Brake light", "Main idle", "Secondary idle", "VSC / TRC off", "Booster high", "Booster low", "Parking brake")
		p.bit(1, 0, "Test mode", "Normal", "Test")
		p.flags(1, "", "", "", "", "", "Solenoid relay", "ABS motor relay", "Booster motor relay")
		for i, name := range corners {
			p.bit(2, i, "ABS · "+name, "Before", "Operating")
			p.bit(2, 7-i, name+" direction", "Forward", "Reverse")
		}
		if len(d) > 3 {
			p.flags(3, "SFRH", "SFRR", "SFLH", "SFLR", "SRRH", "SRRR", "SRLH", "SRLR")
		}
		if len(d) > 4 {
			p.flags(4, "SRCF", "SRCR", "SRMF", "SRMR", "SMF", "SMR", "SPFR", "SPFL")
		}
		if len(d) > 5 {
			p.flags(5, "Pedal force", "Reservoir warning")
		}
	case 0x22:
		p.wheels(1.28)
		p.scalar(4, "Vehicle speed", 1.28, "km/h")
		if len(d) > 5 {
			p.supply(5)
		}
	case 0x23:
		p.scaled("Deceleration 1", "A", float64(d[0]), 0.0146, -1.86, "g")
		p.scaled("Deceleration 2", "B", float64(d[1]), 0.0146, -1.86, "g")
		if len(d) > 2 {
			p.scalar(2, "Vacuum sensor 1", 0.0196, "V")
		}
		if len(d) > 3 {
			p.scalar(3, "Vacuum sensor 2", 0.0196, "V")
		}
		if len(d) > 4 {
			p.r.Note = "Only bytes A–D are mapped. Vacuum inputs depend on equipment"
		}
	case 0x24, 0x39:
		p.scalar(0, "Master cylinder 1", 0.0196, "V")
		p.scalar(1, "Master cylinder 2", 0.0196, "V")
		if id == 0x39 {
			p.scalar(2, "Accumulator sensor", 0.0196, "V")
		} else if len(d) > 2 {
			p.value("Stability mode", []string{"Normal", "TRC off", "Unknown", "VSC off"}[d[2]>>1&3], "", "C.2–1")
		}
	case 0x30:
		printableGroup(p.r, d)
	case 0x28:
		for i, name := range []string{"Master cylinder", "Regulator", "Front right cylinder", "Rear right cylinder"} {
			p.scalar(i, name, 0.098, "MPa")
		}
	case 0x2f:
		p.flags(0, "Two freeze frames", "VSC equipped", "Brake type flag", "Motor relay 1", "Motor relay 2")
	case 0x3b:
		p.flags(0, "Steering", "Deceleration", "Yaw rate", "EFI", "Rear left speed", "Rear right speed", "Front left speed", "Front right speed")
		p.flags(1, "Rear left cylinder", "Rear right cylinder", "Front left cylinder", "Front right cylinder", "Pedal 2", "Pedal 1", "Master cylinder 2", "Master cylinder 1")
		if len(d) > 2 {
			p.flags(2, "Accumulator", "HV")
		}
		p.r.Note = "Circuit status bits. Use the code list and service manual to check a fault"
	case 0x3c:
		p.scalar(0, "Accelerator angle", 0.488, "°")
		p.scalar(1, "Accelerator", 0.5, "%")
		p.scaled("Output torque", "signed C", float64(int8(d[2])), 8, 0, "N·m")
		p.scalar(3, "Throttle difference", 0.5, "%")
	case 0x41, 0x5b:
		if word(d) != 0 {
			code := diagnosticCode(d[0], d[1])
			code.Candidate = true
			p.r.Codes = []DiagnosticCode{code}
		} else {
			p.r.raw("No freeze code identified")
		}
	case 0x42:
		p.flags(0, "Brake light", "VSC / TRC off", "", "", "", "Parking brake", "Reservoir warning", "Buzzer")
		p.value("Selector", []string{"Unknown", "4", "2", "R", "L", "D / M", "3", "P / N"}[d[0]>>2&7], "", "A.4–2")
		p.value("System", enum(d[1]&15, map[byte]string{0: "None", 1: "ABS", 2: "VSC / TRC", 3: "Brake assist", 4: "HAB", 5: "Fail-safe", 6: "PBA", 7: "PB"}), "", "B.3–0")
		p.value("Ignition cycles", strconv.Itoa(int(d[2]&31)), "", "C.4–0")
	case 0x43:
		p.scalar(0, "Vehicle speed", 1.28, "km/h")
		p.scaled("Steering angle", "B", float64(d[1]), 9, -1152, "°")
		p.scaled("Yaw rate", "C", float64(d[2]), 1, -128, "°/s")
		p.scalar(3, "Master cylinder", 0.0196, "V")
		if len(d) > 4 {
			p.scalar(4, "Pedal stroke sensor", 0.02, "V")
		}
	case 0x44:
		p.scalar(0, "Throttle angle", 0.4883, "°")
		p.scaled("Master pressure rate", "B", float64(d[1]), 1, -30, "MPa/s")
		p.scaled("Pedal stroke rate", "C", float64(d[2]), 20, -2560, "mm/s")
		p.scaled("Lateral acceleration", "D", float64(d[3]), 0.0146, -1.86, "g")
		p.scaled("Longitudinal acceleration", "E", float64(d[4]), 0.0146, -1.86, "g")
	case 0x45:
		p.scaled("Speed gradient", "A", float64(d[0]), 0.0146, -1.86, "g")
		p.scalar(4, "Accelerator", 0.5, "%")
	case 0x55:
		p.scalar(0, "Battery 1", 0.0784, "V")
		p.scalar(1, "Battery 2", 0.0784, "V")
		p.scaled("Elapsed time", "CD", word(d[2:]), 1.536, 0, "s")
	}
	return nil
}

func (p p3Data) suspension(id byte) error {
	minimum := map[byte]int{4: 2, 6: 2, 0x0a: 2, 0x0e: 6, 0x0f: 4, 0x10: 4, 0x12: 4, 0x16: 4, 0x18: 4, 0x1a: 2, 0x1f: 2, 0xe2: 3, 0xe6: 4}[id]
	if len(p.d) < minimum {
		return fmt.Errorf("expected at least %d bytes, received %d", minimum, len(p.d))
	}
	switch id {
	case 3:
		p.scalar(0, "Vehicle speed", 1, "km/h")
	case 4, 0x1a:
		axle := "Front"
		if id == 0x1a {
			axle = "Rear"
		}
		p.scalar(0, axle+" right speed", 1, "km/h")
		p.scalar(1, axle+" left speed", 1, "km/h")
	case 5:
		p.scalar(0, "Ignition supply", 0.1, "V")
		if len(p.d) > 1 {
			p.scalar(1, "Battery supply", 0.1, "V")
		}
	case 6:
		p.signed(0, "Steering angle", 1.5, "°")
	case 7:
		p.scalar(0, "Engine speed", 100, "rpm")
		p.r.Note = "TEMS uses 100 rpm per count. Earlier readings differed from engine 010C taken at other times. Vehicle scale unverified"
	case 9:
		p.flags(0, "Height down", "Height up", "Height hold", "Brake light", "Door", "Regulator", "Low range", "Differential lock")
		if len(p.d) > 1 {
			p.flags(1, "Damping 1", "Damping 2", "TS terminal", "TC terminal", "Mode 1", "Mode 2", "Mode 3", "Height switch")
		}
	case 0x0a:
		p.scalar(0, "Front", 1, "steps")
		p.scalar(1, "Rear", 1, "steps")
	case 0x0b:
		p.flags(0, "SLRL", "SLRG", "SLFL", "SLFG", "SLAC", "Motor relay", "Main relay request", "Main relay monitor")
	case 0x0c:
		p.flags(0, "Rear down", "Front down", "Rear up", "Front up")
	case 0x0e:
		p.signed(0, "Front right vertical", 31.9, "mm/s²")
		p.signed(2, "Front left vertical", 31.9, "mm/s²")
		p.signed(4, "Rear vertical", 31.9, "mm/s²")
	case 0x0f:
		p.signed(0, "Front right", 0.1, "mm")
		p.signed(2, "Front left", 0.1, "mm")
	case 0x10, 0x16, 0x18:
		p.signed(0, "Rear right", 0.1, "mm")
		p.signed(2, "Rear left", 0.1, "mm")
	case 0x11:
		p.flags(0, "Warp input", "Bumpy road")
	case 0x12, 0xe6:
		for i, name := range corners {
			p.scalar(i, name, 1, "steps")
		}
	case 0x13:
		p.scalar(0, "Front right speed", 1, "km/h")
	case 0x14:
		p.flags(0, "Main relay request", "Motor relay", "Exhaust valve")
		if len(p.d) > 1 {
			p.flags(1, "", "", "Rear level valve", "Rear gate valve", "Low-pressure tank valve")
		}
	case 0x19:
		p.flags(0, "Main relay request", "Motor relay", "Exhaust valve", "Front right valve", "Front left valve", "Rear right valve", "Rear left valve")
		if len(p.d) > 1 {
			p.bit(1, 4, "Low-pressure tank valve", "Off", "On")
		}
	case 0x1f:
		p.signed(0, "Drive torque", 1, "N·m")
	case 0xe2:
		p.scalar(0, "System", 1, "raw")
		p.scaled("ROM version", "BC", word(p.d[1:]), 1, 0, "raw")
	}
	return nil
}
