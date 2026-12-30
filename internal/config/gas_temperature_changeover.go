package config

import (
	"github.com/acheronfail/prado_view/internal/temperature"
	"bytes"
	"encoding/binary"
	"fmt"
	"strconv"
)

const gasTemperatureChangeoverMask uint64 = 2

// gasTemperatureModeRawChanges mirrors the native feature9 parent for the
// ordinary module0 profile. It stages serialized conversions only; live profile,
// fresh dependency reads, review and transport gates are deliberately separate.
// An unchanged checkbox preserves bytes instead of invoking native re-quantisation.
func gasTemperatureModeRawChanges(values map[string]string, enabled bool) (map[string]string, error) {
	flags, e := strconv.ParseUint(values["Generale.Flag2"], 10, 16)
	if e != nil || !ordinaryFlag2(flags&^gasTemperatureChangeoverMask) {
		return nil, fmt.Errorf("gas-temperature changeover profile is not supported")
	}
	if (flags&gasTemperatureChangeoverMask != 0) == enabled {
		return map[string]string{}, nil
	}
	selector, e := strconv.ParseUint(values["Temperatura.TipoSensoreTemperaturaGas"], 10, 16)
	if e != nil {
		return nil, fmt.Errorf("invalid temperature sensor selector")
	}
	changes, e := reencodeSensorRawChanges(values, "reducer", byte(selector&31), true)
	if e != nil {
		return nil, e
	}
	delete(changes, "Temperatura.TipoSensoreTemperaturaGas")
	if enabled {
		flags |= gasTemperatureChangeoverMask
	} else {
		flags &^= gasTemperatureChangeoverMask
	}
	changes["Generale.Flag2"] = strconv.FormatUint(flags, 10)
	return changes, nil
}

type GasTemperatureChangeover struct {
	Enabled     bool                  `json:"enabled"`
	Temperature ChangeoverTemperature `json:"temperature"`
}

