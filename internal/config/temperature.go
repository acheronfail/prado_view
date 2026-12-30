package config

import (
	"github.com/acheronfail/prado_view/internal/temperature"
	"fmt"
	"strconv"
)

type GasTemperatureOption struct {
	Celsius int  `json:"celsius"`
	Raw     byte `json:"raw"`
	Actual  int  `json:"actual"`
}
type GasTemperatureLimit struct {
	Celsius    int                    `json:"celsius"`
	Enabled    bool                   `json:"enabled"`
	CanDisable bool                   `json:"can_disable"`
	Options    []GasTemperatureOption `json:"options"`
}
type TemperatureSetup struct {
	Low  *GasTemperatureLimit `json:"low,omitempty"`
	High *GasTemperatureLimit `json:"high,omitempty"`
}
type TemperatureEdit struct {
	LowEnabled  *bool `json:"low_enabled,omitempty"`
	LowCelsius  *int  `json:"low_celsius,omitempty"`
	HighCelsius *int  `json:"high_celsius,omitempty"`
}

// ReadTemperatureSetup exposes the established ordinary sensor curves. Live feature
// bits are a fresh record194 reply, never inferred from factory/file defaults.
// AEB files do not retain those capability bytes; their offline editor is
// projected independently, then complete-file loading uses a fresh comparison.
func ReadTemperatureSetup(doc Document, reads []ReadResult) (TemperatureSetup, error) {
	v := documentValues(doc)
	if _, err := ReadSensorSetup(doc, reads); err != nil {
		return TemperatureSetup{}, err
	}
	lowCurve, highCurve, e := selectedTemperatureCurves(v)
	if e != nil {
		return TemperatureSetup{}, e
	}
	var raw [4]byte
	for i := range raw {
		n, e := strconv.Atoi(v[fmt.Sprintf("Diagnosi.TempDiagnosi%d", i)])
		if e != nil || n < 0 || n > 255 {
			return TemperatureSetup{}, fmt.Errorf("invalid temperature threshold")
		}
		raw[i] = byte(n)
	}
	low, high := true, true
	if reads != nil {
		rr := restoreReads(reads)
		for q, size := range map[Query]int{{3, -1, -1, true}: 4, {81, -1, -1, true}: 4} {
			r := rr[q]
			if !r.Available || len(r.Data) != size {
				return TemperatureSetup{}, fmt.Errorf("temperature thresholds are unavailable from this ECU")
			}
		}
		for i, value := range rr[Query{81, -1, -1, true}].Data {
			if value != raw[i] {
				return TemperatureSetup{}, fmt.Errorf("temperature threshold evidence changed")
			}
		}
		caps := rr[Query{194, -1, -1, true}]
		if !caps.Available || len(caps.Data) != 30 {
			return TemperatureSetup{}, fmt.Errorf("temperature capabilities are unavailable from this ECU")
		}
		low = caps.Data[6]&2 != 0
		high = caps.Data[8]&32 != 0
		enabled := rr[Query{28, -1, -1, true}]
		high = high && enabled.Available && len(enabled.Data) == 5
	}
	// Native high-limit visibility also requires diagnosis enable bit0 for group2.
	diagnostic, e := strconv.Atoi(v["Diagnosi.Abilitazione2"])
	high = high && e == nil && diagnostic >= 0 && diagnostic <= 255 && diagnostic&1 != 0
	limit := func(index int) (*GasTemperatureLimit, error) {
		curve := lowCurve
		if index == 1 {
			curve = highCurve
		}
		c, _, e := curve.Convert(raw[index])
		if e != nil {
			return nil, e
		}
		s := &GasTemperatureLimit{Celsius: int(c), Enabled: index == 1 || c > -40}
		off, e := lowCurve.EncodeCelsius(-40)
		if e != nil {
			return nil, e
		}
		offC, _, e := lowCurve.Convert(off)
		if e != nil {
			return nil, e
		}
		s.CanDisable = index == 2 && offC <= -40
		min, max := -20, 15
		if index == 1 {
			min, max = 110, 140
		}
		for t := min; t <= max; t++ {
			r, actual, e := curve.EncodeGasLimit(t, index == 1)
			if e != nil {
				return nil, e
			}
			s.Options = append(s.Options, GasTemperatureOption{t, r, actual})
		}
		return s, nil
	}
	var s TemperatureSetup
	if low {
		s.Low, e = limit(2)
		if e != nil {
			return s, e
		}
	}
	if high {
		s.High, e = limit(1)
		if e != nil {
			return s, e
		}
	}
	if s.Low == nil && s.High == nil {
		return s, fmt.Errorf("no supported temperature controls are enabled on this ECU")
	}
	return s, nil
}

