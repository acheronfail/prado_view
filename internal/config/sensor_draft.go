package config

import (
	"encoding/binary"
	"fmt"
	"math"
	"strconv"

	"github.com/acheronfail/prado_view/internal/temperature"
)

type SensorEdit struct {
	Reducer *byte `json:"reducer,omitempty"`
	Gas     *byte `json:"gas,omitempty"`
}

// EditSensors follows AEB's separate reducer and gas handlers in that order.
func EditSensors(data []byte, edit SensorEdit) ([]byte, error) {
	if edit.Reducer == nil && edit.Gas == nil {
		return nil, fmt.Errorf("choose a sensor change")
	}
	result := append([]byte(nil), data...)
	var err error
	if edit.Reducer != nil {
		result, err = EditSensorSetup(result, "reducer", *edit.Reducer)
		if err != nil {
			return nil, err
		}
	}
	if edit.Gas != nil {
		result, err = EditSensorSetup(result, "gas", *edit.Gas)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

// EditSensorSetup stages a complete file-based sensor migration. It performs no
// ECU I/O. A live load must independently compare a fresh backup and plan raw
// component dependencies, even when their engineering-valued file text is equal.
func EditSensorSetup(data []byte, kind string, code byte) ([]byte, error) {
	doc, err := OpenDocument(data)
	if err != nil {
		return nil, err
	}
	if _, err = ReadSensorSetup(doc, nil); err != nil {
		return nil, err
	}
	values := documentValues(doc)
	changes, err := sensorRawChanges(values, kind, code)
	if err != nil {
		return nil, err
	}
	if len(changes) == 0 {
		return append([]byte(nil), data...), nil
	}
	oldN, _ := strconv.ParseUint(values["Temperatura.TipoSensoreTemperaturaGas"], 10, 16)
	newN, _ := strconv.ParseUint(changes["Temperatura.TipoSensoreTemperaturaGas"], 10, 16)
	oldProfile, _ := temperature.SensorSelection(uint16(oldN))
	// This is an explicit saved-file source. It is not a fabricated ECU read:
	// live availability must still be established by the restore owner.
	var fileSources []ReadResult
	preQ, axisQ := Query{241, 11, -1, false}, Query{261, -1, -1, true}
	if kind == "gas" {
		raw := make([]byte, 6)
		for i := range raw {
			key := fmt.Sprintf("Temperatura.RifTempCambio%d", i)
			n, e := strconv.ParseUint(values[key], 10, 8)
			if e != nil {
				return nil, fmt.Errorf("invalid sensor dependency %s", key)
			}
			raw[i] = byte(n)
		}
		fileSources = append(fileSources, ReadResult{Query: axisQ, Available: true, Data: raw})
	} else {
		key := "PRERISCALDAMENTO_ADVANCED.TemperaturaGas11"
		c, e := strconv.ParseFloat(values[key], 64)
		if e != nil || math.IsNaN(c) || math.IsInf(c, 0) {
			return nil, fmt.Errorf("invalid pre-injection temperature")
		}
		// Canonical saved values are already component-rounded; use the native
		// setter bounds and curve when reconstructing their source ADC.
		c = max(0, min(40, c))
		raw, e := componentTemperatureCurves[oldProfile.Reducer.Curve].EncodeCelsius(c)
		if e != nil {
			return nil, e
		}
		fileSources = append(fileSources, ReadResult{Query: preQ, Available: true, Data: []byte{raw, 0}})
	}
	dependencies, err := sensorComponentChanges(uint16(oldN), uint16(newN), fileSources)
	if err != nil {
		return nil, err
	}
	desired := map[Query][]byte{}
	for _, source := range fileSources {
		desired[source.Query] = source.Data
	}
	for _, dependency := range dependencies.Dependencies {
		desired[dependency.Query] = dependency.After
	}
	if kind == "gas" {
		for i, raw := range desired[axisQ] {
			key := fmt.Sprintf("Temperatura.RifTempCambio%d", i)
			if v := strconv.Itoa(int(raw)); v != values[key] {
				changes[key] = v
			}
		}
	} else {
		schema, e := loadComponentSchema()
		if e != nil {
			return nil, e
		}
		value, e := preInjectionTemperatureValue(binary.LittleEndian.Uint16(desired[preQ]), uint16(newN), schema.Formats["PreInj_temperaturaGas"])
		if e != nil {
			return nil, e
		}
		key := "PRERISCALDAMENTO_ADVANCED.TemperaturaGas11"
		if value != values[key] {
			changes[key] = value
		}
	}
	// A complete bank vector is mandatory. These signed file values are retained
	// exactly; never use the legacy nine-point axis as bank-trim data.
	for i := 0; i < 12; i++ {
		key := fmt.Sprintf("Iniezione.CorrSecondaBancata%d", i)
		if _, e := strconv.ParseInt(values[key], 10, 8); e != nil {
			return nil, fmt.Errorf("invalid bank correction %s", key)
		}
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
	if len(changes) != 0 {
		return nil, fmt.Errorf("sensor dependencies are missing from the configuration")
	}
	return EncodeDocument(doc)
}
