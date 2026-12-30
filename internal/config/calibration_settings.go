package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

type calibrationSetting struct {
	ID, Key, Label, Unit, Kind string
	Query                      Query
	Index, Count, Width        int
	Min, Max, Step             float64
	Advanced                   bool
}

var calibrationSettings = []calibrationSetting{
	{"rpm", "AutoTaratura.GiriAutotaratura", "Calibration speed", "rpm", "integer", Query{150, -1, -1, false}, 0, 1, 2, 500, 3500, 1, false},
	{"temperature", "Accensione-Cambio.TemperaturaAutotaratura", "Minimum water temperature", "°C", "temperature", Query{144, -1, -1, false}, 0, 1, 1, 20, 80, 1, false},
	{"tolerance", "AutoTaratura.ScartoMinimoTaratura0", "Petrol timing tolerance", "ms", "timer", Query{145, -1, -1, true}, 0, 2, 2, .02, 1, .02, true},
	{"offset", "AutoTaratura.SpostamentoTaratura", "Nominal petrol timing offset", "ms", "timer", Query{147, -1, -1, false}, 0, 1, 2, 0, 1, .02, true},
	{"safety_time", "Arricchimento.SafetyTime", "Safety time", "s", "integer", Query{122, -1, -1, false}, 0, 1, 1, 5, 30, 1, true},
	{"delta_k", "AutoTaratura.ParametriAutotaratura0", "K adjustment step", "", "integer", Query{151, -1, -1, true}, 0, 3, 1, 1, 2, 1, true},
	{"checks", "AutoTaratura.ParametriAutotaratura1", "Tolerance checks", "", "integer", Query{151, -1, -1, true}, 1, 3, 1, 1, 10, 1, true},
	{"ok_checks", "AutoTaratura.ParametriAutotaratura2", "Successful tolerance checks", "", "integer", Query{151, -1, -1, true}, 2, 3, 1, 1, 10, 1, true},
}

type CalibrationParameter struct {
	ID       string  `json:"id"`
	Label    string  `json:"label"`
	Unit     string  `json:"unit"`
	Value    float64 `json:"value"`
	Raw      int     `json:"raw"`
	Min      float64 `json:"min"`
	Max      float64 `json:"max"`
	Step     float64 `json:"step"`
	Advanced bool    `json:"advanced"`
}
type CalibrationDefaultTime struct {
	Values  []float64 `json:"values"`
	Raw     []int     `json:"raw"`
	Uniform *float64  `json:"uniform,omitempty"`
}
type CalibrationSettings struct {
	Parameters         []CalibrationParameter  `json:"parameters"`
	DefaultTime        *CalibrationDefaultTime `json:"default_time,omitempty"`
	TemperatureOptions []GasTemperatureOption  `json:"temperature_options,omitempty"`
}
type CalibrationSettingsChanges map[string]float64

func (out *CalibrationSettingsChanges) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if e := json.Unmarshal(data, &fields); e != nil {
		return e
	}
	if len(fields) == 0 {
		return fmt.Errorf("choose calibration settings")
	}
	values := CalibrationSettingsChanges{}
	for key, b := range fields {
		if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
			return fmt.Errorf("calibration settings must be numbers")
		}
		var n float64
		if e := json.Unmarshal(b, &n); e != nil {
			return e
		}
		values[key] = n
	}
	*out = values
	return nil
}
func calibrationValue(f calibrationSetting, raw int, v map[string]string) (float64, error) {
	switch f.Kind {
	case "timer":
		return math.Round(float64(raw)*.00256/f.Step) * f.Step, nil
	case "temperature":
		curve, e := changeoverCurve(v)
		if e != nil {
			return 0, e
		}
		c, _, e := curve.Celsius(byte(raw))
		return math.Floor(c + .5), e
	default:
		return float64(raw), nil
	}
}
func calibrationRaw(f calibrationSetting, wanted float64, v map[string]string) (int, error) {
	if !extraGrid(wanted-f.Min, f.Max-f.Min, 1/f.Step) {
		return 0, fmt.Errorf("choose %s from %g to %g in steps of %g", f.Label, f.Min, f.Max, f.Step)
	}
	switch f.Kind {
	case "timer":
		return int(extraTicks(wanted)), nil
	case "temperature":
		curve, e := changeoverCurve(v)
		if e != nil {
			return 0, e
		}
		raw, e := curve.EncodeCelsius(wanted)
		return int(raw), e
	default:
		return int(wanted), nil
	}
}

