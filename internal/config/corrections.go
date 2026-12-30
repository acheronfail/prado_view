package config

import (
	"github.com/acheronfail/prado_view/internal/temperature"
	"fmt"
	"math"
	"strconv"
)

type CorrectionPoint struct {
	Index int      `json:"index"`
	X     *float64 `json:"x,omitempty"`
	Label string   `json:"label"`
	Value float64  `json:"value"`
}
type CorrectionCurve struct {
	Kind       string                 `json:"kind"`
	Title      string                 `json:"title"`
	Unit       string                 `json:"unit"`
	Step       float64                `json:"step"`
	Min        float64                `json:"min"`
	Max        float64                `json:"max"`
	Points     []CorrectionPoint      `json:"points"`
	ValueUnit  string                 `json:"value_unit,omitempty"`
	AxisValues []TemperatureAxisValue `json:"axis_values,omitempty"`
}
type CorrectionEdit struct {
	Index int
	Value float64
}

func temperatureCorrectionAxis(raw byte) (int, error) {
	return temperature.DefaultCorrectionCelsius(raw)
}

func ReadCorrectionCurves(doc Document, reads []ReadResult) []CorrectionCurve {
	var out []CorrectionCurve
	if p, e := ReadPressureSetup(doc, reads); e == nil {
		c := CorrectionCurve{Kind: "gas_pressure", Title: "Gas pressure", Unit: "bar", Step: .01, Min: -99.9, Max: 99.9}
		for i, v := range p.Axis {
			x := float64(v) / 1000
			c.Points = append(c.Points, CorrectionPoint{i, &x, fmt.Sprintf("%.3f bar", x), float64(p.Corrections[i]) / 100})
		}
		out = append(out, c)
	}
	for _, kind := range []string{"gas_temperature", "reducer_temperature"} {
		if c, e := readTemperatureCorrection(doc, reads, kind); e == nil {
			out = append(out, c)
		}
	}
	if curve, err := readRailPressure(doc, reads); err == nil {
		out = append(out, curve)
	}
	return out
}
func readTemperatureCorrection(doc Document, reads []ReadResult, kind string) (CorrectionCurve, error) {
	v := documentValues(doc)
	if _, e := ReadSensorSetup(doc, reads); e != nil {
		return CorrectionCurve{}, e
	}
	reducerCurve, gasCurve, e := selectedTemperatureCurves(v)
	if e != nil {
		return CorrectionCurve{}, e
	}
	selectedCurve := reducerCurve // native505ff8: RifMot uses the reducer helper.
	axis, coeff, ar, cr, title := "RifMot", "CoeffMot", uint16(92), uint16(93), "Gas temperature"
	if kind == "reducer_temperature" {
		axis, coeff, ar, cr, title = "Rif", "Coeff", 42, 43, "Reducer temperature"
		selectedCurve = gasCurve // native5060ec: Rif uses the gas helper.
	} else if kind != "gas_temperature" {
		return CorrectionCurve{}, fmt.Errorf("unknown correction table")
	}
	var rr map[Query]ReadResult
	if reads != nil {
		rr = restoreReads(reads)
		for q, size := range map[Query]int{{3, -1, -1, true}: 4, {ar, -1, -1, true}: 10, {cr, -1, -1, true}: 9} {
			r := rr[q]
			if !r.Available || len(r.Data) != size {
				return CorrectionCurve{}, fmt.Errorf("temperature correction table is unavailable")
			}
		}
	}
	number := func(prefix string, index int) (int, error) {
		n, e := strconv.Atoi(v[fmt.Sprintf("Temperatura.%s%d", prefix, index)])
		if e != nil || n < 0 || n > 255 {
			return 0, fmt.Errorf("invalid temperature correction value")
		}
		if reads != nil {
			record := ar
			if prefix == coeff {
				record = cr
			}
			actual := rr[Query{record, -1, -1, true}].Data
			if index >= len(actual) || actual[index] != byte(n) {
				return 0, fmt.Errorf("temperature correction evidence changed")
			}
		}
		return n, nil
	}
	start, se := number(axis, 0)
	end, ee := number(axis, 9)
	if se != nil || ee != nil || start != 0 || end != 255 {
		return CorrectionCurve{}, fmt.Errorf("invalid temperature correction sentinels")
	}
	c := CorrectionCurve{Kind: kind, Title: title, Unit: "°C", Step: 1, Min: -100, Max: 100}
	c.AxisValues, e = temperatureAxisValues(selectedCurve)
	if e != nil {
		return c, e
	}
	last := -1000
	for i := 8; i >= 1; i-- {
		raw, e := number(axis, i)
		if e != nil {
			return c, e
		}
		x, e := selectedCurve.CorrectionCelsius(byte(raw))
		if e != nil || x <= last {
			return c, fmt.Errorf("temperature correction axis must increase")
		}
		last = x
		raw, e = number(coeff, i)
		if e != nil {
			return c, e
		}
		value := float64(x)
		c.Points = append(c.Points, CorrectionPoint{i, &value, fmt.Sprintf("%d °C", x), float64(raw - 100)})
	}
	raw, e := number(coeff, 0)
	if e != nil {
		return c, e
	}
	// Native LANG_MAIN293 is LABELOLTRE / "Over". This is a ninth correction,
	// not another numeric0°C knot. Hidden axis9 and both sentinels stay untouched.
	c.Points = append(c.Points, CorrectionPoint{0, nil, fmt.Sprintf("Over %d °C", last), float64(raw - 100)})
	return c, nil
}
func correctionStoredValue(kind string, value float64) (int, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("choose a finite correction")
	}
	if kind == "rail_pressure" {
		if value < 0 || value > 12 {
			return 0, fmt.Errorf("choose a low rail-pressure threshold from0 to12 bar")
		}
		return int(float64(value * 1000)), nil // native505e0c: millibar, truncation toward zero
	}
	if kind == "gas_pressure" {
		if value < -99.9 || value > 99.9 {
			return 0, fmt.Errorf("choose a pressure correction from −99.9 to 99.9%%")
		}
		return int(float64(value * 100)), nil // native50622c truncates toward zero
	}
	if kind != "gas_temperature" && kind != "reducer_temperature" {
		return 0, fmt.Errorf("choose a correction table")
	}
	if value < -100 || value > 100 || math.Trunc(value) != value {
		return 0, fmt.Errorf("choose a whole temperature correction from −100 to 100%%")
	}
	return int(value) + 100, nil
}
func EditCorrections(data []byte, kind string, edits []CorrectionEdit) ([]byte, error) {
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	var curve *CorrectionCurve
	for _, c := range ReadCorrectionCurves(doc, nil) {
		if c.Kind == kind {
			curve = &c
			break
		}
	}
	if curve == nil {
		return nil, fmt.Errorf("this correction table is unavailable")
	}
	changes := map[string]string{}
	seen := map[int]bool{}
	prefix := "PressioneDifferenziale.CoeffPressDiff"
	if kind == "gas_temperature" {
		prefix = "Temperatura.CoeffMot"
	}
	if kind == "reducer_temperature" {
		prefix = "Temperatura.Coeff"
	}
	if kind == "rail_pressure" {
		prefix = "Accensione-Cambio.Prt0019"
	}
	for _, edit := range edits {
		found := false
		unchanged := false
		for _, p := range curve.Points {
			if p.Index == edit.Index {
				found = true
				unchanged = edit.Value == p.Value
				break
			}
		}
		if !found || seen[edit.Index] {
			return nil, fmt.Errorf("choose each correction point once")
		}
		seen[edit.Index] = true
		if unchanged {
			continue
		}
		raw, e := correctionStoredValue(kind, edit.Value)
		if e != nil {
			return nil, e
		}
		changes[prefix+strconv.Itoa(edit.Index)] = strconv.Itoa(raw)
	}
	v := documentValues(doc)
	changed := false
	for k, value := range changes {
		if v[k] != value {
			changed = true
		}
	}
	if changed {
		changes["Generale.Ufficiale"] = "0"
	}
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
		return nil, fmt.Errorf("correction values are missing from this configuration")
	}
	return EncodeDocument(doc)
}
