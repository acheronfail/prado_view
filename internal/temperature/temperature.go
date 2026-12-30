package temperature

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
)

type Curve struct {
	Base int   `json:"base_c"`
	Step int   `json:"step_c"`
	ADC  []int `json:"adc"`
}

//go:embed sensor_curves.json
var curveData []byte

func LoadCurves() map[string]Curve {
	var data struct {
		Curves map[string]Curve `json:"curves"`
	}
	if err := json.Unmarshal(curveData, &data); err != nil {
		panic(err)
	}
	return data.Curves
}

// convert follows 4f61f8/4f6454, including endpoint extrapolation, duplicate
// ADC midpoint handling and ad711c's truncation toward zero.
func (c Curve) interpolate(raw byte) (num, den int, outside bool, err error) {
	if len(c.ADC) < 2 || c.Step <= 0 {
		return 0, 0, false, fmt.Errorf("invalid temperature curve")
	}
	for i := 1; i < len(c.ADC); i++ {
		if c.ADC[i] > c.ADC[i-1] {
			return 0, 0, false, fmt.Errorf("temperature curve is not descending")
		}
	}
	i := 0
	for i < len(c.ADC)-1 && int(raw) < c.ADC[i] {
		i++
	}
	if i == 0 {
		if c.ADC[0] == c.ADC[1] {
			num, den = 2*c.Base-c.Step, 2
		} else {
			den = c.ADC[0] - c.ADC[1]
			num = c.Base*den - (int(raw)-c.ADC[0])*c.Step
		}
	} else if c.ADC[i] == c.ADC[i-1] {
		num, den = 2*c.Base+(2*i-1)*c.Step, 2
	} else {
		den = c.ADC[i-1] - c.ADC[i]
		num = (c.Base+i*c.Step)*den - (int(raw)-c.ADC[i])*c.Step
	}
	return num, den, int(raw) > c.ADC[0] || int(raw) < c.ADC[len(c.ADC)-1], nil
}
func (c Curve) Convert(raw byte) (float64, bool, error) {
	num, den, outside, e := c.interpolate(raw)
	if e != nil {
		return 0, false, e
	}
	return float64(num / den), outside, nil
}

// Celsius preserves the fractional temperature used by AEB when migrating
// settings between sensors. Convert retains the integer display convention.
func (c Curve) Celsius(raw byte) (float64, bool, error) {
	return c.CelsiusWord(uint16(raw))
}

// CelsiusWord handles the word-valued pre-injection component. Its native
// callback accepts the full unsigned word and extrapolates beyond the ADC table.
func (c Curve) CelsiusWord(raw uint16) (float64, bool, error) {
	_, _, _, err := c.interpolate(0)
	if err != nil {
		return 0, false, err
	}
	i := 0
	for i < len(c.ADC)-1 && int(raw) < c.ADC[i] {
		i++
	}
	var position float64
	if i == 0 {
		if c.ADC[0] == c.ADC[1] {
			position = -0.5
		} else {
			position = -float64(int(raw)-c.ADC[0]) / float64(c.ADC[0]-c.ADC[1])
		}
	} else if c.ADC[i] == c.ADC[i-1] {
		position = float64(i) - 0.5
	} else {
		fraction := float64(int(raw)-c.ADC[i]) / float64(c.ADC[i-1]-c.ADC[i])
		position = float64(i) - fraction
	}
	// Explicit rounding prevents fused multiply/add from changing the native
	// 53-bit x87 operation sequence.
	scaled := float64(position * float64(c.Step))
	outside := int(raw) > c.ADC[0] || int(raw) < c.ADC[len(c.ADC)-1]
	return float64(c.Base) + scaled, outside, nil
}

// EncodeCelsius follows AEB's selected-curve setter, including its float32
// input staging. Individual configuration controls apply their own bounds.
func (c Curve) EncodeCelsius(celsius float64) (byte, error) {
	return c.inverse(float32(celsius))
}

// DefaultCorrectionCelsius mirrors the correction-grid getter's forward
// interpolation followed by +0.5 and truncation. Preserve fractions until that
// last operation, including negative temperatures and duplicate-ADC midpoints.
func DefaultCorrectionCelsius(raw byte) (int, error) {
	num, den, _, e := defaultCurve.interpolate(raw)
	if e != nil {
		return 0, e
	}
	return (2*num + den) / (2 * den), nil
}

// CorrectionCelsius follows the native axis getter: preserve fractions, add
// 0.5, then truncate toward zero, including negative values.
func (c Curve) CorrectionCelsius(raw byte) (int, error) {
	value, _, err := c.Celsius(raw)
	if err != nil {
		return 0, err
	}
	return int(value + 0.5), nil
}

var defaultCurve = LoadCurves()["default"]

// inverse follows native4f65c0: intermediate offset/fraction are stored as
// float32; interpolated ADC is truncated toward zero and clipped to a byte.
func (c Curve) inverse(celsius float32) (byte, error) {
	if len(c.ADC) < 2 || c.Step <= 0 || math.IsNaN(float64(celsius)) || math.IsInf(float64(celsius), 0) {
		return 0, fmt.Errorf("invalid temperature conversion")
	}
	offset := float32(celsius - float32(c.Base))
	exactFraction := float64(offset) / float64(c.Step)
	fraction := float32(exactFraction)
	index := int(exactFraction)
	if index < 0 {
		index = 0
	}
	if index >= len(c.ADC)-1 {
		index = len(c.ADC) - 2
	}
	raw := int(float64(c.ADC[index]) + (float64(fraction)-float64(index))*float64(c.ADC[index+1]-c.ADC[index]))
	if raw < 0 {
		raw = 0
	}
	if raw > 255 {
		raw = 255
	}
	return byte(raw), nil
}
func DefaultCelsius(raw byte) (float64, bool, error) { return defaultCurve.Convert(raw) }
func EncodeDefault(celsius int) (byte, int, error) {
	if celsius < -40 || celsius > 120 {
		return 0, 0, fmt.Errorf("choose a reducer temperature from −40 to 120°C")
	}
	raw, err := defaultCurve.inverse(float32(celsius))
	if err != nil {
		return 0, 0, err
	}
	actual, _, err := DefaultCelsius(raw)
	return raw, int(actual), err
}
func ValidDefaultRaw(raw uint16) bool {
	if raw > 255 {
		return false
	}
	c, outside, err := DefaultCelsius(byte(raw))
	return err == nil && !outside && c >= -40 && c <= 120
}

// EncodeGasLimit uses AEB's default-curve diagnosis setters. These bounds belong
// to the individual controls; they do not widen reducer changeover limits.
func EncodeGasLimit(celsius int, high bool) (byte, int, error) {
	return defaultCurve.EncodeGasLimit(celsius, high)
}

// EncodeGasLimit applies the native control bounds to this selected curve.
func (c Curve) EncodeGasLimit(celsius int, high bool) (byte, int, error) {
	min, max := -20, 15
	if high {
		min, max = 110, 140
	}
	if celsius < min || celsius > max {
		return 0, 0, fmt.Errorf("choose a temperature from %d to %d°C", min, max)
	}
	raw, e := c.inverse(float32(celsius))
	if e != nil {
		return 0, 0, e
	}
	actual, _, e := c.Convert(raw)
	return raw, int(actual), e
}
