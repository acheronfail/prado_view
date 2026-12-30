// Package telemetry decodes the parts of AEB2001N's data model established
// from embedded forms and native conversion/display routines.
package telemetry

import (
	"github.com/acheronfail/prado_view/internal/obd"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"time"
)

//go:embed catalog.json
var Catalog []byte

//go:embed native_reads.json
var NativeReads []byte

var Channels = []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "L"}
var DisplayGroups = []int{1, 1, 1, 1, 2, 2, 2, 2, 1, 2}
var DisplayChannels = []string{"A", "B", "C", "D", "A", "B", "C", "D", "E", "E"}

type Packet struct {
	Record byte      `json:"record"`
	Time   time.Time `json:"time"`
	Hex    string    `json:"payload_hex"`
}

type Cylinder struct {
	Channel        string   `json:"channel"`
	Slot           int      `json:"slot"`
	DisplayGroup   int      `json:"display_group"`
	DisplayChannel string   `json:"display_channel"`
	Raw            *uint16  `json:"raw"`
	Milliseconds   *float64 `json:"ms"`
}

type Main struct {
	LambdaMaxV                     float64  `json:"lambda_max_v"`
	FilterZoneRaw                  byte     `json:"filter_zone_raw"`
	PumpPWMRaw                     *byte    `json:"pump_pwm_raw,omitempty"`
	RPM                            uint16   `json:"rpm"`
	GasMS                          float64  `json:"gas_ms"`
	PetrolMS                       float64  `json:"petrol_ms"`
	GasBank2MS                     *float64 `json:"gas_bank2_ms,omitempty"`
	PetrolBank2MS                  *float64 `json:"petrol_bank2_ms,omitempty"`
	GasPressureBar                 float64  `json:"gas_pressure_bar"`
	ManifoldPressureBar            float64  `json:"manifold_pressure_bar"`
	Lambda1V                       float64  `json:"lambda1_v"`
	Lambda2V                       *float64 `json:"lambda2_v,omitempty"`
	ReducerTemperatureRaw          byte     `json:"reducer_temperature_raw"`
	GasTemperatureRaw              byte     `json:"gas_temperature_raw"`
	BatteryRaw                     byte     `json:"battery_raw"`
	BatteryV                       *float64 `json:"battery_v,omitempty"`
	ReducerTemperatureC            *float64 `json:"reducer_temperature_c,omitempty"`
	GasTemperatureC                *float64 `json:"gas_temperature_c,omitempty"`
	ReducerTemperatureExtrapolated bool     `json:"reducer_temperature_extrapolated,omitempty"`
	GasTemperatureExtrapolated     bool     `json:"gas_temperature_extrapolated,omitempty"`
	ConversionNotes                []string `json:"conversion_notes,omitempty"`
	StatusRaw                      byte     `json:"status_raw"`
	FuelMode                       string   `json:"fuel_mode"`
	LevelRaw                       byte     `json:"level_raw"`
	MAPRaw                         byte     `json:"map_raw"`
	CalibratedMAPBar               *float64 `json:"calibrated_map_bar,omitempty"`
	CalibrationModel               string   `json:"calibration_model,omitempty"`
	CorrectionRaw                  int8     `json:"correction_raw"`
}

type Snapshot struct {
	EngineOnly     bool        `json:"engine_only,omitempty"`
	Engine         *obd.Sample `json:"engine,omitempty"`
	Simulated      bool        `json:"simulated,omitempty"`
	Time           time.Time   `json:"time"`
	Timebase       uint16      `json:"timebase"`
	TimebaseSource string      `json:"timebase_source"`
	Main           Main        `json:"main"`
	Petrol         []Cylinder  `json:"petrol"`
	Gas            []Cylinder  `json:"gas"`
	Packets        []Packet    `json:"packets"`
	Context        *Context    `json:"context,omitempty"`
	Diagnosis      *Diagnosis  `json:"diagnosis,omitempty"`
}

func Timing(raw uint16, timebase uint16) float64 { return float64(raw) * float64(timebase) / 1e6 }

