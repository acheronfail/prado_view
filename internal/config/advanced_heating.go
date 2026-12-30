package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"

	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/temperature"
)

type advancedHeatingField struct {
	Name, Key, Component, Label, Unit string
	Index                             int
	Scale, Minimum, Maximum, Step     float64
}

var advancedHeatingFields = []advancedHeatingField{
	{"peak_microseconds", "TempoPicco0", "PreInj_tempoPicco", "Heating peak duration", "µs", 0, 1, 0, 65535, 1},
	{"hold_milliseconds", "TempoMantenimento1", "PreInj_tempoMantenimento", "Heating hold duration", "ms", 1, 1000, 0, 20, .1},
	{"petrol_minimum_milliseconds", "TempoinjBenzMinimo3", "PreInj_tempoBenzMin", "Heating minimum petrol time", "ms", 3, 1000, 2, 20, .1},
	{"pressure_maximum_bar", "PressioneGasMax4", "PreInj_pressGasMax", "Heating maximum gas pressure", "bar", 4, 1000, 0, 1.6, .1},
	{"gas_temperature_celsius", "TemperaturaGas11", "PreInj_temperaturaGas", "Heating gas temperature", "°C", 11, 0, 0, 40, 2},
}

// AdvancedHeatingChanges rejects JSON null rather than treating it as zero.
type AdvancedHeatingChanges map[string]float64

func (out *AdvancedHeatingChanges) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw == nil {
		return fmt.Errorf("choose advanced heating values")
	}
	values := AdvancedHeatingChanges{}
	for key, data := range raw {
		if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
			return fmt.Errorf("advanced heating values must be numbers")
		}
		var n float64
		if err := json.Unmarshal(data, &n); err != nil {
			return err
		}
		values[key] = n
	}
	*out = values
	return nil
}

type AdvancedHeating struct {
	Values      map[string]float64 `json:"values"`
	CanEdit     bool               `json:"can_edit"`
	PeakMaximum int                `json:"peak_maximum"`
}