// EditTemperatureSetup stages selected controls only, preserving all other bytes
// in the four-element diagnosis temperature vector. Disabling low-temperature
// fallback encodes AEB's -40°C sentinel; enabling it starts at0°C when no explicit
// threshold is supplied, matching CheckTempGasBassaClick.
func EditTemperatureSetup(data []byte, edit TemperatureEdit) ([]byte, error) {
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	before, e := ReadTemperatureSetup(doc, nil)
	if e != nil {
		return nil, e
	}
	if edit.LowEnabled == nil && edit.LowCelsius == nil && edit.HighCelsius == nil {
		return nil, fmt.Errorf("choose temperature changes")
	}
	v := documentValues(doc)
	lowCurve, highCurve, e := selectedTemperatureCurves(v)
	if e != nil {
		return nil, e
	}
	changes := map[string]string{}
	if edit.LowEnabled != nil || edit.LowCelsius != nil {
		if before.Low == nil {
			return nil, fmt.Errorf("low temperature fallback is unavailable")
		}
		enabled := before.Low.Enabled
		if edit.LowEnabled != nil {
			enabled = *edit.LowEnabled
		}
		if !enabled {
			if edit.LowCelsius != nil {
				return nil, fmt.Errorf("enable low temperature fallback before choosing its threshold")
			}
			if before.Low.Enabled {
				r, e := lowCurve.EncodeCelsius(-40)
				if e != nil {
					return nil, e
				}
				actual, _, e := lowCurve.Convert(r)
				if e != nil {
					return nil, e
				}
				if actual > -40 {
					return nil, fmt.Errorf("off cannot be stored with this sensor curve; the closest threshold is %g°C", actual)
				}
				changes["Diagnosi.TempDiagnosi2"] = strconv.Itoa(int(r))
			}
		} else if edit.LowCelsius != nil {
			// Preserve an unchanged custom stored value; editing another field must not
			// quantize this field a second time.
			if *edit.LowCelsius != before.Low.Celsius || !before.Low.Enabled {
				r, _, e := lowCurve.EncodeGasLimit(*edit.LowCelsius, false)
				if e != nil {
					return nil, e
				}
				changes["Diagnosi.TempDiagnosi2"] = strconv.Itoa(int(r))
			}
		} else if !before.Low.Enabled {
			r, _, _ := lowCurve.EncodeGasLimit(0, false)
			changes["Diagnosi.TempDiagnosi2"] = strconv.Itoa(int(r))
		}
	}
	if edit.HighCelsius != nil {
		if before.High == nil {
			return nil, fmt.Errorf("high gas temperature diagnosis is not enabled")
		}
		if *edit.HighCelsius != before.High.Celsius {
			r, _, e := highCurve.EncodeGasLimit(*edit.HighCelsius, true)
			if e != nil {
				return nil, e
			}
			changes["Diagnosi.TempDiagnosi1"] = strconv.Itoa(int(r))
		}
	}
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
		return nil, fmt.Errorf("temperature settings are missing from the configuration")
	}
	return EncodeDocument(doc)
}

func selectedTemperatureCurves(values map[string]string) (temperature.Curve, temperature.Curve, error) {
	n, e := strconv.ParseUint(values["Temperatura.TipoSensoreTemperaturaGas"], 10, 16)
	if e != nil {
		return temperature.Curve{}, temperature.Curve{}, e
	}
	profile, e := temperature.SensorSelection(uint16(n))
	if e != nil {
		return temperature.Curve{}, temperature.Curve{}, e
	}
	// Native50594c/5058c8: diagnosis index2 uses the reducer curve; index1
	// uses the gas curve. Do not infer the arithmetic from the English labels.
	return componentTemperatureCurves[profile.Reducer.Curve], componentTemperatureCurves[profile.Gas.Curve], nil
}
