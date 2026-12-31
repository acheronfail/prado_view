package obd

import (
	"context"
	"errors"
	"fmt"
	"strconv"
)

// Early GRJ P3 physical targets shared by both catalogues. The SRS detail
// queries are deliberately separate from the existing clearable snapshot.
var moduleAddresses = map[string]byte{
	"body": 0x40, "body-switches": 0x40, "door": 0xa1,
	"abs": 0x29, "suspension": 0x38, "srs-lists": 0x58, "srs-data": 0x58,
}

func (p DiagnosticPlan) IsModule() bool { return moduleAddresses[p.Scope] != 0 }

func (p DiagnosticPlan) Target() string {
	if address := moduleAddresses[p.Scope]; address != 0 {
		return fmt.Sprintf("%02X", address)
	}
	return "13"
}

func (s *diagnosticScan) module(scope string) {
	s.source = moduleAddresses[scope]
	s.report.Adapter, s.err = s.c.initModule(s.ctx, s.source)
	if s.err != nil {
		return
	}
	defer func() {
		// No more module traffic after this. The owner re-selects the
		// normal engine even after cancellation or a rejected setup.
		if !errors.Is(s.err, ErrDiagnosticLink) {
			cleanup := context.WithoutCancel(s.ctx)
			if s.bodyRetry {
				s.err = errors.Join(s.err, s.c.adapterOK(cleanup, "ATKW1"))
			}
			s.err = errors.Join(s.err, s.c.adapterOK(cleanup, "ATPC"))
		}
	}()
	switch scope {
	case "body-switches":
		s.local("body", 0xe2)
		return
	case "srs-lists":
		// The GRJ replies omit the catalogue's selector echo. Neither
		// a list nor a data read can authorise clearing SRS faults.
		s.ask("codes", "SRS list · selector 0000", "130000", toyotaCodes)
		s.ask("codes", "SRS list · selector 00FF", "1300FF", toyotaCodes)
		return
	case "srs-data":
		// Optional data capture only. Re-check the first mask on this
		// connection and intersect with the observed GRJ IDs. Do not
		// follow continuation bits, read codes, or alter the clear path.
		ids := s.pages("support", 0x21, 0, "", false)
		for id, enabled := range ids {
			if enabled && srsDataID(id) {
				s.ask("srs", fmt.Sprintf("SRS data · %02X", id), fmt.Sprintf("21%02X", id),
					one(srsGroup))
			}
		}
		return
	}

	ids := s.pages("support", 0x21, 0, "", true)
	if scope == "body" && !ids[0xe0] {
		// The body profile explicitly includes this independent status page.
		high := s.pages("support", 0x21, 0xe0, "", false)
		copy(ids[0xe1:], high[0xe1:])
	}
	var count *int
	if scope != "body" || ids[0xe1] {
		count = s.local(scope, 0xe1).DTCCount
	}
	s.ask("codes", "Toyota controller codes", "13", func(r *DiagnosticRead, frames [][]byte) error {
		if err := toyotaCodes(r, frames); err != nil || count == nil || r.Status != "ok" {
			return err
		}
		if *count != len(r.Codes) {
			r.Status = "incomplete"
			r.Note = fmt.Sprintf("21E1 reported %d codes, but 13 returned %d pairs. Check again", *count, len(r.Codes))
		} else {
			r.Note = "Count matches 21E1. Current or stored status unconfirmed"
		}
		return nil
	})
	// A silent mask need not cost another handshake. Check only the
	// reviewed switch request, and only with independent evidence of
	// the target. Never extend a valid bitmap or a rejected request.
	if scope == "body" && s.previousRead("2100").Status == "ok" && s.previousRead("21E0").Status == "no_data" {
		s.local(scope, 0xe2)
	}
	if scope == "door" && s.previousRead("2100").Status == "no_data" && count != nil {
		s.local(scope, 4)
	}
	for id, enabled := range ids {
		if enabled && id%32 != 0 && id != 0xe1 && moduleSignals[scope][byte(id)] != "" {
			s.local(scope, byte(id))
		}
	}
}

