package config

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/acheronfail/prado_view/internal/temperature"
)

// Sensor migrations retain engineering temperatures using the native getter's
// rounding convention. Show those units rather than opaque file keys/ADC bytes.
func describeSensorTemperature(d *Difference, before, after map[string]string) {
	key := d.Section + "." + d.Key
	label, group, rounding := "", "gas", "truncate"
	switch key {
	case "Accensione-Cambio.TemperaturaCambio":
		label = "Changeover temperature"
	case "Accensione-Cambio.TemperaturaMotoreCambio":
		label = "Engine-temperature changeover"
		group = "reducer"
	case "Accensione-Cambio.TemperaturaGasCaldo":
		label = "Warm-start temperature"
	case "Accensione-Cambio.TemperaturaAutotaratura":
		label = "Automatic-calibration temperature"
	case "Emulazione.Prt0007":
		label = "Emulation temperature"
	}
	if d.Section == "Diagnosi" && strings.HasPrefix(d.Key, "TempDiagnosi") {
		i, e := strconv.Atoi(strings.TrimPrefix(d.Key, "TempDiagnosi"))
		if e == nil && i >= 0 && i < 4 {
			label = fmt.Sprintf("Diagnosis temperature · %d", i+1)
			if i == 1 {
				label = "High gas temperature diagnosis"
			}
			if i == 2 {
				label = "Petrol fallback · low gas temperature"
			}
			if i >= 2 {
				group = "reducer"
			}
		}
	}
	if d.Section == "Temperatura" {
		for _, axis := range []struct{ prefix, title, group string }{{"RifMot", "Gas temperature axis", "reducer"}, {"Rif", "Reducer temperature axis", "gas"}, {"RifTempCambio", "Changeover delay", "gas"}} {
			if !strings.HasPrefix(d.Key, axis.prefix) {
				continue
			}
			i, e := strconv.Atoi(strings.TrimPrefix(d.Key, axis.prefix))
			if e != nil {
				continue
			}
			if axis.prefix == "RifTempCambio" {
				if i < 0 || i > 5 {
					continue
				}
				rounding = "signed"
			} else {
				if i < 1 || i > 8 {
					continue
				}
				rounding = "heading"
			}
			point := i + 1
			if axis.prefix != "RifTempCambio" {
				point = 9 - i
			}
			label = fmt.Sprintf("%s · point %d", axis.title, point)
			group = axis.group
			break
		}
	}
	if d.Section == "Accensione-Cambio" && strings.HasPrefix(d.Key, "Prt") {
		i, e := strconv.Atoi(strings.TrimPrefix(d.Key, "Prt"))
		if e == nil {
			if i >= 180 && i <= 188 {
				label = fmt.Sprintf("Starting temperature · point %d", i-179)
				group = "reducer"
			}
			if i >= 120 && i <= 121 {
				label = fmt.Sprintf("Changeover reference · %d", i-119)
			}
		}
	}
	if label == "" {
		return
	}
	describe := func(values map[string]string) (string, error) {
		selector, e := strconv.ParseUint(values["Temperatura.TipoSensoreTemperaturaGas"], 10, 16)
		if e != nil {
			return "", e
		}
		profile, e := temperature.SensorSelection(uint16(selector))
		if e != nil {
			return "", e
		}
		raw, e := strconv.ParseUint(values[key], 10, 8)
		if e != nil {
			return "", e
		}
		sensor := profile.Gas
		if group == "reducer" {
			sensor = profile.Reducer
		}
		c, _, e := componentTemperatureCurves[sensor.Curve].Celsius(byte(raw))
		if e != nil {
			return "", e
		}
		n := int(c)
		if rounding == "heading" {
			n = int(c + 0.5)
		}
		if rounding == "signed" {
			n = int(c + 0.5)
			if n <= 0 {
				n = int(c - 0.5)
			}
		}
		return fmt.Sprintf("%d °C", n), nil
	}
	a, ea := describe(before)
	b, eb := describe(after)
	if ea != nil || eb != nil {
		return
	}
	d.Label = label
	d.Before = a
	d.After = b
	if a == b {
		d.Detail = "Re-encoded for the selected sensor."
		d.Dependent = true
	}
}