// Each live parameter requires matching actual reads. An unavailable scalar is
// omitted independently, allowing supported settings without exporter defaults.
func ReadCalibrationSettings(doc Document, reads []ReadResult) (CalibrationSettings, error) {
	out := CalibrationSettings{Parameters: []CalibrationParameter{}}
	if _, e := ReadSensorSetup(doc, reads); e != nil {
		return out, e
	}
	v := documentValues(doc)
	rr := restoreReads(reads)
	clock := true
	if reads != nil {
		flags := rr[Query{3, -1, -1, true}]
		f2, _ := strconv.ParseUint(v["Generale.Flag2"], 10, 16)
		if uint64(binary.LittleEndian.Uint16(flags.Data[2:])) != f2 {
			return out, fmt.Errorf("calibration profile changed")
		}
		r := rr[Query{121, -1, -1, false}]
		clock = r.Available && len(r.Data) == 2 && binary.LittleEndian.Uint16(r.Data) == 2560
	}
	integer := func(key string, q Query, index, count, width int) (int, bool) {
		n, e := strconv.ParseUint(v[key], 10, 8*width)
		if e != nil {
			return 0, false
		}
		if reads != nil {
			r := rr[q]
			if !r.Available || len(r.Data) != count*width {
				return 0, false
			}
			actual := uint64(r.Data[index*width])
			if width == 2 {
				actual = uint64(binary.LittleEndian.Uint16(r.Data[index*2:]))
			}
			if n != actual {
				return 0, false
			}
		}
		return int(n), true
	}
	for _, f := range calibrationSettings {
		raw, ok := integer(f.Key, f.Query, f.Index, f.Count, f.Width)
		if !ok || f.Kind == "timer" && !clock {
			continue
		}
		value, e := calibrationValue(f, raw, v)
		if e != nil {
			continue
		}
		out.Parameters = append(out.Parameters, CalibrationParameter{f.ID, f.Label, f.Unit, value, raw, f.Min, f.Max, f.Step, f.Advanced})
	}
	if curve, e := changeoverCurve(v); e == nil {
		for c := 20; c <= 80; c++ {
			raw, e := curve.EncodeCelsius(float64(c))
			if e != nil {
				return out, e
			}
			actual, _, e := curve.Celsius(raw)
			if e != nil {
				return out, e
			}
			out.TemperatureOptions = append(out.TemperatureOptions, GasTemperatureOption{Celsius: c, Raw: raw, Actual: int(math.Floor(actual + .5))})
		}
	}
	if clock {
		defaults := CalibrationDefaultTime{}
		first := -1
		uniform := true
		valid := true
		// All ordinary supported profiles use LPG/column0. Check both stored
		// columns against live rows; the unselected column must stay exact.
		for row := 0; row < 8; row++ {
			for col := 0; col < 2; col++ {
				raw, ok := integer(fmt.Sprintf("TInjDefault.TInjDefault%d_%d", row, col), Query{143, row, -1, true}, col, 2, 2)
				valid = valid && ok
				if col == 0 {
					defaults.Values = append(defaults.Values, extraMilliseconds(uint16(raw)))
					defaults.Raw = append(defaults.Raw, raw)
					if first < 0 {
						first = raw
					}
					uniform = uniform && first == raw
				}
			}
		}
		if valid {
			if uniform {
				n := defaults.Values[0]
				defaults.Uniform = &n
			}
			out.DefaultTime = &defaults
		}
	}
	return out, nil
}

