package telemetry

import (
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

type Parameter struct {
	Record uint16    `json:"record"`
	Vector bool      `json:"vector"`
	Time   time.Time `json:"time"`
	Hex    string    `json:"payload_hex"`
	Index  *uint16   `json:"index,omitempty"`
}

// Context retains calibration replies separately from diagnostic packets.
// Decoded values are recomputed from this evidence when opening a report.
type Context struct {
	Identification string      `json:"identification_hex"`
	Source         string      `json:"source"`
	Parameters     []Parameter `json:"parameters"`
}

type sensorCurve struct {
	Base int   `json:"base_c"`
	Step int   `json:"step_c"`
	ADC  []int `json:"adc"`
}

//go:embed sensor_curves.json
var curveData []byte

var curves = func() map[string]sensorCurve {
	var data struct {
		Curves map[string]sensorCurve `json:"curves"`
	}
	if err := json.Unmarshal(curveData, &data); err != nil {
		panic(err)
	}
	return data.Curves
}()

// convert follows 4f61f8/4f6454, including endpoint extrapolation, duplicate
// ADC midpoint handling and ad711c's truncation toward zero.
func (c sensorCurve) convert(raw byte) (float64, bool, error) {
	if len(c.ADC) < 2 || c.Step <= 0 {
		return 0, false, fmt.Errorf("invalid temperature curve")
	}
	for i := 1; i < len(c.ADC); i++ {
		if c.ADC[i] > c.ADC[i-1] {
			return 0, false, fmt.Errorf("temperature curve is not descending")
		}
	}
	i := 0
	for i < len(c.ADC)-1 && int(raw) < c.ADC[i] {
		i++
	}
	var result int
	if i == 0 {
		if c.ADC[0] == c.ADC[1] {
			result = (2*c.Base - c.Step) / 2
		} else {
			den := c.ADC[0] - c.ADC[1]
			result = (c.Base*den - (int(raw)-c.ADC[0])*c.Step) / den
		}
	} else if c.ADC[i] == c.ADC[i-1] {
		result = (2*c.Base + (2*i-1)*c.Step) / 2
	} else {
		den := c.ADC[i-1] - c.ADC[i]
		result = ((c.Base+i*c.Step)*den - (int(raw)-c.ADC[i])*c.Step) / den
	}
	return float64(result), int(raw) > c.ADC[0] || int(raw) < c.ADC[len(c.ADC)-1], nil
}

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
	reducerName := "default"
	if sensor[0]&31 > 6 {
		m.ConversionNotes = append(m.ConversionNotes, "Reducer sensor type has no established temperature curve")
	} else {
		if sensor[0]&31 != 0 {
			reducerName = fmt.Sprintf("reducer%d", sensor[0]&31)
			if sensor[0]&31 == 2 {
				reducerName = "reducer2_38"
			}
		}
		v, outside, err := curves[reducerName].convert(m.ReducerTemperatureRaw)
		if err != nil {
			return err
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
		gasCurve = sensorCurve{Base: int(int8(params[3])), Step: int(int8(params[2]))}
		for _, v := range table[:count] {
			gasCurve.ADC = append(gasCurve.ADC, int(v))
		}
	} else {
		switch (sensor[0] >> 5) & 7 {
		case 1:
			gasCurve = curves["gas1"]
		case 2:
			gasCurve = curves["gas2"]
		}
	}
	v, outside, err := gasCurve.convert(m.GasTemperatureRaw)
	if err != nil {
		return err
	}
	m.GasTemperatureC = &v
	m.GasTemperatureExtrapolated = outside
	return nil
}

// DefaultTemperature converts configuration ADC thresholds using the same
// native default curve as the validated live telemetry conversion.
func DefaultTemperature(raw byte) (float64, bool, error) { return curves["default"].convert(raw) }
