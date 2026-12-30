package config

import (
	"fmt"
	"math"
	"strconv"

	"github.com/acheronfail/prado_view/internal/temperature"
)

type TemperatureAxisEdit struct {
	Index   int `json:"index"`
	Celsius int `json:"celsius"`
}

// TemperatureAxisValue lets the editor preview selected-curve quantisation
// without reimplementing native sensor arithmetic in JavaScript.
type TemperatureAxisValue struct {
	Value  int `json:"value"`
	Stored int `json:"stored"`
}

func temperatureAxisValues(curve temperature.Curve) ([]TemperatureAxisValue, error) {
	cold, _, err := curve.Celsius(255)
	if err != nil {
		return nil, err
	}
	hot, _, err := curve.Celsius(0)
	if err != nil {
		return nil, err
	}
	low, high := int(math.Floor(cold)), int(math.Ceil(hot))
	if high < low || high-low > 1000 {
		return nil, fmt.Errorf("unsupported temperature-axis range")
	}
	values := make([]TemperatureAxisValue, 0, high-low+1)
	for n := low; n <= high; n++ {
		raw, err := curve.EncodeCelsius(float64(n))
		if err != nil {
			return nil, err
		}
		stored, err := curve.CorrectionCelsius(raw)
		if err != nil {
			return nil, err
		}
		values = append(values, TemperatureAxisValue{n, stored})
	}
	return values, nil
}

// temperatureAxisChoice applies native numeric-neighbour guards and also rejects
// quantised collisions before a complete candidate is assembled.
func temperatureAxisChoice(curve CorrectionCurve, edit TemperatureAxisEdit) (TemperatureAxisValue, error) {
	i, n := edit.Index, edit.Celsius
	if i < 1 || i > 8 {
		return TemperatureAxisValue{}, fmt.Errorf("choose a numeric temperature point; Over is fixed")
	}
	var current, lower, upper *float64
	for _, point := range curve.Points {
		if point.Index == i {
			current = point.X
		}
		if point.Index == i+1 {
			lower = point.X
		}
		if point.Index == i-1 {
			upper = point.X
		}
	}
	if current == nil {
		return TemperatureAxisValue{}, fmt.Errorf("temperature point is unavailable")
	}
	if n == int(*current) {
		return TemperatureAxisValue{n, n}, nil
	}
	fits := func(value int) bool {
		return (lower == nil || value > int(*lower)) && (upper == nil || value < int(*upper))
	}
	if !fits(n) {
		return TemperatureAxisValue{}, fmt.Errorf("temperature points must stay between their neighbours")
	}
	for _, value := range curve.AxisValues {
		if value.Value == n {
			if !fits(value.Stored) {
				return TemperatureAxisValue{}, fmt.Errorf("stored temperature points must stay between their neighbours")
			}
			return value, nil
		}
	}
	return TemperatureAxisValue{}, fmt.Errorf("choose a temperature within this sensor's range")
}

// EditTemperatureAxes mirrors integer absolute edits in the native correction
// grid. Sentinels/Over remain locked, coefficients stay untouched, and both the
// requested and stored headings must fit strictly between their neighbours.
func EditTemperatureAxes(data []byte, kind string, edits []TemperatureAxisEdit) ([]byte, error) {
	doc, err := OpenDocument(data)
	if err != nil {
		return nil, err
	}
	before, err := readTemperatureCorrection(doc, nil, kind)
	if err != nil {
		return nil, err
	}
	values := documentValues(doc)
	reducerCurve, gasCurve, err := selectedTemperatureCurves(values)
	if err != nil {
		return nil, err
	}
	selectedCurve := reducerCurve
	prefix := "Temperatura.RifMot"
	if kind == "reducer_temperature" {
		prefix = "Temperatura.Rif"
		selectedCurve = gasCurve
	}
	rawBefore := map[int]int{}
	headings := map[int]int{}
	for _, point := range before.Points {
		if point.X != nil {
			headings[point.Index] = int(*point.X)
			rawBefore[point.Index], _ = strconv.Atoi(values[prefix+strconv.Itoa(point.Index)])
		}
	}
	seen := map[int]bool{}
	changes := map[string]string{}
	for _, edit := range edits {
		i, n := edit.Index, edit.Celsius
		if i < 1 || i > 8 || seen[i] {
			return nil, fmt.Errorf("choose each numeric temperature point once; Over is fixed")
		}
		seen[i] = true
		if n == headings[i] {
			continue
		} // Preserve noncanonical raw values when unedited.
		if _, err := temperatureAxisChoice(before, edit); err != nil {
			return nil, err
		}
		raw, err := selectedCurve.EncodeCelsius(float64(n))
		if err != nil {
			return nil, err
		}
		if int(raw) != rawBefore[i] {
			changes[prefix+strconv.Itoa(i)] = strconv.Itoa(int(raw))
		}
	}
	if len(changes) == 0 {
		return EncodeDocument(doc)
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
		return nil, fmt.Errorf("temperature-axis settings are missing")
	}
	if _, err := readTemperatureCorrection(doc, nil, kind); err != nil {
		return nil, fmt.Errorf("stored temperature points must remain strictly increasing: %w", err)
	}
	return EncodeDocument(doc)
}
