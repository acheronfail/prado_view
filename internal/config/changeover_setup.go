package config

import (
	"fmt"
	"strconv"

	"github.com/acheronfail/prado_view/internal/temperature"
)

type ChangeoverTemperature struct {
	Raw     uint16                 `json:"raw"`
	Celsius int                    `json:"celsius"`
	Options []GasTemperatureOption `json:"options"`
}
type ChangeoverSetup struct {
	Monofuel    bool
	Emergency   *EmergencyStartAllowance
	StartStop   *StartStopSetup
	Overlap     *ChangeoverOverlap
	Transition  *CylinderTransition
	Speed       uint16
	Delay       uint16
	Temperature *ChangeoverTemperature
}
type ChangeoverEdit struct {
	GasTemperatureEnabled *bool           `json:"gas_temperature_enabled,omitempty"`
	GasTemperatureCelsius *int            `json:"gas_temperature_celsius,omitempty"`
	Monofuel              *bool           `json:"monofuel,omitempty"`
	MonofuelParameters    MonofuelChanges `json:"monofuel_parameters,omitempty"`
	EmergencyStarts       *int            `json:"emergency_starts,omitempty"`
	StartStop             *bool           `json:"start_stop,omitempty"`
	OverlapMilliseconds   *int            `json:"overlap_milliseconds,omitempty"`
	TransitionInjections  *int            `json:"transition_injections,omitempty"`
	WarmStart             *WarmStartEdit  `json:"warm_start,omitempty"`
	Speed                 uint16          `json:"speed"`
	Delay                 uint16          `json:"delay"`
	Temperature           *int            `json:"temperature_celsius,omitempty"`
}

func changeoverCurve(values map[string]string) (temperature.Curve, error) {
	selector, e := strconv.ParseUint(values["Temperatura.TipoSensoreTemperaturaGas"], 10, 16)
	if e != nil {
		return temperature.Curve{}, e
	}
	profile, e := temperature.SensorSelection(uint16(selector))
	if e != nil {
		return temperature.Curve{}, e
	}
	return componentTemperatureCurves[profile.Gas.Curve], nil
}
func ChangeoverTemperatureCelsius(values map[string]string) (int, error) {
	curve, e := changeoverCurve(values)
	if e != nil {
		return 0, e
	}
	raw, e := strconv.ParseUint(values["Accensione-Cambio.TemperaturaCambio"], 10, 8)
	if e != nil {
		return 0, e
	}
	c, _, e := curve.Convert(byte(raw))
	return int(c), e
}
func ReadChangeoverSetup(doc Document, reads []ReadResult) (ChangeoverSetup, error) {
	var out ChangeoverSetup
	if _, e := ReadSensorSetup(doc, reads); e != nil {
		return out, e
	}
	out.Transition, _ = readCylinderTransition(doc, reads)
	out.Overlap, _ = readChangeoverOverlap(doc, reads)
	out.StartStop, _ = readStartStopSetup(doc, reads)
	out.Emergency, _ = ReadEmergencyStartAllowance(doc, reads)
	values := documentValues(doc)
	out.Monofuel = monofuelMode(values)
	n, e := strconv.ParseUint(values["Accensione-Cambio.GiriPerCambio"], 10, 16)
	if e != nil {
		return out, e
	}
	out.Speed = uint16(n)
	n, e = strconv.ParseUint(values["Accensione-Cambio.RitardoMinimoCambio"], 10, 8)
	if e != nil {
		return out, e
	}
	out.Delay = uint16(n)
	// Preserve existing raw settings even outside the widgets' input bounds;
	// only requested edits are range-checked. Native503a10 mode2 stores zero;
	// its getter5039f8 recognises zero as ordinary start-on-gas.
	rr := restoreReads(reads)
	if reads != nil {
		for q, want := range map[Query][]byte{{16, -1, -1, false}: {byte(out.Speed), byte(out.Speed >> 8)}, {17, -1, -1, false}: {byte(out.Delay)}} {
			r := rr[q]
			if !r.Available || len(r.Data) != len(want) {
				return out, fmt.Errorf("changeover setting is unavailable")
			}
			for i, b := range want {
				if r.Data[i] != b {
					return out, fmt.Errorf("changeover evidence changed")
				}
			}
		}
	}
	curve, e := changeoverCurve(values)
	if e != nil {
		return out, e
	}
	raw, e := strconv.ParseUint(values["Accensione-Cambio.TemperaturaCambio"], 10, 8)
	if e != nil {
		return out, nil
	}
	if reads != nil {
		r := rr[Query{15, -1, -1, false}]
		if !r.Available || len(r.Data) != 1 || r.Data[0] != byte(raw) {
			return out, nil
		}
	}
	c, outside, e := curve.Convert(byte(raw))
	if e != nil || outside || c < -40 || c > 120 {
		return out, nil
	}
	out.Temperature = &ChangeoverTemperature{Raw: uint16(raw), Celsius: int(c)}
	for t := -40; t <= 120; t++ {
		encoded, e := curve.EncodeCelsius(float64(t))
		if e != nil {
			return out, e
		}
		actual, _, e := curve.Convert(encoded)
		if e != nil {
			return out, e
		}
		out.Temperature.Options = append(out.Temperature.Options, GasTemperatureOption{Celsius: t, Raw: encoded, Actual: int(actual)})
	}
	return out, nil
}

