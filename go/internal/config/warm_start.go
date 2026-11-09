package config

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

// WarmStartSetup follows the ordinary native warm-start checkbox and enum195.
// The threshold uses the selected gas curve, despite the engine-temperature label.
type WarmStartSetup struct {
	Enabled            bool                  `json:"enabled"`
	Temperature        ChangeoverTemperature `json:"temperature"`
	CanEditTemperature bool                  `json:"can_edit_temperature"`
}

type WarmStartEdit struct {
	Enabled     *bool `json:"enabled,omitempty"`
	Temperature *int  `json:"temperature_celsius,omitempty"`
}

func ReadWarmStartSetup(doc Document, reads []ReadResult) (WarmStartSetup, error) {
	var out WarmStartSetup
	if _, err := ReadSensorSetup(doc, reads); err != nil {
		return out, err
	}
	v := documentValues(doc)
	speed, err := strconv.ParseUint(v["Accensione-Cambio.GiriPerCambio"], 10, 16)
	if err != nil || speed == 0 {
		return out, fmt.Errorf("warm start requires petrol-to-gas changeover")
	}
	flags, err := strconv.ParseUint(v["Generale.Flag3"], 10, 16)
	if err != nil {
		return out, err
	}
	flags4, err := strconv.ParseUint(v["Generale.Flag4"], 10, 16)
	if err != nil {
		return out, err
	}
	raw, err := strconv.ParseUint(v["Accensione-Cambio.TemperaturaGasCaldo"], 10, 8)
	if err != nil {
		return out, err
	}
	out.Enabled = flags&2 != 0
	out.CanEditTemperature = true
	if reads != nil {
		rr := restoreReads(reads)
		f, t := rr[Query{192, -1, -1, true}], rr[Query{195, -1, -1, false}]
		if !f.Available || len(f.Data) != 4 || !t.Available || len(t.Data) != 1 {
			return out, fmt.Errorf("warm-start records unavailable")
		}
		if binary.LittleEndian.Uint16(f.Data) != uint16(flags) || binary.LittleEndian.Uint16(f.Data[2:]) != uint16(flags4) || t.Data[0] != byte(raw) {
			return out, fmt.Errorf("warm-start evidence changed")
		}
		s := rr[Query{16, -1, -1, false}]
		if !s.Available || len(s.Data) != 2 || binary.LittleEndian.Uint16(s.Data) != uint16(speed) {
			return out, fmt.Errorf("changeover evidence changed")
		}
		caps := rr[Query{194, -1, -1, true}]
		out.CanEditTemperature = caps.Available && len(caps.Data) == 30 && caps.Data[10]&32 != 0
	}
	curve, err := changeoverCurve(v)
	if err != nil {
		return out, err
	}
	c, outside, err := curve.Convert(byte(raw))
	if err != nil || outside {
		return out, fmt.Errorf("warm-start threshold is outside the sensor curve")
	}
	out.Temperature = ChangeoverTemperature{Raw: uint16(raw), Celsius: int(c)}
	for t := 20; t <= 70; t++ {
		encoded, err := curve.EncodeCelsius(float64(t))
		if err != nil {
			return out, err
		}
		actual, _, err := curve.Convert(encoded)
		if err != nil {
			return out, err
		}
		out.Temperature.Options = append(out.Temperature.Options, GasTemperatureOption{Celsius: t, Raw: encoded, Actual: int(actual)})
	}
	return out, nil
}

// EditWarmStartSetup stages changes only. A changed checkbox resets the native
// threshold to60C even when disabling; an explicit threshold is applied afterwards.
func EditWarmStartSetup(data []byte, edit WarmStartEdit) ([]byte, error) {
	if edit.Enabled == nil && edit.Temperature == nil {
		return nil, fmt.Errorf("choose a warm-start change")
	}
	doc, err := OpenDocument(data)
	if err != nil {
		return nil, err
	}
	before, err := ReadWarmStartSetup(doc, nil)
	if err != nil {
		return nil, err
	}
	v := documentValues(doc)
	changes := map[string]string{}
	raw := before.Temperature.Raw
	curve, err := changeoverCurve(v)
	if err != nil {
		return nil, err
	}
	if edit.Enabled != nil && *edit.Enabled != before.Enabled {
		flags, _ := strconv.Atoi(v["Generale.Flag3"])
		if *edit.Enabled {
			flags |= 2
		} else {
			flags &^= 2
		}
		changes["Generale.Flag3"] = strconv.Itoa(flags)
		encoded, err := curve.EncodeCelsius(60)
		if err != nil {
			return nil, err
		}
		raw = uint16(encoded)
	}
	if edit.Temperature != nil {
		enabled := before.Enabled
		if edit.Enabled != nil {
			enabled = *edit.Enabled
		}
		if !enabled {
			return nil, fmt.Errorf("enable warm start before editing its temperature")
		}
		if *edit.Temperature < 20 || *edit.Temperature > 70 {
			return nil, fmt.Errorf("choose a warm-start temperature from20 to70°C")
		}
		// No-op displayed values retain their original ADC; a toggle still resets60C.
		if len(changes) > 0 || *edit.Temperature != before.Temperature.Celsius {
			encoded, err := curve.EncodeCelsius(float64(*edit.Temperature))
			if err != nil {
				return nil, err
			}
			raw = uint16(encoded)
		}
	}
	if raw != before.Temperature.Raw {
		changes["Accensione-Cambio.TemperaturaGasCaldo"] = strconv.Itoa(int(raw))
	}
	if len(changes) == 0 {
		return append([]byte(nil), data...), nil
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
		return nil, fmt.Errorf("warm-start fields missing")
	}
	return EncodeDocument(doc)
}
