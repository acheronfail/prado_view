package config

import (
	"fmt"
	"math"
	"strconv"

	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/temperature"
)

const preInjectionTemperatureKey = "PRERISCALDAMENTO_ADVANCED.TemperaturaGas11"

var preInjectionTemperatureQuery = Query{241, 11, -1, false}

func preInjectionRestoreValue(values map[string]string) ([]byte, error) {
	selector, e := strconv.ParseUint(values["Temperatura.TipoSensoreTemperaturaGas"], 10, 16)
	if e != nil {
		return nil, fmt.Errorf("invalid pre-injection sensor selector")
	}
	profile, e := temperature.SensorSelection(uint16(selector))
	if e != nil {
		return nil, e
	}
	c, e := strconv.ParseFloat(values[preInjectionTemperatureKey], 64)
	if e != nil || math.IsNaN(c) || math.IsInf(c, 0) || c < 0 || c > 40 {
		return nil, fmt.Errorf("pre-injection temperature must be between0 and40°C")
	}
	raw, e := componentTemperatureCurves[profile.Reducer.Curve].EncodeCelsius(c)
	if e != nil {
		return nil, e
	}
	schema, e := loadComponentSchema()
	if e != nil {
		return nil, e
	}
	actual, e := preInjectionTemperatureValue(uint16(raw), uint16(selector), schema.Formats["PreInj_temperaturaGas"])
	if e != nil {
		return nil, e
	}
	stored, e := strconv.ParseFloat(actual, 64)
	if e != nil || stored != c {
		return nil, fmt.Errorf("pre-injection temperature does not match its stored value; use %s°C", actual)
	}
	return []byte{raw, 0}, nil
}

func preInjectionRestoreWrite(before, after map[string]string, reads map[Query]ReadResult) (RestoreWrite, error) {
	q := preInjectionTemperatureQuery
	r := reads[q]
	if !r.Available || len(r.Data) != 2 {
		return RestoreWrite{}, fmt.Errorf("pre-injection temperature is unavailable")
	}
	selector, e := strconv.ParseUint(before["Temperatura.TipoSensoreTemperaturaGas"], 10, 16)
	if e != nil {
		return RestoreWrite{}, e
	}
	schema, e := loadComponentSchema()
	if e != nil {
		return RestoreWrite{}, e
	}
	raw := uint16(r.Data[0]) | uint16(r.Data[1])<<8
	value, e := preInjectionTemperatureValue(raw, uint16(selector), schema.Formats["PreInj_temperaturaGas"])
	if e != nil || comparableValue(preInjectionTemperatureKey, value) != comparableValue(preInjectionTemperatureKey, before[preInjectionTemperatureKey]) {
		return RestoreWrite{}, fmt.Errorf("pre-injection temperature read source changed")
	}
	desired, e := preInjectionRestoreValue(after)
	if e != nil {
		return RestoreWrite{}, e
	}
	return RestoreWrite{ConfigurationWrite: protocol.ConfigurationWrite{Record: q.Record, Row: q.Row, Column: q.Column, Data: desired}, Query: q, Before: append([]byte(nil), r.Data...)}, nil
}
