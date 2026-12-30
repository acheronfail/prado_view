package config

import (
	"bytes"
	"fmt"
	"math"
	"strconv"
)

type HeatingEdit struct {
	Advanced    AdvancedHeatingChanges `json:"advanced,omitempty"`
	Enabled     *bool                  `json:"enabled,omitempty"`
	Temperature *int                   `json:"temperature_celsius,omitempty"`
	Peak        *int                   `json:"peak_microseconds,omitempty"`
	Period      *int                   `json:"period_milliseconds,omitempty"`
}

func heatingParameterOptions(out *InjectorHeating, doc Document, reads []ReadResult) {
	v := documentValues(doc)
	legacy := true
	rr := restoreReads(reads)
	if reads != nil {
		caps := rr[Query{194, -1, -1, true}]
		legacy = caps.Available && len(caps.Data) == 30 && caps.Data[10]&2 == 0
	}
	out.CanEditTemperature = out.CanEdit && out.TemperatureCelsius != nil
	out.CanEditPulse = out.CanEdit && legacy && out.PeakMicroseconds != nil && out.PeriodMilliseconds != nil
	code, e := strconv.ParseUint(v["Iniezione.TipoIniettoreSoftware"], 10, 8)
	out.CanEditPulse = out.CanEditPulse && e == nil && code != 0
	if reads != nil {
		r := rr[Query{148, -1, -1, true}]
		out.CanEditPulse = out.CanEditPulse && r.Available && len(r.Data) == 2 && r.Data[1] == byte(code)
	}
	curve, e := changeoverCurve(v)
	if e != nil {
		return
	}
	raw, e := strconv.ParseUint(v["Iniezione.Prt00080"], 10, 8)
	if e == nil && out.TemperatureCelsius != nil {
		b := byte(raw)
		out.TemperatureRaw = &b
	}
	if !out.CanEditTemperature {
		return
	}
	// Both native application access-level domains are established. PradoView uses
	// the full legacy domain; application roles are not ECU capability flags.
	for t := -20; t <= 50; t++ {
		raw, e := curve.EncodeCelsius(float64(t))
		if e != nil {
			continue
		}
		value, outside, e := curve.Celsius(raw)
		if e == nil && !outside {
			out.TemperatureOptions = append(out.TemperatureOptions, GasTemperatureOption{Celsius: t, Raw: raw, Actual: int(math.Trunc(value))})
		}
	}
}
func EditHeatingSettings(data []byte, edit HeatingEdit) ([]byte, error) {
	if edit.Enabled == nil && edit.Temperature == nil && edit.Peak == nil && edit.Period == nil && len(edit.Advanced) == 0 {
		return nil, fmt.Errorf("choose injector-heating changes")
	}
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	if len(edit.Advanced) > 0 && (edit.Peak != nil || edit.Period != nil) {
		return nil, fmt.Errorf("choose one heating parameter family")
	}
	current, e := ReadInjectorHeating(doc, nil)
	if e != nil {
		return nil, e
	}
	result := bytes.Clone(data)
	if edit.Enabled != nil {
		result, e = EditInjectorHeating(result, *edit.Enabled)
		if e != nil {
			return nil, e
		}
	}
	doc, e = OpenDocument(result)
	if e != nil {
		return nil, e
	}
	v := documentValues(doc)
	changes := map[string]string{}
	if len(edit.Advanced) > 0 {
		changes, e = editAdvancedHeating(doc, edit.Advanced)
		if e != nil {
			return nil, e
		}
	}
	if edit.Temperature != nil {
		if !current.CanEditTemperature {
			return nil, fmt.Errorf("legacy heating temperature is unavailable")
		}
		wanted := *edit.Temperature
		if wanted < -20 || wanted > 50 {
			return nil, fmt.Errorf("choose heating temperature from -20 to 50 °C")
		}
		if wanted != int(math.Trunc(*current.TemperatureCelsius)) {
			curve, e := changeoverCurve(v)
			if e != nil {
				return nil, e
			}
			raw, e := curve.EncodeCelsius(float64(wanted))
			if e != nil {
				return nil, e
			}
			if strconv.Itoa(int(raw)) != v["Iniezione.Prt00080"] {
				changes["Iniezione.Prt00080"] = strconv.Itoa(int(raw))
			}
		}
	}
	for _, f := range []struct {
		requested *int
		key       string
		low, high int
		allowed   bool
	}{{edit.Peak, "Prt00070", 0, 10000, current.CanEditPulse}, {edit.Period, "Prt00071", 21, 25, current.CanEditPulse}} {
		if f.requested == nil {
			continue
		}
		n, err := strconv.Atoi(v["Iniezione."+f.key])
		if err != nil {
			return nil, err
		}
		if *f.requested == n {
			continue
		}
		if !f.allowed {
			return nil, fmt.Errorf("legacy heating pulse settings are unavailable")
		}
		if *f.requested < f.low || *f.requested > f.high {
			return nil, fmt.Errorf("choose heating %s from %d to %d", f.key, f.low, f.high)
		}
		changes["Iniezione."+f.key] = strconv.Itoa(*f.requested)
	}
	if len(changes) == 0 {
		return result, nil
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
		return nil, fmt.Errorf("heating parameters are incomplete")
	}
	return EncodeDocument(doc)
}
func ValidateHeatingTarget(before, target []byte, edit HeatingEdit) error {
	desired, e := EditHeatingSettings(before, edit)
	if e != nil {
		return e
	}
	cmp, e := CompareConfigurations(desired, target)
	if e != nil {
		return e
	}
	if len(cmp.Differences) > 0 {
		return fmt.Errorf("heating target contains unrelated changes")
	}
	return nil
}
func CompareHeatingConfigurations(before, target []byte, reads []ReadResult, edit HeatingEdit) (Comparison, error) {
	if e := ValidateHeatingTarget(before, target, edit); e != nil {
		return Comparison{}, e
	}
	doc, e := OpenDocument(before)
	if e != nil {
		return Comparison{}, e
	}
	s, e := ReadInjectorHeating(doc, reads)
	if e != nil {
		return Comparison{}, e
	}
	if edit.Enabled != nil && !s.CanEdit || edit.Temperature != nil && !s.CanEditTemperature || (edit.Peak != nil || edit.Period != nil) && !s.CanEditPulse {
		return Comparison{}, fmt.Errorf("fresh heating capabilities or parameter data are unavailable")
	}
	if len(edit.Advanced) > 0 {
		advanced, err := readAdvancedHeating(doc, reads)
		if err != nil {
			return Comparison{}, err
		}
		if !advanced.CanEdit {
			return Comparison{}, fmt.Errorf("fresh advanced heating capabilities, limit or data are unavailable")
		}
		if peak, ok := edit.Advanced["peak_microseconds"]; ok && peak > float64(advanced.PeakMaximum) {
			return Comparison{}, fmt.Errorf("heating peak exceeds fresh injector limit")
		}
	}
	return CompareRestoreConfigurations(before, target, reads)
}
func PlanHeatingRestore(before Readback, target []byte, edit HeatingEdit) (RestorePlan, error) {
	if _, e := CompareHeatingConfigurations(before.Data, target, before.Reads, edit); e != nil {
		return RestorePlan{}, e
	}
	return PlanRestore(before, target)
}
