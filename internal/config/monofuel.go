package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

const monofuelMask = uint64(256)

type monofuelField struct {
	Name, Key, Label, Unit, Kind string
	Record                       uint16
	Element, Width, Count        int
	Vector                       bool
	Min, Max, Step               float64
}

var monofuelFields = []monofuelField{
	{"priming_seconds", "TempoCicchetto", "Priming time", "s", "priming", 110, 0, 1, 1, false, 0, 4.8, .02},
	{"minimum_temperature", "Prt00120", "Minimum water temperature", "°C", "temperature", 104, 0, 1, 2, true, -40, 120, 1},
	{"maximum_temperature", "Prt00121", "Maximum water temperature", "°C", "temperature", 104, 1, 1, 2, true, -40, 120, 1},
	{"minimum_injections", "Prt00130", "Minimum injection count", "", "integer", 105, 0, 2, 4, true, 0, 65535, 1},
	{"maximum_injections", "Prt00131", "Maximum injection count", "", "integer", 105, 1, 2, 4, true, 0, 65535, 1},
	{"minimum_injection_ms", "Prt00132", "Minimum injection time", "ms", "timer", 105, 2, 2, 4, true, 0, 40, .01},
	{"maximum_injection_ms", "Prt00133", "Maximum injection time", "ms", "timer", 105, 3, 2, 4, true, 0, 40, .01},
	{"filter_rpm", "Prt0014", "Starting filter RPM limit", "rpm", "integer", 48, 0, 2, 1, false, 0, 8000, 1},
	{"filter_time_ms", "Prt0015", "Starting injection filter time", "ms", "timer", 98, 0, 2, 1, false, 0, 50, .01},
	{"filter_seconds", "Prt0016", "Starting filter duration", "s", "integer", 108, 0, 1, 1, false, 0, 10, 1},
}

type MonofuelSetup struct {
	Enabled            bool                   `json:"enabled"`
	CanEdit            bool                   `json:"can_edit"`
	CanSelect          bool                   `json:"can_select"`
	Values             map[string]float64     `json:"values"`
	Raw                map[string]uint16      `json:"raw"`
	TemperatureOptions []GasTemperatureOption `json:"temperature_options,omitempty"`
}
type MonofuelChanges map[string]float64

