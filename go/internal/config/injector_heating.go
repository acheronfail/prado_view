package config

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

type InjectorHeating struct {
	Advanced           *AdvancedHeating       `json:"advanced,omitempty"`
	Enabled            bool                   `json:"enabled"`
	CanEditTemperature bool                   `json:"can_edit_temperature"`
	CanEditPulse       bool                   `json:"can_edit_pulse"`
	TemperatureRaw     *byte                  `json:"temperature_raw,omitempty"`
	TemperatureOptions []GasTemperatureOption `json:"temperature_options,omitempty"`
	CanEdit            bool                   `json:"can_edit"`
	TemperatureCelsius *float64               `json:"temperature_celsius,omitempty"`
	PeakMicroseconds   *uint16                `json:"peak_microseconds,omitempty"`
	PeriodMilliseconds *uint16                `json:"period_milliseconds,omitempty"`
}

// ReadInjectorHeating projects measured legacy settings. Parameter editing is
// separate from the independently verified checkbox; no product-specific bounds
// or extended pre-injection support are inferred from saved defaults.
func ReadInjectorHeating(doc Document, reads []ReadResult) (InjectorHeating, error) {
	var out InjectorHeating
	if _, e := ReadSensorSetup(doc, reads); e != nil {
		return out, e
	}
	v := documentValues(doc)
	f3, e3 := strconv.ParseUint(v["Generale.Flag3"], 10, 16)
	f4, e4 := strconv.ParseUint(v["Generale.Flag4"], 10, 16)
	if e3 != nil || e4 != nil {
		return out, fmt.Errorf("injector-heating flags are incomplete")
	}
	out.Enabled = f3&64 != 0
	out.CanEdit = true
	rr := restoreReads(reads)
	if reads != nil {
		f, c := rr[Query{192, -1, -1, true}], rr[Query{194, -1, -1, true}]
		if !f.Available || len(f.Data) != 4 || binary.LittleEndian.Uint16(f.Data) != uint16(f3) || binary.LittleEndian.Uint16(f.Data[2:]) != uint16(f4) {
			return out, fmt.Errorf("injector-heating flags are unavailable or changed")
		}
		if c.Available && len(c.Data) != 30 {
			return out, fmt.Errorf("injector-heating capability is malformed")
		}
		out.CanEdit = c.Available && c.Data[6]&1 != 0
	}
	// Positive optional vectors must match their complete saved siblings. This
	// prevents an apparently current reading from concealing stale pulse data.
	for _, group := range []struct {
		q            Query
		prefix       string
		count, width int
	}{{Query{231, -1, -1, true}, "Iniezione.Prt0008", 4, 1}, {Query{219, -1, -1, true}, "Iniezione.Prt0007", 6, 2}} {
		r := rr[group.q]
		if reads != nil && !r.Available {
			continue
		}
		words := make([]uint16, group.count)
		valid := true
		for i := range words {
			n, e := strconv.ParseUint(v[group.prefix+strconv.Itoa(i)], 10, 8*group.width)
			if e != nil {
				valid = false
				break
			}
			words[i] = uint16(n)
		}
		if !valid {
			if reads != nil && r.Available {
				return out, fmt.Errorf("injector-heating settings are incomplete")
			}
			continue
		}
		if reads != nil {
			if len(r.Data) != group.count*group.width {
				return out, fmt.Errorf("injector-heating vector is malformed")
			}
			for i, n := range words {
				actual := uint16(r.Data[i])
				if group.width == 2 {
					actual = binary.LittleEndian.Uint16(r.Data[2*i:])
				}
				if actual != n {
					return out, fmt.Errorf("injector-heating settings changed")
				}
			}
		}
		if group.q.Record == 219 {
			peak, period := words[0], words[1]
			out.PeakMicroseconds = &peak
			out.PeriodMilliseconds = &period
		} else {
			curve, e := changeoverCurve(v)
			if e != nil {
				return out, e
			}
			value, outside, e := curve.Celsius(byte(words[0]))
			if e == nil && !outside {
				out.TemperatureCelsius = &value
			}
		}
	}
	if caps := rr[Query{194, -1, -1, true}]; caps.Available && len(caps.Data) == 30 && caps.Data[10]&2 != 0 {
		advanced, err := readAdvancedHeating(doc, reads)
		if err != nil {
			return out, err
		}
		out.Advanced = &advanced
	}
	heatingParameterOptions(&out, doc, reads)
	return out, nil
}

// EditInjectorHeating changes only Flag3 bit6. Native479dbc resets no threshold,
// pulse, period or pre-injection settings; unchanged and inactive values survive.
func EditInjectorHeating(data []byte, enabled bool) ([]byte, error) {
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	before, e := ReadInjectorHeating(doc, nil)
	if e != nil {
		return nil, e
	}
	if before.Enabled == enabled {
		return append([]byte(nil), data...), nil
	}
	values := documentValues(doc)
	flags, _ := strconv.ParseUint(values["Generale.Flag3"], 10, 16)
	flags &^= 64
	if enabled {
		flags |= 64
	}
	changes := map[string]string{"Generale.Flag3": strconv.FormatUint(flags, 10), "Generale.Ufficiale": "0"}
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
		return nil, fmt.Errorf("injector-heating fields are missing")
	}
	return EncodeDocument(doc)
}