func EditCalibrationSettings(data []byte, desired CalibrationSettingsChanges) ([]byte, error) {
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	before, e := ReadCalibrationSettings(doc, nil)
	if e != nil {
		return nil, e
	}
	if len(desired) == 0 {
		return nil, fmt.Errorf("choose calibration settings")
	}
	v := documentValues(doc)
	changes := map[string]string{}
	current := map[string]float64{}
	for _, f := range before.Parameters {
		current[f.ID] = f.Value
	}
	for id, wanted := range desired {
		if id == "default_gas_ms" {
			if before.DefaultTime == nil {
				return nil, fmt.Errorf("default injection times are incomplete")
			}
			if before.DefaultTime.Uniform != nil && wanted == *before.DefaultTime.Uniform {
				continue
			}
			if !extraGrid(wanted-1, 9, 100) {
				return nil, fmt.Errorf("choose a default gas injection time from 1 to 10 ms in 0.01 ms steps")
			}
			for row := 0; row < 8; row++ {
				key := fmt.Sprintf("TInjDefault.TInjDefault%d_0", row)
				raw := strconv.Itoa(int(extraTicks(wanted)))
				if v[key] != raw {
					changes[key] = raw
				}
			}
			continue
		}
		found := false
		for _, f := range calibrationSettings {
			if f.ID == id {
				found = true
				original, ok := current[id]
				if !ok {
					return nil, fmt.Errorf("calibration setting is incomplete")
				}
				if wanted == original {
					break
				}
				raw, e := calibrationRaw(f, wanted, v)
				if e != nil {
					return nil, e
				}
				if strconv.Itoa(raw) != v[f.Key] {
					changes[f.Key] = strconv.Itoa(raw)
				}
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown calibration setting %q", id)
		}
	}
	if len(changes) == 0 {
		return bytes.Clone(data), nil
	}
	changes["Generale.Ufficiale"] = "0"
	for i := range doc {
		for j := range doc[i].Entries {
			entry := &doc[i].Entries[j]
			key := doc[i].Name + "." + entry.Key
			if value, ok := changes[key]; ok {
				entry.Value = value
				delete(changes, key)
			}
		}
	}
	if len(changes) > 0 {
		return nil, fmt.Errorf("calibration fields are missing")
	}
	return EncodeDocument(doc)
}
func calibrationSettingKey(key string) bool {
	for _, f := range calibrationSettings {
		if f.Key == key {
			return true
		}
	}
	for row := 0; row < 8; row++ {
		for col := 0; col < 2; col++ {
			if key == fmt.Sprintf("TInjDefault.TInjDefault%d_%d", row, col) {
				return true
			}
		}
	}
	return false
}

func describeCalibrationSetting(d *Difference, key string, before, after CalibrationSettings, valid bool, av, bv map[string]string) {
	for _, f := range calibrationSettings {
		if f.Key == key {
			d.Label = f.Label
			a, aok, b, bok := 0., false, 0., false
			for _, p := range before.Parameters {
				if p.ID == f.ID {
					a, aok = p.Value, true
				}
			}
			for _, p := range after.Parameters {
				if p.ID == f.ID {
					b, bok = p.Value, true
				}
			}
			d.Supported = d.Supported && valid && aok && bok
			if aok && bok {
				format := func(n float64) string {
					v := strconv.FormatFloat(n, 'f', -1, 64)
					if f.Unit == "ms" {
						v = fmt.Sprintf("%.2f", n)
					}
					if f.Unit != "" {
						v += " " + f.Unit
					}
					return v
				}
				d.Before, d.After = format(a), format(b)
			}
			if !d.Supported {
				d.Detail = "Calibration settings require a fresh matching read."
			}
			if aok && bok && d.Before == d.After {
				d.Detail = "Stored value changes from " + av[key] + " to " + bv[key] + "."
			}
			return
		}
	}
	for row := 0; row < 8; row++ {
		for col := 0; col < 2; col++ {
			if key == fmt.Sprintf("TInjDefault.TInjDefault%d_%d", row, col) {
				fuel := "LPG"
				if col == 1 {
					fuel = "CNG"
				}
				d.Label = fmt.Sprintf("Default gas injection · %s · point %d", fuel, row+1)
				d.Supported = d.Supported && valid && before.DefaultTime != nil && after.DefaultTime != nil
				for i, v := range []map[string]string{av, bv} {
					if raw, e := strconv.ParseUint(v[key], 10, 16); e == nil {
						value := fmt.Sprintf("%.2f ms", extraMilliseconds(uint16(raw)))
						if i == 0 {
							d.Before = value
						} else {
							d.After = value
						}
					}
				}
				if !d.Supported {
					d.Detail = "Default injection times require all eight matching rows and the timer clock."
				}
				if d.Before == d.After {
					d.Detail = "Stored timer word changes from " + av[key] + " to " + bv[key] + "."
				}
				return
			}
		}
	}
}