// EditChangeoverSetup creates a complete candidate. Live availability, stale
// sensor changes, durable backup and raw verification remain owner-side gates.
func EditChangeoverSetup(data []byte, edit ChangeoverEdit) ([]byte, error) {
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	before, e := ReadChangeoverSetup(doc, nil)
	if e != nil {
		return nil, e
	}
	mono := before.Monofuel
	if edit.Monofuel != nil {
		mono = *edit.Monofuel
	}
	if mono && edit.Speed != before.Speed {
		return nil, fmt.Errorf("Monofuel selection preserves the saved changeover speed")
	}
	if mono && edit.WarmStart != nil {
		return nil, fmt.Errorf("warm start is inactive in Monofuel mode")
	}
	if edit.Speed != before.Speed && edit.Speed != 0 {
		if e = (Changeover{Speed: edit.Speed}).Validate(); e != nil {
			return nil, e
		}
	}
	if edit.Delay != before.Delay && (edit.Speed == 0 || mono || edit.Delay > 250) {
		return nil, fmt.Errorf("choose a petrol-to-gas delay from 0 to 250 seconds while changeover is active")
	}
	values := documentValues(doc)
	changes := map[string]string{"Accensione-Cambio.GiriPerCambio": strconv.Itoa(int(edit.Speed)), "Accensione-Cambio.RitardoMinimoCambio": strconv.Itoa(int(edit.Delay))}
	if mono != before.Monofuel {
		flags, _ := strconv.ParseUint(values["Generale.Flag1"], 10, 16)
		flags ^= monofuelMask
		changes["Generale.Flag1"] = strconv.FormatUint(flags, 10)
	}
	parameters, err := monofuelParameterChanges(doc, edit.MonofuelParameters, mono)
	if err != nil {
		return nil, err
	}
	for key, value := range parameters {
		changes[key] = value
	}
	if edit.EmergencyStarts != nil {
		if before.Emergency == nil {
			return nil, fmt.Errorf("emergency-start allowance is unavailable")
		}
		n := *edit.EmergencyStarts
		if n < 0 || n > 255 {
			return nil, fmt.Errorf("choose an emergency-start allowance from 0 to 255")
		}
		if n != before.Emergency.Allowed {
			changes["Accensione-Cambio.Prt0024"] = strconv.Itoa(n)
		}
	}
	if edit.StartStop != nil {
		if before.StartStop == nil {
			return nil, fmt.Errorf("Start & Stop flags are unavailable")
		}
		if *edit.StartStop != before.StartStop.Enabled {
			flags, _ := strconv.Atoi(values["Generale.Flag3"])
			if *edit.StartStop {
				flags |= 4096
			} else {
				flags &^= 4096
			}
			changes["Generale.Flag3"] = strconv.Itoa(flags)
		}
	}
	if edit.OverlapMilliseconds != nil {
		n := *edit.OverlapMilliseconds
		if before.Overlap == nil {
			return nil, fmt.Errorf("changeover overlap is unavailable")
		}
		if n != before.Overlap.Milliseconds {
			if n < 0 || n > 2000 || n%20 != 0 {
				return nil, fmt.Errorf("choose overlap from 0 to 2 seconds in steps of 0.02")
			}
			changes["Accensione-Cambio.TempoSovrapposizione"] = strconv.Itoa(n / 20)
		}
	}
	if edit.TransitionInjections != nil {
		if before.Transition == nil {
			return nil, fmt.Errorf("cylinder transition is unavailable")
		}
		n := *edit.TransitionInjections
		if n != before.Transition.Injections {
			if n < 0 || n > 15 {
				return nil, fmt.Errorf("choose cylinder transition from 0 to 15 injections")
			}
			changes["Accensione-Cambio.Prt00250"] = "0"
			changes["Accensione-Cambio.Prt00252"] = strconv.Itoa(n)
		}
	}
	if edit.Temperature != nil {
		if before.Temperature == nil {
			return nil, fmt.Errorf("changeover temperature profile is unavailable")
		}
		if *edit.Temperature < -40 || *edit.Temperature > 120 {
			return nil, fmt.Errorf("choose a changeover temperature from −40 to120°C")
		}
		if *edit.Temperature != before.Temperature.Celsius {
			if edit.Speed == 0 || mono {
				return nil, fmt.Errorf("changeover temperature is inactive in start-on-gas mode")
			}
			curve, e := changeoverCurve(values)
			if e != nil {
				return nil, e
			}
			raw, e := curve.EncodeCelsius(float64(*edit.Temperature))
			if e != nil {
				return nil, e
			}
			changes["Accensione-Cambio.TemperaturaCambio"] = strconv.Itoa(int(raw))
		}
	}
	changed := false
	for key, value := range changes {
		if values[key] != value {
			changed = true
		}
	}
	if !changed {
		return finishChangeoverEdit(data, edit)
	}
	changes["Generale.Ufficiale"] = "0"
	for i := range doc {
		for j := range doc[i].Entries {
			entry := &doc[i].Entries[j]
			if value, ok := changes[doc[i].Name+"."+entry.Key]; ok {
				entry.Value = value
				delete(changes, doc[i].Name+"."+entry.Key)
			}
		}
	}
	if len(changes) != 0 {
		return nil, fmt.Errorf("changeover fields are missing")
	}
	result, e := EncodeDocument(doc)
	if e != nil {
		return nil, e
	}
	return finishChangeoverEdit(result, edit)
}

func finishChangeoverEdit(data []byte, edit ChangeoverEdit) ([]byte, error) {
	result, e := EditGasTemperatureChangeover(data, edit.GasTemperatureEnabled, edit.GasTemperatureCelsius)
	if e != nil {
		return nil, e
	}
	if edit.WarmStart != nil {
		return EditWarmStartSetup(result, *edit.WarmStart)
	}
	return result, nil
}