func (out *MonofuelChanges) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if e := json.Unmarshal(data, &fields); e != nil {
		return e
	}
	if fields == nil {
		return fmt.Errorf("choose starting values")
	}
	values := MonofuelChanges{}
	for key, b := range fields {
		if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
			return fmt.Errorf("starting values must be numbers")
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
func monofuelKey(f monofuelField) string  { return "Accensione-Cambio." + f.Key }
func monofuelQuery(f monofuelField) Query { return Query{f.Record, -1, -1, f.Vector} }
func monofuelValue(f monofuelField, raw uint16, v map[string]string) (float64, error) {
	switch f.Kind {
	case "priming":
		return float64(raw) / 50, nil
	case "timer":
		return extraMilliseconds(raw), nil
	case "temperature":
		curve, e := changeoverCurve(v)
		if e != nil {
			return 0, e
		}
		c, _, e := curve.Celsius(byte(raw))
		return math.Trunc(c), e
	default:
		return float64(raw), nil
	}
}
func monofuelRaw(f monofuelField, wanted float64, v map[string]string) (uint16, error) {
	if !extraGrid(wanted-f.Min, f.Max-f.Min, 1/f.Step) {
		return 0, fmt.Errorf("choose %s from %g to %g in steps of %g", f.Label, f.Min, f.Max, f.Step)
	}
	switch f.Kind {
	case "priming":
		return uint16(math.Round(wanted * 50)), nil
	case "timer":
		return extraTicks(wanted), nil
	case "temperature":
		curve, e := changeoverCurve(v)
		if e != nil {
			return 0, e
		}
		raw, e := curve.EncodeCelsius(wanted)
		return uint16(raw), e
	default:
		return uint16(wanted), nil
	}
}
func ReadMonofuelSetup(doc Document, reads []ReadResult) (MonofuelSetup, error) {
	out := MonofuelSetup{Values: map[string]float64{}, Raw: map[string]uint16{}, CanEdit: true, CanSelect: true}
	if _, e := ReadSensorSetup(doc, reads); e != nil {
		return out, e
	}
	v := documentValues(doc)
	f1, _ := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	f2, _ := strconv.ParseUint(v["Generale.Flag2"], 10, 16)
	out.Enabled = f1&monofuelMask != 0
	rr := restoreReads(reads)
	for _, f := range monofuelFields {
		n, e := strconv.ParseUint(v[monofuelKey(f)], 10, 8*f.Width)
		if e != nil {
			out.CanEdit = false
			continue
		}
		if reads != nil {
			r := rr[monofuelQuery(f)]
			if !r.Available {
				out.CanEdit = false
				continue
			}
			if len(r.Data) != f.Width*f.Count {
				return out, fmt.Errorf("malformed starting parameter")
			}
			raw := uint16(r.Data[f.Element*f.Width])
			if f.Width == 2 {
				raw = binary.LittleEndian.Uint16(r.Data[f.Element*2:])
			}
			if raw != uint16(n) {
				return out, fmt.Errorf("starting parameter evidence changed")
			}
		}
		value, e := monofuelValue(f, uint16(n), v)
		if e != nil {
			return out, e
		}
		out.Values[f.Name] = value
		out.Raw[f.Name] = uint16(n)
	}
	flagsFresh, clockFresh := true, true
	if reads != nil {
		flags := rr[Query{3, -1, -1, true}]
		clock := rr[Query{121, -1, -1, false}]
		flagsFresh = flags.Available && len(flags.Data) == 4 && uint64(binary.LittleEndian.Uint16(flags.Data))&^uint64(0x1800) == f1&^uint64(0x1800) && uint64(binary.LittleEndian.Uint16(flags.Data[2:])) == f2
		clockFresh = clock.Available && len(clock.Data) == 2 && binary.LittleEndian.Uint16(clock.Data) == 2560
	}
	out.CanSelect = flagsFresh && clockFresh && (out.Enabled || out.CanEdit)
	out.CanEdit = out.CanEdit && flagsFresh && clockFresh
	if curve, e := changeoverCurve(v); e == nil {
		for t := -40; t <= 120; t++ {
			raw, e := curve.EncodeCelsius(float64(t))
			if e != nil {
				return out, e
			}
			c, _, e := curve.Celsius(raw)
			if e != nil {
				return out, e
			}
			out.TemperatureOptions = append(out.TemperatureOptions, GasTemperatureOption{Celsius: t, Raw: raw, Actual: int(math.Trunc(c))})
		}
	}
	return out, nil
}
func monofuelParameterChanges(doc Document, desired MonofuelChanges, enabled bool) (map[string]string, error) {
	changes := map[string]string{}
	if len(desired) == 0 {
		return changes, nil
	}
	if !enabled {
		return nil, fmt.Errorf("starting parameters require Monofuel mode")
	}
	current, e := ReadMonofuelSetup(doc, nil)
	if e != nil {
		return nil, e
	}
	if !current.CanEdit {
		return nil, fmt.Errorf("starting parameters are incomplete")
	}
	v := documentValues(doc)
	for name, wanted := range desired {
		found := false
		for _, f := range monofuelFields {
			if f.Name != name {
				continue
			}
			found = true
			if wanted == current.Values[name] {
				continue
			}
			raw, e := monofuelRaw(f, wanted, v)
			if e != nil {
				return nil, e
			}
			if raw != current.Raw[name] {
				changes[monofuelKey(f)] = strconv.Itoa(int(raw))
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown starting parameter %q", name)
		}
	}
	return changes, nil
}
func monofuelMode(v map[string]string) bool {
	n, _ := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	return n&monofuelMask != 0
}
