package config

import (
	"fmt"
	"strconv"
)

// sensorRestoreChange checks compatibility before selector134 can enter a plan.
// The canonical full-file path uses the signed twelve-byte bank vector and
// never invokes the legacy UI handler's unsigned nine-point record158 writes.
func sensorRestoreChange(before, after Document, reads []ReadResult) (bool, error) {
	av, bv := documentValues(before), documentValues(after)
	if av["Temperatura.TipoSensoreTemperaturaGas"] == bv["Temperatura.TipoSensoreTemperaturaGas"] {
		return false, nil
	}
	if _, e := ReadSensorSetup(before, reads); e != nil {
		return false, e
	}
	if _, e := ReadSensorSetup(after, nil); e != nil {
		return false, e
	}
	for _, values := range []map[string]string{av, bv} {
		for i := 0; i < 12; i++ {
			if _, e := signedBankCorrection(values, i); e != nil {
				return false, e
			}
		}
	}
	if reads != nil {
		rr := restoreReads(reads)
		sensor := rr[Query{134, -1, -1, false}]
		bank := rr[Query{158, -1, -1, true}]
		if !sensor.Available || len(sensor.Data) != 2 || !bank.Available || len(bank.Data) != 12 {
			return false, fmt.Errorf("sensor loading requires fresh selector and complete bank corrections")
		}
		// A successful or unsupported reply must exist; a missing query is not
		// permission to skip an engineering-valued component's raw dependency.
		component, ok := rr[preInjectionTemperatureQuery]
		if !ok || component.Available && len(component.Data) != 2 {
			return false, fmt.Errorf("pre-injection temperature availability is unresolved")
		}
		if component.Available && reducerSensorChanged(av, bv) {
			if _, e := preInjectionRestoreWrite(av, bv, rr); e != nil {
				return false, e
			}
		}
		if axis := rr[Query{261, -1, -1, true}]; axis.Available {
			return false, fmt.Errorf("sensor loading cannot address the extended changeover-delay axis on legacy0")
		}
	}
	return true, nil
}

func reducerSensorChanged(before, after map[string]string) bool {
	a, ea := strconv.ParseUint(before["Temperatura.TipoSensoreTemperaturaGas"], 10, 16)
	b, eb := strconv.ParseUint(after["Temperatura.TipoSensoreTemperaturaGas"], 10, 16)
	return ea == nil && eb == nil && a&31 != b&31
}

func signedBankCorrection(values map[string]string, index int) (int64, error) {
	key := fmt.Sprintf("Iniezione.CorrSecondaBancata%d", index)
	n, e := strconv.ParseInt(values[key], 10, 8)
	if e != nil {
		return 0, fmt.Errorf("invalid bank correction %s", key)
	}
	return n, nil
}