// A_B_P3 has no signal list in either edition. A_B_P4 uses five
// bytes for 2104, incompatible with the four-byte GRJ reply.
func srsGroup(r *DiagnosticRead, d []byte) error {
	switch r.Request {
	case "2101", "2103", "2104":
		r.raw("Unmapped SRS bytes. Compare changes across captures")
		if r.Request == "2104" {
			r.Note = "The later five-byte seat and buckle layout is unverified on this P3 controller"
		}
		if len(d) <= 4 {
			for i, v := range d {
				r.field(fmt.Sprintf("Byte %c", 'A'+i), fmt.Sprintf("%02X", v))
			}
		}
	default:
		printableGroup(r, d)
	}
	return nil
}

func srsDataID(id int) bool {
	// 61 00 B0 FE 00 00 from the 2004 Prado, MSB first.
	return id == 1 || id == 3 || id == 4 || id >= 9 && id <= 0x0f
}

func (s *diagnosticScan) local(scope string, id byte) DiagnosticRead {
	name := moduleSignals[scope][id]
	group := scope
	if id == 0xe1 {
		group, name = "codes", "Toyota code count"
	}
	return s.ask(group, name, fmt.Sprintf("21%02X", id), one(func(r *DiagnosticRead, d []byte) error {
		if id == 0xe1 {
			p3Data{r, d}.scalar(0, "Reported code count", 1, "")
			if len(d) == 1 {
				count := int(d[0])
				r.DTCCount = &count
			}
			return nil
		}
		return moduleSignal(scope, id, p3Data{r, d})
	}))
}

// Equipment differs by build. Only send reviewed data identifiers. ABS
// 2130 is advertised on this car but has no verified field definitions.
var moduleSignals = map[string]map[byte]string{
	"body": {
		0x04: "Warning preferences", 0x05: "Interior lighting", 0x06: "Automatic lights", 0x07: "Wiper options", 0x0e: "Daytime lights",
		0xe2: "Body switches", 0xe3: "Wipers and washers", 0xe4: "Exterior lights", 0xe7: "Ignition and accessories",
		0xe8: "Shoulder belt positions", 0xe9: "Body settings version",
	},
	"door": {1: "Window and mirror controls", 2: "Window position", 3: "Window and mirror settings", 4: "Door switches"},
	"abs": {
		1: "Brake relays and switches", 2: "ABS operation", 3: "Wheel speed", 4: "Deceleration switch", 5: "Deceleration", 6: "Supply status",
		7: "ABS valve states", 8: "Traction valve states", 9: "Throttle angle", 10: "Secondary throttle",
		0x0b: "Engine speed", 0x0c: "Vehicle speed", 0x0d: "Yaw rate",
		0x0e: "Steering angle", 0x0f: "Master cylinder pressure", 0x10: "Pedal stroke", 0x11: "Test mode",
		0x1a: "Hydraulic booster and brake inputs", 0x1b: "Wheel and vehicle speeds", 0x1c: "Valve current",
		0x21: "Brake and stability states", 0x22: "Wheel speeds and supply",
		0x23: "Deceleration and vacuum", 0x24: "Master cylinder and stability", 0x28: "Hydraulic pressures",
		0x2f: "System configuration", 0x30: "ABS data · 30", 0x39: "Hydraulic sensors", 0x3b: "Open circuit indicators", 0x3c: "Accelerator and torque",
		0x41: "Brake freeze code", 0x42: "Brake freeze state", 0x43: "Brake freeze measurements",
		0x44: "Brake freeze acceleration", 0x45: "Brake freeze accelerator", 0x55: "Brake freeze supply",
		0x59: "Brake freeze wheel speeds", 0x5b: "Detailed brake freeze code",
	},
	"suspension": {
		3: "Vehicle speed", 4: "Front wheel speeds", 5: "Suspension voltage", 6: "Steering angle", 7: "Engine speed",
		9: "Height and damping switches", 0x0a: "Axle steps", 0x0b: "Relays and valves", 0x0c: "Height commands",
		0x0e: "Vertical acceleration", 0x0f: "Front height sensors", 0x10: "Rear height sensors",
		0x11: "Road inputs", 0x12: "Damper steps", 0x13: "Front right speed", 0x14: "Compressor and valves",
		0x16: "Rear height adjustment", 0x18: "Rear height after adjustment", 0x19: "Height control outputs",
		0x1a: "Rear wheel speeds", 0x1f: "Drive torque", 0xe2: "Controller version", 0xe6: "Maximum damper steps",
	},
}

