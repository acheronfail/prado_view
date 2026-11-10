package config

import (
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
