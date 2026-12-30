package config

import (
	"fmt"
	"strconv"

	"github.com/acheronfail/prado_view/internal/temperature"
)

// sensorRawChanges prepares the established, serialized raw-temperature
// dependencies of one sensor change. It is deliberately private: the component
// write orchestration and legacy record158 conflict still prevent live use.
// Bank corrections are never inferred from the legacy nine-point axis writes.
// Engineering-valued components (notably pre-injection temperature) need a
// separate raw re-encoding even when their saved-file value is unchanged.
func sensorRawChanges(values map[string]string, kind string, code byte) (map[string]string, error) {
	return reencodeSensorRawChanges(values, kind, code, false)
}

// Source-mode changes perform the same native conversions even when the
// physical sensor selector stays fixed. Ordinary selector no-ops remain exact.
func reencodeSensorRawChanges(values map[string]string, kind string, code byte, force bool) (map[string]string, error) {
	n, err := strconv.ParseUint(values["Temperatura.TipoSensoreTemperaturaGas"], 10, 16)
	if err != nil {
		return nil, fmt.Errorf("invalid sensor selector")
	}
	old, err := temperature.SensorSelection(uint16(n))
	if err != nil {
		return nil, err
	}
	selector := uint16(n)
	switch kind {
	case "reducer":
		if _, err = temperature.ReducerSensor(code); err != nil {
			return nil, err
		}
		selector = selector&^31 | uint16(code)
	case "gas":
		if _, err = temperature.GasSensor(code); err != nil {
			return nil, err
		}
		selector = selector&^224 | uint16(code)<<5
	default:
		return nil, fmt.Errorf("unknown sensor group")
	}
	changes := map[string]string{}
	if selector == uint16(n) && !force {
		return changes, nil
	}
	next, err := temperature.SensorSelection(selector)
	if err != nil {
		return nil, err
	}
	curves := temperature.LoadCurves()
	type conversion struct {
		key       string
		old, next temperature.Curve
		rounding  string
	}
	var fields []conversion
	add := func(key string, from, to temperature.Sensor, rounding string) {
		fields = append(fields, conversion{key, curves[from.Curve], curves[to.Curve], rounding})
	}
	if kind == "reducer" {
		add("Accensione-Cambio.TemperaturaMotoreCambio", old.Reducer, next.Reducer, "")
		for i := 0; i < 9; i++ {
			add(fmt.Sprintf("Accensione-Cambio.Prt%05d", 180+i), old.Reducer, next.Reducer, "truncate")
		}
	} else {
		for _, key := range []string{"Accensione-Cambio.TemperaturaCambio", "Accensione-Cambio.TemperaturaGasCaldo", "Accensione-Cambio.TemperaturaAutotaratura", "Emulazione.Prt0007"} {
			add(key, old.Gas, next.Gas, "")
		}
		for i := 0; i < 2; i++ {
			add(fmt.Sprintf("Accensione-Cambio.Prt%05d", 120+i), old.Gas, next.Gas, "truncate")
		}
	}
	// Both parents re-encode all four diagnosis values, including the unchanged
	// sensor group. Retain that native quantisation on an actual sensor change.
	for i := 0; i < 4; i++ {
		from, to := old.Gas, next.Gas
		if i >= 2 {
			from, to = old.Reducer, next.Reducer
		}
		add(fmt.Sprintf("Diagnosi.TempDiagnosi%d", i), from, to, "")
	}
	prefix, from, to := "RifMot", old.Reducer, next.Reducer
	if kind == "gas" {
		prefix, from, to = "Rif", old.Gas, next.Gas
	}
	for i := 1; i < 9; i++ {
		add(fmt.Sprintf("Temperatura.%s%d", prefix, i), from, to, "heading")
	}
	for _, f := range fields {
		raw, e := strconv.ParseUint(values[f.key], 10, 8)
		if e != nil {
			return nil, fmt.Errorf("invalid sensor dependency %s", f.key)
		}
		c, _, e := f.old.Celsius(byte(raw))
		if e != nil {
			return nil, e
		}
		switch f.rounding {
		case "truncate":
			c = float64(int(c))
		case "heading":
			c = float64(int(c + 0.5))
		}
		encoded, e := f.next.EncodeCelsius(c)
		if e != nil {
			return nil, e
		}
		value := strconv.Itoa(int(encoded))
		if value != values[f.key] {
			changes[f.key] = value
		}
	}
	// These axis endpoints are native sentinels, not temperatures to convert.
	for i, raw := range map[int]string{0: "0", 9: "255"} {
		key := fmt.Sprintf("Temperatura.%s%d", prefix, i)
		if _, ok := values[key]; !ok {
			return nil, fmt.Errorf("missing sensor dependency %s", key)
		}
		if values[key] != raw {
			changes[key] = raw
		}
	}
	changes["Temperatura.TipoSensoreTemperaturaGas"] = strconv.Itoa(int(selector))
	changes["Generale.Ufficiale"] = "0"
	return changes, nil
}
