package telemetry

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"time"
)

// SupportsInjectorSubstitution follows the ordinary-type branch of the installed
// app's Off/On handlers for the captured ECU profile. Feature27 jumps to4ffe74:
// FIRST capability word bit5, not second word bit7. Scalar21 is the configuration
// level, not the wire protocol version. Other ECU types remain unproven here.
func SupportsInjectorSubstitution(identification string, configurationLevel byte, capabilities []byte) bool {
	return identification == "0038340b" && configurationLevel >= 2 && len(capabilities) == 4 && binary.LittleEndian.Uint16(capabilities)&0x20 == 0
}

// Fault is an ECU-reported bit, not a conclusion about a mechanical fault.
// The native list indexes five bytes as group*8+bit (4a94f8..4a9e4f).
type Fault struct {
	Index int    `json:"index"`
	Name  string `json:"name"`
	Known bool   `json:"known"`
}

type Diagnosis struct {
	EmergencyStartsUsed *byte       `json:"emergency_starts_used,omitempty"`
	Time                time.Time   `json:"time"`
	Faults              []Fault     `json:"faults"`
	GasOverrideMask     *uint16     `json:"gas_override_mask,omitempty"`
	GasFaultMask        *byte       `json:"gas_fault_mask,omitempty"`
	PetrolFaultMask     *byte       `json:"petrol_fault_mask,omitempty"`
	GasMinutes          *uint32     `json:"gas_minutes,omitempty"`
	PetrolMinutes       *uint32     `json:"petrol_minutes,omitempty"`
	Parameters          []Parameter `json:"parameters"`
}

// Normal-layout labels follow 4a599a..4a6173 and LANG_MAIN resource indexes.
// Other ECU layouts must not silently reuse this decoder.
var faultNames = []string{
	"Gas injectors", "Petrol injector connection", "Tank solenoid valve",
	"Reducer solenoid valve", "Gas pressure sensor", "MAP sensor",
	"Gas temperature sensor", "Reducer temperature sensor", "Changeover switch",
	"Fuel level sensor", "", "Gas temperature", "Oxygen sensor", "Gas overpressure",
	"Sensor supply", "Engine warning light", "High reducer temperature",
	"Main relay", "Petrol relay", "Gas pump PWM",
}

// DecodeDiagnosis supports the normal layout captured on identification0038340b.
// Records29 and172 are separate reads with their own timestamps. Faults are not
// established as active versus historical, and zero bits do not prove health.
func DecodeDiagnosis(parameters []Parameter) (*Diagnosis, error) {
	d := &Diagnosis{Parameters: parameters, Faults: []Fault{}}
	seen := map[string]bool{}
	words := map[string]uint16{}
	for _, p := range parameters {
		key := fmt.Sprint(p.Record)
		if p.Index != nil {
			key += fmt.Sprintf("/%d", *p.Index)
		}
		if seen[key] {
			return nil, fmt.Errorf("duplicate diagnosis record %d", p.Record)
		}
		seen[key] = true
		if p.Column != nil {
			return nil, fmt.Errorf("unsupported diagnosis column")
		}
		if p.Index != nil && (p.Record != 86 || (*p.Index != 0 && *p.Index != 2)) {
			return nil, fmt.Errorf("unsupported diagnosis element %s", key)
		}
		b, err := hex.DecodeString(p.Hex)
		if err != nil {
			return nil, fmt.Errorf("diagnosis record %d: %w", p.Record, err)
		}
		switch p.Record {
		case 78:
			if p.Vector || len(b) != 1 {
				return nil, fmt.Errorf("used-start counter requires a scalar byte")
			}
			v := b[0]
			d.EmergencyStartsUsed = &v
		case 29:
			if !p.Vector || len(b) != 5 {
				return nil, fmt.Errorf("diagnosis record 29 requires five vector bytes")
			}
			d.Time = p.Time
			for i := 0; i < 40; i++ {
				if b[i/8]&(1<<uint(i%8)) == 0 {
					continue
				}
				f := Fault{Index: i, Name: fmt.Sprintf("Unknown ECU fault %d", i)}
				if i < len(faultNames) && faultNames[i] != "" {
					f.Name = faultNames[i]
					f.Known = true
				}
				d.Faults = append(d.Faults, f)
			}
		case 172:
			if p.Vector || len(b) != 2 {
				return nil, fmt.Errorf("diagnosis record 172 requires a scalar word")
			}
			v := binary.LittleEndian.Uint16(b)
			d.GasOverrideMask = &v
		case 32, 33:
			if p.Vector || len(b) != 1 {
				return nil, fmt.Errorf("diagnosis record %d requires a scalar byte", p.Record)
			}
			v := b[0]
			if p.Record == 32 {
				d.GasFaultMask = &v
			} else {
				d.PetrolFaultMask = &v
			}
		case 59, 60, 86:
			if p.Vector || len(b) != 2 || (p.Record == 86 && p.Index == nil) {
				return nil, fmt.Errorf("invalid operating-time parameter %s", key)
			}
			words[key] = binary.LittleEndian.Uint16(b)
		default:
			return nil, fmt.Errorf("unsupported diagnosis record %d", p.Record)
		}
	}
	if !seen["29"] {
		return nil, fmt.Errorf("missing diagnosis fault vector")
	}
	for _, pair := range []struct {
		counter, remainder string
		target             **uint32
	}{{"59", "86/0", &d.GasMinutes}, {"60", "86/2", &d.PetrolMinutes}} {
		a, okA := words[pair.counter]
		b, okB := words[pair.remainder]
		if okA != okB {
			return nil, fmt.Errorf("incomplete operating-time evidence for record %s", pair.counter)
		}
		if okA {
			v := uint32(a)*20 + uint32(b)/60
			*pair.target = &v
		}
	}
	return d, nil
}