// The native feature9 parent quantizes these complete vectors, including sibling
// sensor thresholds. Require positive matching reads before any live family edit.
func gasTemperatureChangeoverEvidence(doc Document, reads []ReadResult) error {
	if _, e := ReadSensorSetup(doc, reads); e != nil {
		return e
	}
	values := documentValues(doc)
	rr := restoreReads(reads)
	if reads != nil {
		flags, clock := rr[Query{3, -1, -1, true}], rr[Query{121, -1, -1, false}]
		selector := rr[Query{134, -1, -1, false}]
		if !selector.Available || len(selector.Data) != 2 {
			return fmt.Errorf("gas-temperature changeover requires a complete sensor selector read")
		}
		f1, _ := strconv.ParseUint(values["Generale.Flag1"], 10, 16)
		f2, _ := strconv.ParseUint(values["Generale.Flag2"], 10, 16)
		if !flags.Available || len(flags.Data) != 4 || uint64(binary.LittleEndian.Uint16(flags.Data))&^uint64(0x1800) != f1&^uint64(0x1800) || uint64(binary.LittleEndian.Uint16(flags.Data[2:])) != f2 || !clock.Available || len(clock.Data) != 2 || binary.LittleEndian.Uint16(clock.Data) != 2560 {
			return fmt.Errorf("gas-temperature changeover requires matching flags and timer reads")
		}
	}
	for _, field := range []struct {
		record uint16
		vector bool
		count  int
		key    func(int) string
	}{
		{117, false, 1, func(int) string { return "Accensione-Cambio.TemperaturaMotoreCambio" }},
		{81, true, 4, func(i int) string { return fmt.Sprintf("Diagnosi.TempDiagnosi%d", i) }},
		{92, true, 10, func(i int) string { return fmt.Sprintf("Temperatura.RifMot%d", i) }},
		{47, true, 9, func(i int) string { return fmt.Sprintf("Accensione-Cambio.Prt%05d", 180+i) }},
	} {
		r := rr[Query{field.record, -1, -1, field.vector}]
		if reads != nil && (!r.Available || len(r.Data) != field.count) {
			return fmt.Errorf("gas-temperature changeover requires complete threshold and axis reads")
		}
		for i := 0; i < field.count; i++ {
			n, e := strconv.ParseUint(values[field.key(i)], 10, 8)
			if e != nil {
				return fmt.Errorf("invalid gas-temperature dependency %s", field.key(i))
			}
			if reads != nil && r.Data[i] != byte(n) {
				return fmt.Errorf("gas-temperature dependency changed")
			}
		}
	}
	return nil
}
func ReadGasTemperatureChangeover(doc Document, reads []ReadResult) (GasTemperatureChangeover, error) {
	if e := gasTemperatureChangeoverEvidence(doc, reads); e != nil {
		return GasTemperatureChangeover{}, e
	}
	values := documentValues(doc)
	flags, _ := strconv.ParseUint(values["Generale.Flag2"], 10, 16)
	selector, _ := strconv.ParseUint(values["Temperatura.TipoSensoreTemperaturaGas"], 10, 16)
	profile, e := temperature.SensorSelection(uint16(selector))
	if e != nil {
		return GasTemperatureChangeover{}, e
	}
	curve := componentTemperatureCurves[profile.Reducer.Curve]
	raw, _ := strconv.ParseUint(values["Accensione-Cambio.TemperaturaMotoreCambio"], 10, 8)
	c, _, e := curve.Celsius(byte(raw))
	if e != nil {
		return GasTemperatureChangeover{}, e
	}
	out := GasTemperatureChangeover{Enabled: flags&gasTemperatureChangeoverMask != 0, Temperature: ChangeoverTemperature{Raw: uint16(raw), Celsius: int(c)}}
	for t := -40; t <= 120; t++ {
		n, e := curve.EncodeCelsius(float64(t))
		if e != nil {
			return out, e
		}
		actual, _, e := curve.Celsius(n)
		if e != nil {
			return out, e
		}
		out.Temperature.Options = append(out.Temperature.Options, GasTemperatureOption{Celsius: t, Raw: n, Actual: int(actual)})
	}
	return out, nil
}
func EditGasTemperatureChangeover(data []byte, enabled *bool, celsius *int) ([]byte, error) {
	if enabled == nil && celsius == nil {
		return bytes.Clone(data), nil
	}
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	before, e := ReadGasTemperatureChangeover(doc, nil)
	if e != nil {
		return nil, e
	}
	want := before.Enabled
	if enabled != nil {
		want = *enabled
	}
	values := documentValues(doc)
	changes, e := gasTemperatureModeRawChanges(values, want)
	if e != nil {
		return nil, e
	}
	if celsius != nil && *celsius != before.Temperature.Celsius {
		if !want || *celsius < -40 || *celsius > 120 {
			return nil, fmt.Errorf("choose an enabled gas-temperature threshold from −40 to 120°C")
		}
		for _, option := range before.Temperature.Options {
			if option.Celsius == *celsius {
				changes["Accensione-Cambio.TemperaturaMotoreCambio"] = strconv.Itoa(int(option.Raw))
				break
			}
		}
	}
	changed := false
	for k, v := range changes {
		if values[k] != v {
			changed = true
			break
		}
	}
	if !changed {
		return bytes.Clone(data), nil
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
		return nil, fmt.Errorf("gas-temperature changeover fields are missing")
	}
	return EncodeDocument(doc)
}
func gasTemperatureChangeoverChanged(a, b map[string]string) bool {
	from, _ := strconv.ParseUint(a["Generale.Flag2"], 10, 16)
	to, _ := strconv.ParseUint(b["Generale.Flag2"], 10, 16)
	return (from^to)&gasTemperatureChangeoverMask != 0
}
func gasTemperatureDependency(key string) bool {
	if key == "Generale.Flag2" || key == "Accensione-Cambio.TemperaturaMotoreCambio" {
		return true
	}
	for i := 0; i < 4; i++ {
		if key == fmt.Sprintf("Diagnosi.TempDiagnosi%d", i) {
			return true
		}
	}
	for i := 0; i < 10; i++ {
		if key == fmt.Sprintf("Temperatura.RifMot%d", i) {
			return true
		}
	}
	for i := 0; i < 9; i++ {
		if key == fmt.Sprintf("Accensione-Cambio.Prt%05d", 180+i) {
			return true
		}
	}
	return false
}
