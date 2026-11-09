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
func (c Curve) Convert(raw byte) (float64, bool, error) {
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