// 53 responses vary by ECU. Accept only exact counted lists or complete
// nonzero pairs as candidates. Never convert an empty Toyota response to
// "no codes", or conflate these with J1979 confirmed/pending codes.
func toyotaCodes(r *DiagnosticRead, frames [][]byte) error {
	var candidates []DiagnosticCode
	seen := map[string]bool{}
	for _, d := range frames {
		if len(d)%2 == 1 {
			if len(d) != int(d[0])*2+1 {
				r.raw("Unrecognised Toyota code count")
				return nil
			}
			d = d[1:]
		}
		if len(d) == 0 {
			r.raw("No code pairs in reply. Fault status unknown")
			return nil
		}
		for len(d) > 0 {
			code := diagnosticCode(d[0], d[1])
			if d[0] == 0 && d[1] == 0 || seen[code.Code] {
				r.raw("Ambiguous code list. Check the raw reply")
				return nil
			}
			seen[code.Code] = true
			code.Candidate = true
			candidates = append(candidates, code)
			d = d[2:]
		}
	}
	r.Codes = candidates
	if r.Note == "" {
		r.Note = "Candidate Toyota codes. Present or historical status unconfirmed"
	}
	return nil
}

func moduleSignal(scope string, id byte, p p3Data) error {
	switch scope {
	case "body":
		return p.body(id)
	case "door":
		return p.door(id)
	case "abs":
		return p.brakes(id)
	case "suspension":
		return p.suspension(id)
	}
	return errors.New("unrecognised module")
}

