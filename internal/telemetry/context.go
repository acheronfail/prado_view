package telemetry

import (
	"github.com/acheronfail/prado_view/internal/temperature"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"time"
)

type Parameter struct {
	Record uint16    `json:"record"`
	Vector bool      `json:"vector"`
	Time   time.Time `json:"time"`
	Hex    string    `json:"payload_hex"`
	Index  *uint16   `json:"index,omitempty"`
	Column *uint16   `json:"column,omitempty"`
}

// Context retains calibration replies separately from diagnostic packets.
// Decoded values are recomputed from this evidence when opening a report.
type Context struct {
	Identification string      `json:"identification_hex"`
	Source         string      `json:"source"`
	Parameters     []Parameter `json:"parameters"`
}

const PressureAxisRecord = 123

// LowGasPressureBar reads the first point of the differential pressure axis.
// The 2568D also supports an absolute pressure mode, where this reference
// cannot be compared directly with the differential pressure chart.
func (c Context) LowGasPressureBar() *float64 {
	if c.Identification != "0038340b" {
		return nil
	}
	var flags, axis []byte
	for _, p := range c.Parameters {
		if !p.Vector || p.Index != nil || p.Column != nil {
			continue
		}
		switch p.Record {
		case 3:
			flags, _ = hex.DecodeString(p.Hex)
		case PressureAxisRecord:
			axis, _ = hex.DecodeString(p.Hex)
		}
	}
	if len(flags) != 4 || len(axis) != 30 {
		return nil
	}
	mode := binary.LittleEndian.Uint16(flags) & 0x2010
	if mode != 0x2000 && mode != 0x10 {
		return nil
	}
	previous := uint16(0)
	for i := 0; i < len(axis); i += 2 {
		value := binary.LittleEndian.Uint16(axis[i:])
		if value <= previous {
			return nil
		}
		previous = value
	}
	bar := float64(binary.LittleEndian.Uint16(axis)) / 1000
	return &bar
}

var curves = temperature.LoadCurves()

func (c Context) Apply(m *Main) error {
	// Reapplying changed/incomplete evidence must not retain an older profile's
	// derived values. Raw packet fields remain untouched.
	m.BatteryV = nil
	m.ReducerTemperatureC = nil
	m.GasTemperatureC = nil
	m.ReducerTemperatureExtrapolated = false
	m.GasTemperatureExtrapolated = false
	m.CalibratedMAPBar = nil
	m.CalibrationModel = ""
	m.ConversionNotes = nil
	id, err := hex.DecodeString(c.Identification)
	if err != nil || len(id) != 4 {
		return fmt.Errorf("invalid calibration identification")
	}
	values := map[uint16][]byte{}
	for _, p := range c.Parameters {
		if (p.Record == 134 && p.Vector) || ((p.Record == 3 || p.Record == 120 || p.Record == 138 || p.Record == 139 || p.Record == 194) && !p.Vector) {
			return fmt.Errorf("wrong read shape for calibration record %d", p.Record)
		}
		if _, ok := values[p.Record]; ok {
			return fmt.Errorf("duplicate calibration record %d", p.Record)
		}
		b, err := hex.DecodeString(p.Hex)
		if err != nil {
			return err
		}
		values[p.Record] = b
	}
	// ID byte 1 is stored at object+20d5 by native GetIdentification (4fd667).
	// A clear custom-battery bit makes the host enable gate irrelevant.
	if features, ok := values[194]; ok {
		if len(features) != 30 {
			return fmt.Errorf("calibration record 194 requires 30 bytes")
		}
		if features[12]&1 == 0 {
			factor := 3.0
			if id[1] == 0x5d || id[1] == 0x5e || id[1] == 0x63 {
				factor = 4
			}
			v := float64(m.BatteryRaw) / 255 * 5 * factor
			m.BatteryV = &v
		} else {
			m.ConversionNotes = append(m.ConversionNotes, "Custom battery ADC scaling requires additional parameters")
		}
	}
	flags := values[3]
	if len(flags) != 0 && len(flags) != 4 {
		return fmt.Errorf("calibration record 3 requires two uint16 words")
	}
	if p := values[120]; p != nil && len(flags) == 4 {
		if len(p) != 12 {
			return fmt.Errorf("calibration record 120 requires six int16 words")
		}
		v := (float64(m.MAPRaw)*1000/1020 + 10) / 100
		if binary.LittleEndian.Uint16(flags)&8 == 0 {
			offset := int16(binary.LittleEndian.Uint16(p[4:]))
			slope := int16(binary.LittleEndian.Uint16(p[6:]))
			v = (2*float64(m.MAPRaw)*float64(slope)/1020 + float64(offset)/10) / 100
		}
		m.CalibratedMAPBar = &v
		m.CalibrationModel = fmt.Sprintf("ECU type 0x%02x, captured calibration replies", id[1])
	}
	sensor := values[134]
	if sensor == nil {
		return nil
	}
	if len(sensor) != 1 && len(sensor) != 2 {
		return fmt.Errorf("calibration record 134 requires one or two bytes")
	}
	if id[1] != 0x38 {
		m.ConversionNotes = append(m.ConversionNotes, "Temperature profile selection is verified only for ECU type 0x38")
		return nil
	}
	reducerSensor, reducerError := temperature.ReducerSensor(sensor[0] & 31)
	if reducerError != nil {
		m.ConversionNotes = append(m.ConversionNotes, "Reducer sensor type has no established temperature curve")
	} else {
		v, outside, e := curves[reducerSensor.Curve].Convert(m.ReducerTemperatureRaw)
		if e != nil {
			return e
		}
		m.ReducerTemperatureC = &v
		m.ReducerTemperatureExtrapolated = outside
	}
	gasCurve := curves["default"]
	if len(flags) != 4 {
		return nil
	}
	if binary.LittleEndian.Uint16(flags[2:])&4 != 0 {
		params, table := values[138], values[139]
		if len(params) != 5 || len(table) != 30 {
			m.ConversionNotes = append(m.ConversionNotes, "Custom gas temperature curve requires records 138 and 139")
			return nil
		}
		count := int(int8(params[4]))
		if count < 2 || count > 30 {
			return fmt.Errorf("invalid custom gas temperature point count %d", count)
		}
		gasCurve = temperature.Curve{Base: int(int8(params[3])), Step: int(int8(params[2]))}
		for _, v := range table[:count] {
			gasCurve.ADC = append(gasCurve.ADC, int(v))
		}
	} else {
		gasSensor, e := temperature.GasSensor((sensor[0] >> 5) & 7)
		if e != nil {
			m.ConversionNotes = append(m.ConversionNotes, "Gas sensor type has no established temperature curve")
			return nil
		}
		gasCurve = curves[gasSensor.Curve]
	}
	v, outside, err := gasCurve.Convert(m.GasTemperatureRaw)
	if err != nil {
		return err
	}
	m.GasTemperatureC = &v
	m.GasTemperatureExtrapolated = outside
	return nil
}

// DefaultTemperature converts configuration ADC thresholds using the same
// native default curve as the validated live telemetry conversion.
func DefaultTemperature(raw byte) (float64, bool, error) { return curves["default"].Convert(raw) }