// DecodeMain offsets are relative to the payload, excluding response framing.
// Temperature curves, MAP calibration and battery multiplier vary
// by configuration; those are retained raw until the configuration is known.
func DecodeMain(b []byte, timebase uint16) (Main, error) {
	if timebase == 0 {
		return Main{}, fmt.Errorf("timebase must be nonzero")
	}
	if len(b) < 20 {
		return Main{}, fmt.Errorf("main packet requires at least 20 bytes, got %d", len(b))
	}
	word := func(o int) uint16 { return binary.LittleEndian.Uint16(b[o:]) }
	m := Main{RPM: word(0), GasMS: Timing(word(6), timebase), PetrolMS: Timing(word(8), timebase),
		Lambda1V: float64(b[2]) * 5 / 255, MAPRaw: b[3], StatusRaw: b[11], ReducerTemperatureRaw: b[12], LevelRaw: b[13],
		GasPressureBar: float64(word(14)) / 1000, GasTemperatureRaw: b[16], ManifoldPressureBar: float64(word(17)) / 1000, BatteryRaw: b[19]}
	m.LambdaMaxV = float64(b[4]) * 5 / 255
	m.FilterZoneRaw = b[10]
	m.FuelMode = FuelMode(m.StatusRaw)
	if len(b) > 30 {
		v := b[30]
		m.PumpPWMRaw = &v
	}
	if len(b) > 20 {
		m.CorrectionRaw = int8(b[20])
	}
	if len(b) > 21 {
		v := float64(b[21]) * 5 / 255
		m.Lambda2V = &v
	}
	if len(b) >= 26 {
		v := float64(int16(word(24))) * float64(timebase) / 1e6
		m.GasBank2MS = &v
	}
	if len(b) >= 30 {
		v := float64(int16(word(28))) * float64(timebase) / 1e6
		m.PetrolBank2MS = &v
	}
	return m, nil
}

// FuelMode follows the connected app's fuel images at 56f42c. "inactive"
// means bit 0x80 is clear; it does not assert ignition or engine state.
func FuelMode(status byte) string {
	if status&0x80 == 0 {
		return "inactive"
	}
	if status&0x10 != 0 {
		return "gas"
	}
	if status&0x08 != 0 {
		return "waiting"
	}
	return "petrol"
}

// DecodeCylinders follows FormDiagnosi.TimerTempiTimer: the first ten
// little-endian words map to internal control IDs A-I,L. The form displays
// two groups A-E, with the two E entries in the last two slots. These are not
// established physical engine bank/cylinder numbers. 0xffff is unavailable.
// Additional payload bytes are preserved in Snapshot.Packets, not guessed.
func DecodeCylinders(b []byte, timebase uint16) ([]Cylinder, error) {
	if timebase == 0 {
		return nil, fmt.Errorf("timebase must be nonzero")
	}
	if len(b) < 2 || len(b)%2 != 0 {
		return nil, fmt.Errorf("cylinder packet requires a nonempty even-length payload, got %d bytes", len(b))
	}
	result := make([]Cylinder, 10)
	for i, name := range Channels {
		c := Cylinder{Channel: name, Slot: i, DisplayGroup: DisplayGroups[i], DisplayChannel: DisplayChannels[i]}
		if 2*i+2 > len(b) {
			result[i] = c
			continue
		}
		raw := binary.LittleEndian.Uint16(b[2*i:])
		c.Raw = &raw
		if raw != 0xffff {
			v := Timing(raw, timebase)
			c.Milliseconds = &v
		}
		result[i] = c
	}
	return result, nil
}

func DecodePackets(packets []Packet, timebase uint16, source string) (Snapshot, error) {
	s := Snapshot{Timebase: timebase, TimebaseSource: source, Packets: packets}
	seen := map[byte]bool{}
	for _, p := range packets {
		if seen[p.Record] {
			return s, fmt.Errorf("duplicate packet %d", p.Record)
		}
		seen[p.Record] = true
		b, err := hex.DecodeString(p.Hex)
		if err != nil {
			return s, err
		}
		switch p.Record {
		case 1:
			s.Main, err = DecodeMain(b, timebase)
		case 4:
			s.Petrol, err = DecodeCylinders(b, timebase)
		case 5:
			s.Gas, err = DecodeCylinders(b, timebase)
		default:
			return s, fmt.Errorf("unknown telemetry packet %d", p.Record)
		}
		if err != nil {
			return s, fmt.Errorf("packet %d: %w", p.Record, err)
		}
		if p.Time.After(s.Time) {
			s.Time = p.Time
		}
	}
	for _, id := range []byte{1, 4, 5} {
		if !seen[id] {
			return s, fmt.Errorf("missing packet %d", id)
		}
	}
	return s, nil
}

type Stats struct {
	Count     int      `json:"count"`
	Mean      float64  `json:"mean_ms"`
	Min       float64  `json:"min_ms"`
	Max       float64  `json:"max_ms"`
	Spread    float64  `json:"spread_ms"`
	CVPercent *float64 `json:"cv_percent"`
}

func Summarize(values []Cylinder) Stats {
	var s Stats
	sumsq := 0.0
	for _, c := range values {
		if c.Milliseconds != nil {
			v := *c.Milliseconds
			if s.Count == 0 || v < s.Min {
				s.Min = v
			}
			if s.Count == 0 || v > s.Max {
				s.Max = v
			}
			s.Count++
			s.Mean += v
			sumsq += v * v
		}
	}
	if s.Count > 0 {
		s.Mean /= float64(s.Count)
		s.Spread = s.Max - s.Min
		if s.Mean > 0 {
			v := math.Sqrt(math.Max(0, sumsq/float64(s.Count)-s.Mean*s.Mean)) / s.Mean * 100
			s.CVPercent = &v
		}
	}
	return s
}