func (p p3Data) body(id byte) error {
	switch id {
	case 4:
		p.flags(0, "Rear door warning", "Light reminder", "", "", "", "", "Key reminder", "Seat belt reminder enabled")
		p.r.Note = "Warning settings. Buckle inputs are in body switches (21E2)"
	case 5:
		p.flags(0, "Interior lights after ACC", "Battery saver", "Light control", "Illumination", "", "", "", "Interior lights on door key unlock")
		p.setting(0, 4, 2, "Lighting time")
		if len(p.d) > 1 {
			p.flags(1, "", "", "", "", "", "Interior lights on unlock", "", "Foot lights")
		}
	case 6:
		p.setting(0, 0, 2, "Switch-off delay")
		p.setting(0, 2, 2, "Control type")
		p.setting(0, 4, 3, "Light sensitivity")
		if len(p.d) > 1 {
			p.setting(1, 5, 3, "Display on sensitivity")
			p.setting(1, 2, 3, "Display off sensitivity")
		}
	case 7:
		p.flags(0, "", "", "Reverse-linked wipe", "Automatic wipers", "", "Rewipe", "Speed mode")
	case 0x0e:
		p.bit(0, 7, "Daytime running lights enabled", "Off", "On")
	case 0xe2:
		if len(p.d) < 2 {
			return errors.New("missing body switch byte B")
		}
		p.bit(1, 7, "Driver buckle switch", "Off", "On")
		p.bit(1, 6, "Passenger buckle switch", "Off", "On")
		p.r.Note = "On and Off show the raw switch bits. Polarity, belt use and seat occupancy are unverified"
		p.flags(0, "Luggage light", "Bonnet", "Tailgate lock", "Tailgate open input", "Brake light", "Parking brake", "Key reminder", "Park input")
		p.flags(1, "Mirror down", "Mirror up", "Mirror left", "Mirror right", "Select left mirror", "Select right mirror")
		if len(p.d) > 2 {
			p.flags(2, "Mirror fold", "Alternator L", "Fuel door release", "Sport mode", "Power mode", "Snow mode", "Lamp fault", "Brake fluid warning")
		}
		if len(p.d) > 3 {
			p.flags(3, "Driver lock", "Passenger lock", "Rear lock", "Park / neutral", "Tailgate", "Rear door courtesy", "Passenger courtesy", "Driver courtesy")
		}
	case 0xe3:
		p.flags(0, "Wiper angle 3", "Wiper angle 2", "Wiper angle 1", "Washer", "Wiper SM", "Wiper +1", "Wiper C1", "Wiper 2S")
	case 0xe4:
		p.flags(0, "Tail lights", "Headlights", "Automatic lights", "Front fog lights", "Rear fog lights", "Flash", "Dimmer", "Daytime lights")
	case 0xe7:
		p.scalar(0, "Panel dimmer", 1, "raw")
		if len(p.d) > 1 {
			p.flags(1, "", "Ignition", "Accessory", "Tailgate main", "Mirror return", "Mirror fold", "Tail cancel", "Brake pad switch")
		}
		if len(p.d) > 2 {
			p.flags(2, "", "Auto mirrors", "", "", "Tailgate control", "Save memory", "Seat memory 2", "Seat memory 1")
		}
	case 0xe8:
		if len(p.d) < 3 {
			return lengthError(len(p.d), 3)
		}
		for i := range 3 {
			p.scalar(i, "Shoulder belt position "+strconv.Itoa(i+1), 1, "raw")
		}
		p.r.Note = "Equipment-dependent position values. Buckle switches use 21E2. Seat rail position is a separate input"
	case 0xe9:
		p.scalar(0, "Body settings version", 1, "raw")
	}
	return nil
}

// Show unverified option encodings as raw indices without assigning a
// duration or a polarity that can vary between equipment packages.
func (p p3Data) setting(i, shift, width int, name string) {
	v := int(p.d[i]>>shift) & ((1 << width) - 1)
	p.value(name, strconv.Itoa(v), "raw", fmt.Sprintf("%c.%d–%d", 'A'+i, shift+width-1, shift))
}

func (p p3Data) door(id byte) error {
	switch id {
	case 1:
		p.flags(0, "Door unlock detection", "Anti-pinch limit", "Auto window · Rear left", "Auto window · Rear right", "Auto window · Passenger", "Auto window · Driver")
		if len(p.d) > 1 {
			p.scalar(1, "Vertical mirror sensor", 0.0196, "V")
		}
		if len(p.d) > 2 {
			p.scalar(2, "Horizontal mirror sensor", 0.0196, "V")
		}
	case 2:
		for i := range 4 {
			p.bit(0, 7-i, "Glass travel · Quarter "+strconv.Itoa(i+1), "OK", "Caution")
		}
	case 3:
		p.flags(0, "", "", "", "", "", "", "Key linked window down", "Key linked window up")
		p.setting(0, 4, 2, "Anti-pinch")
		p.setting(0, 2, 2, "Mirror return")
		p.setting(0, 0, 2, "Foot light")
	case 4:
		p.flags(0, "Full latch", "Half latch", "Pole switch", "Double lock position", "Cam switch 1", "Cam switch 2", "Cam switch 3", "Door courtesy")
		if len(p.d) > 1 {
			p.flags(1, "Trigger", "Seat memory", "Seat memory set", "Seat memory cancel", "", "Mirror lock detection")
		}
	}
	return nil
}