func advancedHeatingKey(f advancedHeatingField) string  { return "PRERISCALDAMENTO_ADVANCED." + f.Key }
func advancedHeatingQuery(f advancedHeatingField) Query { return Query{241, f.Index, -1, false} }
func advancedHeatingPeakMaximum(clock, ticks uint16) int {
	// Native509203 -> RoundTo(-2) -> *1000; the editor also enforces word width.
	ms := float64(clock) / 4000 * .004 * float64(ticks)
	return min(65535, int(math.RoundToEven(ms*100)*10))
}
func advancedHeatingValue(f advancedHeatingField, raw uint16, values map[string]string) (string, error) {
	schema, e := loadComponentSchema()
	if e != nil {
		return "", e
	}
	format := schema.Formats[f.Component]
	if f.Index == 11 {
		selector, e := strconv.ParseUint(values["Temperatura.TipoSensoreTemperaturaGas"], 10, 16)
		if e != nil {
			return "", e
		}
		return preInjectionTemperatureValue(raw, uint16(selector), format)
	}
	if format.Transformation != "ttCustom" {
		return format.FormatValue(int64(raw))
	}
	table := schema.Custom[f.Component]
	i := sort.Search(len(table), func(i int) bool { return table[i].First > int64(raw) }) - 1
	if i < 0 {
		return "", fmt.Errorf("unresolved advanced heating conversion")
	}
	return table[i].Value, nil
}
func advancedHeatingRaw(f advancedHeatingField, wanted float64, values map[string]string) (uint16, error) {
	if math.IsNaN(wanted) || math.IsInf(wanted, 0) || wanted < f.Minimum || wanted > f.Maximum {
		return 0, fmt.Errorf("invalid %s", f.Label)
	}
	if f.Index == 11 {
		selector, e := strconv.ParseUint(values["Temperatura.TipoSensoreTemperaturaGas"], 10, 16)
		if e != nil {
			return 0, e
		}
		profile, e := temperature.SensorSelection(uint16(selector))
		if e != nil {
			return 0, e
		}
		raw, e := componentTemperatureCurves[profile.Reducer.Curve].EncodeCelsius(wanted)
		return uint16(raw), e
	}
	raw := math.Trunc(wanted * f.Scale)
	if raw < 0 || raw > 65535 {
		return 0, fmt.Errorf("heating value exceeds word width")
	}
	return uint16(raw), nil
}
func readAdvancedHeating(doc Document, reads []ReadResult) (AdvancedHeating, error) {
	out := AdvancedHeating{Values: map[string]float64{}, CanEdit: true}
	v := documentValues(doc)
	rr := restoreReads(reads)
	ticks, e := strconv.ParseUint(v["Arricchimento.TempoMaxCorrente"], 10, 16)
	if e != nil {
		out.CanEdit = false
	} else {
		out.PeakMaximum = advancedHeatingPeakMaximum(2560, uint16(ticks))
	}
	if reads != nil {
		caps := rr[Query{194, -1, -1, true}]
		out.CanEdit = caps.Available && len(caps.Data) == 30 && caps.Data[10]&2 != 0 && caps.Data[6]&1 != 0
		r := rr[Query{74, -1, -1, true}]
		clock := rr[Query{121, -1, -1, false}]
		if e != nil || !r.Available || len(r.Data) != 4 || !clock.Available || len(clock.Data) != 2 || binary.LittleEndian.Uint16(clock.Data) != 2560 {
			out.CanEdit = false
		} else {
			for i, key := range []string{"TempoMaxCorrente", "TempoMaxCorrente1"} {
				n, err := strconv.ParseUint(v["Arricchimento."+key], 10, 16)
				if err != nil || uint16(n) != binary.LittleEndian.Uint16(r.Data[2*i:]) {
					return out, fmt.Errorf("heating peak-limit source changed")
				}
			}
		}
	}
	for _, f := range advancedHeatingFields {
		key := advancedHeatingKey(f)
		value, err := strconv.ParseFloat(v[key], 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			out.CanEdit = false
			continue
		}
		if reads != nil {
			r := rr[advancedHeatingQuery(f)]
			if !r.Available {
				out.CanEdit = false
				continue
			}
			if len(r.Data) != 2 {
				return out, fmt.Errorf("malformed advanced heating word")
			}
			actual, err := advancedHeatingValue(f, binary.LittleEndian.Uint16(r.Data), v)
			if err != nil || comparableValue(key, actual) != comparableValue(key, v[key]) {
				return out, fmt.Errorf("advanced heating read source changed")
			}
		}
		out.Values[f.Name] = value
	}
	return out, nil
}
func editAdvancedHeating(doc Document, desired map[string]float64) (map[string]string, error) {
	if len(desired) == 0 {
		return nil, fmt.Errorf("choose advanced heating changes")
	}
	current, e := readAdvancedHeating(doc, nil)
	if e != nil {
		return nil, e
	}
	if !current.CanEdit {
		return nil, fmt.Errorf("advanced heating settings are incomplete")
	}
	v := documentValues(doc)
	changes := map[string]string{}
	for name, wanted := range desired {
		found := false
		for _, f := range advancedHeatingFields {
			if name != f.Name {
				continue
			}
			found = true
			old, ok := current.Values[name]
			if !ok {
				return nil, fmt.Errorf("advanced heating setting is unavailable")
			}
			if wanted == old {
				continue
			} // Preserve rounded or out-of-domain source bytes.
			if f.Index == 0 && wanted > float64(current.PeakMaximum) {
				return nil, fmt.Errorf("heating peak exceeds injector limit of %d µs", current.PeakMaximum)
			}
			if !extraGrid(wanted-f.Minimum, f.Maximum-f.Minimum, 1/f.Step) {
				return nil, fmt.Errorf("invalid %s step", f.Label)
			}
			raw, e := advancedHeatingRaw(f, wanted, v)
			if e != nil {
				return nil, e
			}
			actual, e := advancedHeatingValue(f, raw, v)
			if e != nil {
				return nil, e
			}
			// The saved engineering value must encode back to the same intended word.
			n, e := strconv.ParseFloat(actual, 64)
			if e != nil {
				return nil, e
			}
			canonical, e := advancedHeatingRaw(f, n, v)
			if e != nil || canonical != raw {
				return nil, fmt.Errorf("choose a representable %s value", f.Label)
			}
			if comparableValue(advancedHeatingKey(f), actual) != comparableValue(advancedHeatingKey(f), v[advancedHeatingKey(f)]) {
				changes[advancedHeatingKey(f)] = actual
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown advanced heating setting %q", name)
		}
	}
	return changes, nil
}
func advancedHeatingRestoreWrite(f advancedHeatingField, before, after map[string]string, rr map[Query]ReadResult) (RestoreWrite, error) {
	q := advancedHeatingQuery(f)
	r := rr[q]
	if !r.Available || len(r.Data) != 2 {
		return RestoreWrite{}, fmt.Errorf("advanced heating word is unavailable")
	}
	key := advancedHeatingKey(f)
	actual, e := advancedHeatingValue(f, binary.LittleEndian.Uint16(r.Data), before)
	if e != nil || comparableValue(key, actual) != comparableValue(key, before[key]) {
		return RestoreWrite{}, fmt.Errorf("advanced heating read source changed")
	}
	n, e := strconv.ParseFloat(after[key], 64)
	if e != nil {
		return RestoreWrite{}, e
	}
	raw, e := advancedHeatingRaw(f, n, after)
	if e != nil {
		return RestoreWrite{}, e
	}
	actual, e = advancedHeatingValue(f, raw, after)
	if e != nil || comparableValue(key, actual) != comparableValue(key, after[key]) {
		return RestoreWrite{}, fmt.Errorf("advanced heating value does not match stored precision")
	}
	data := make([]byte, 2)
	binary.LittleEndian.PutUint16(data, raw)
	return RestoreWrite{ConfigurationWrite: protocol.ConfigurationWrite{Record: 241, Row: f.Index, Column: -1, Data: data}, Query: q, Before: bytes.Clone(r.Data)}, nil
}
