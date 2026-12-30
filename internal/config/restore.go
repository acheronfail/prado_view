package config

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/acheronfail/prado_view/internal/protocol"
)

//go:embed restore_model2568d.json
var restoreSchemaData []byte

type restoreLayout struct {
	Query
	Width int `json:"width"`
	Count int `json:"count"`
}
type restoreModel struct {
	SHA            string          `json:"exe_sha256"`
	Identification string          `json:"identification"`
	Timebase       uint16          `json:"timebase"`
	Layouts        []restoreLayout `json:"layouts"`
	Fields         map[string]nativeField
	ByQuery        map[Query]restoreLayout
	Optional       map[string]nativeSource
}

var restoreModelData = sync.OnceValues(func() (*restoreModel, error) {
	var model restoreModel
	if e := json.Unmarshal(restoreSchemaData, &model); e != nil {
		return nil, e
	}
	var native nativeSchema
	if e := json.Unmarshal(nativeSchemaJSON, &native); e != nil {
		return nil, e
	}
	if model.Identification != native.Identification || model.Timebase != native.Timebase || model.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" {
		return nil, fmt.Errorf("restore schema profile mismatch")
	}
	model.Fields = map[string]nativeField{}
	model.ByQuery = map[Query]restoreLayout{}
	for _, l := range model.Layouts {
		if _, exists := model.ByQuery[l.Query]; exists || (l.Width != 1 && l.Width != 2) || l.Count < 1 || l.Count*l.Width > 253 {
			return nil, fmt.Errorf("invalid native restore layout")
		}
		model.ByQuery[l.Query] = l
	}
	for _, f := range native.Fields {
		model.Fields[f.Section+"."+f.Key] = f
	}
	model.Optional = map[string]nativeSource{}
	components, e := loadComponentSchema()
	if e != nil {
		return nil, e
	}
	for _, p := range components.Profiles {
		for _, f := range p.Fields {
			model.Optional[f.Section+"."+f.Key] = f.Source
		}
	}
	return &model, nil
})

type RestoreWrite struct {
	protocol.ConfigurationWrite
	Query  Query
	Before []byte
}
type RestorePlan struct {
	Writes     []RestoreWrite
	Comparison Comparison
}

// ValidateRestoreWrite validates recording evidence against the recovered
// native layouts, rather than accepting arbitrary addresses from a recording.
func ValidateRestoreWrite(w protocol.ConfigurationWrite) error {
	if _, e := protocol.ConfigurationWriteBody(w); e != nil {
		return e
	}
	m, e := restoreModelData()
	if e != nil {
		return e
	}
	q := Query{w.Record, w.Row, w.Column, w.Vector}
	if w.Record == 30 && w.Row == -1 && w.Column == -1 && !w.Vector && len(w.Data) == 2 {
		return nil
	}
	if w.Record == 241 && (w.Row == 0 || w.Row == 1 || w.Row == 3 || w.Row == 4 || w.Row == 11) && w.Column == -1 && !w.Vector && len(w.Data) == 2 {
		return nil
	}
	// AEB writes the software then hardware injector IDs as indexed bytes,
	// although the file exporter reads the pair as one vector.
	if w.Record == 148 && !w.Vector && w.Column == -1 && (w.Row == 0 || w.Row == 1) && len(w.Data) == 1 {
		return nil
	}
	if l, ok := m.ByQuery[q]; ok && len(w.Data) == l.Count*l.Width {
		return nil
	}
	if w.Record == 27 && w.Row >= 0 && w.Row < 48 && w.Column == -1 && !w.Vector && len(w.Data) == 1 {
		return nil
	}
	if w.Record == 53 && w.Row == -1 && w.Column == -1 && w.Vector && len(w.Data) == 30 {
		return nil
	}
	return fmt.Errorf("configuration write is outside the recovered layouts")
}

func restoreReads(reads []ReadResult) map[Query]ReadResult {
	result := map[Query]ReadResult{}
	for _, r := range reads {
		result[r.Query] = r
	}
	return result
}

// RestoreDate reproduces native Date(5a89cc) -> integer(ad711c) -> scalar30.
// The caller supplies local calendar time; no saved file supplies this value.
func RestoreDate(at time.Time) ([]byte, error) {
	y, m, d := at.Date()
	days := time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix()/86400 - time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).Unix()/86400
	if days < 0 || days > 65535 {
		return nil, fmt.Errorf("programming date is outside the ECU range")
	}
	return []byte{byte(days), byte(days >> 8)}, nil
}
func optionalUnavailable(source nativeSource, reads map[Query]ReadResult) bool {
	// This loader/exporter is exclusively legacy0: extended modules cannot be
	// addressed even if a newer AEB file retains their host-side defaults.
	if source.Record >= 255 {
		return true
	}
	r, ok := reads[source.Query]
	return ok && !r.Available
}

func nativeUnavailable(f nativeField, reads map[Query]ReadResult) bool {
	if len(f.Sources) == 0 {
		return false
	}
	for _, s := range f.Sources {
		if s.Record >= 255 {
			continue
		}
		r, ok := reads[s.Query]
		if !ok || r.Available {
			return false
		}
	}
	return true
}
func restorableSource(f nativeField, m *restoreModel, reads map[Query]ReadResult, offline bool) (nativeSource, bool) {
	for i := len(f.Sources) - 1; i >= 0; i-- {
		s := f.Sources[i]
		if s.Query == (Query{148, -1, -1, true}) && s.Element == 1 && s.Width == 1 && s.Count == 2 {
			if offline {
				return s, true
			}
			r := reads[s.Query]
			if r.Available && len(r.Data) == 2 {
				return s, true
			}
			continue
		}
		l, ok := m.ByQuery[s.Query]
		if !ok || s.Width != l.Width || s.Count != l.Count || s.Element < 0 || s.Element >= l.Count {
			continue
		}
		if offline {
			return s, true
		}
		if r, ok := reads[s.Query]; ok && r.Available && len(r.Data) == l.Width*l.Count {
			return s, true
		}
	}
	return nativeSource{}, false
}
func restoreInteger(f nativeField, s nativeSource, value string) (int64, error) {
	n, e := strconv.ParseInt(value, 10, 32)
	if e != nil {
		return 0, fmt.Errorf("invalid stored value for %s.%s", f.Section, f.Key)
	}
	low, high := int64(0), int64(1<<(s.Width*8))-1
	if s.Signed {
		low = -(1 << (s.Width*8 - 1))
		high = (1 << (s.Width*8 - 1)) - 1
	}
	if f.Boolean {
		low = 0
		high = 1
	}
	if n < low || n > high {
		return 0, fmt.Errorf("stored value outside range for %s.%s", f.Section, f.Key)
	}
	return n, nil
}
func latinDescription(value string) ([]byte, error) {
	// The native record has a two-byte header and a 28-byte terminated string.
	b := []byte(value)
	for _, c := range b {
		if c < 32 || c == 127 {
			return nil, fmt.Errorf("invalid saved vehicle name")
		}
	}
	if len(b) > 27 {
		return nil, fmt.Errorf("vehicle name exceeds 27 bytes")
	}
	return b, nil
}
func noteBytes(value string) ([]byte, error) {
	if len(value) > 64 {
		return nil, fmt.Errorf("configuration notes exceed 64 packed characters")
	}
	for len(value) < 64 {
		value += " "
	}
	for _, b := range []byte(value) {
		if b < 32 || b > 95 {
			return nil, fmt.Errorf("invalid packed configuration notes")
		}
	}
	result := make([]byte, 48)
	for i := 0; i < 16; i++ {
		a, b, c, d := value[i*4]-32, value[i*4+1]-32, value[i*4+2]-32, value[i*4+3]-32
		result[i*3] = b | (a&3)<<6
		result[i*3+1] = c | ((a>>2)&3)<<6
		result[i*3+2] = d | ((a>>4)&3)<<6
	}
	return result, nil
}

// CompareRestoreConfigurations extends the file comparison with the recovered
// native write layouts. A live comparison uses actual query availability;
// known fields rejected by this ECU remain visible as unavailable. Unknown
// fields and available settings without a write path still block ALL writes.
func CompareRestoreConfigurations(before, target []byte, reads []ReadResult) (Comparison, error) {
	return compareRestoreConfigurations(before, target, reads, false)
}
func compareRestoreConfigurations(before, target []byte, reads []ReadResult, strategy bool) (Comparison, error) {
	cmp, e := CompareConfigurations(before, target)
	if e != nil {
		return cmp, e
	}
	m, e := restoreModelData()
	if e != nil {
		return cmp, e
	}
	a, _ := OpenDocument(before)
	b, _ := OpenDocument(target)
	av, bv := documentValues(a), documentValues(b)
	strategy = strategy || strategyFileRestorePair(a, b, reads, av, bv)
	if policyError := CheckConfigurationEditing(a); !strategy && policyError != nil && len(cmp.Differences) > 0 {
		cmp.CanRestore = false
		cmp.Blocked = len(cmp.Differences)
		cmp.Reason = policyError.Error()
		for i := range cmp.Differences {
			cmp.Differences[i].Supported = false
		}
		return cmp, nil
	}

	rr := restoreReads(reads)
	offline := reads == nil
	cmp.Blocked = 0
	cmp.Unavailable = 0
	cmp.CanRestore = false
	cmp.Reason = ""
	correctionMapBefore, correctionMapBeforeError := readCorrectionMap(a, reads, false)
	correctionMapAfter, correctionMapAfterError := readCorrectionMap(b, nil, false)
	_, factorBeforeError := ReadMapFactor(a, reads)
	_, factorAfterError := ReadMapFactor(b, nil)
	axisBeforeError, axisAfterError := mapAxisEvidence(a, reads), mapAxisEvidence(b, nil)
	manualBefore, manualBeforeError := ReadManualCorrections(a, reads)
	manualAfter, manualAfterError := ReadManualCorrections(b, nil)
	calibrationBefore, calibrationBeforeError := ReadCalibrationSettings(a, reads)
	calibrationAfter, calibrationAfterError := ReadCalibrationSettings(b, nil)
	filterBefore, filterBeforeError := ReadInjectionFilter(a, reads)
	filterAfter, filterAfterError := ReadInjectionFilter(b, nil)
	mapGrid, mapError := ReadCalibrationMap(b, nil)
	engineBefore, eb := ReadEngineSetup(a, nil)
	engineAfter, ea := ReadEngineSetup(b, nil)
	pressureBefore, pb := ReadPressureSetup(a, nil)
	pressureAfter, pa := ReadPressureSetup(b, nil)
	temperatureBefore, tb := ReadTemperatureSetup(a, nil)
	temperatureAfter, ta := ReadTemperatureSetup(b, nil)
	correctionCurves := ReadCorrectionCurves(b, nil)
	sensorChange, sensorError := sensorRestoreChange(a, b, reads)
	gasModeChange := gasTemperatureChangeoverChanged(av, bv)
	gasFamilyChange := gasModeChange || av["Accensione-Cambio.TemperaturaMotoreCambio"] != bv["Accensione-Cambio.TemperaturaMotoreCambio"]
	var gasFamilyError error
	if gasFamilyChange {
		gasFamilyError = gasTemperatureChangeoverEvidence(a, reads)
		if gasFamilyError == nil {
			gasFamilyError = gasTemperatureChangeoverEvidence(b, nil)
		}
	}

	if sensorChange && sensorError == nil && !offline && reducerSensorChanged(av, bv) && rr[preInjectionTemperatureQuery].Available && comparableValue(preInjectionTemperatureKey, av[preInjectionTemperatureKey]) == comparableValue(preInjectionTemperatureKey, bv[preInjectionTemperatureKey]) {
		dependency, err := preInjectionRestoreWrite(av, bv, rr)
		if err == nil && !bytes.Equal(dependency.Before, dependency.Data) {
			cmp.Differences = append(cmp.Differences, Difference{Section: "PRERISCALDAMENTO_ADVANCED", Key: "TemperaturaGas11", Before: av[preInjectionTemperatureKey] + " °C", After: bv[preInjectionTemperatureKey] + " °C", Detail: "Re-encoded for the selected sensor.", Dependent: true})
		}
	}
	changes := 0
	for i := range cmp.Differences {
		d := &cmp.Differences[i]
		key := d.Section + "." + d.Key
		// Never skip a missing starting record and apply only the remaining
		// differences of a requested mode/parameter transaction.
		startingRequired := gasFamilyChange && gasTemperatureDependency(key) || key == "Generale.Flag1" && monofuelMode(av) != monofuelMode(bv)
		if monofuelMode(av) || monofuelMode(bv) {
			for _, f := range monofuelFields {
				startingRequired = startingRequired || key == monofuelKey(f)
			}
		}
		if key == "Generale.Flag2" {
			from, _ := strconv.ParseUint(av[key], 10, 16)
			to, _ := strconv.ParseUint(bv[key], 10, 16)
			startingRequired = startingRequired || (from^to)&partialPetrolDisabledMask != 0
		}
		if key == "Generale.Flag3" {
			from, _ := strconv.ParseUint(av[key], 10, 16)
			to, _ := strconv.ParseUint(bv[key], 10, 16)
			startingRequired = startingRequired || (from^to)&minimumGasFallbackMask != 0
		}
		d.Supported = false
		if key == "Accensione-Cambio.NumeroCilindri" && eb == nil && ea == nil {
			d.Label = "RPM input / signal"
			describe := func(s EngineSetup) string {
				labels := map[string]string{"single_coil": "Single coil", "dual_coil": "Dual coil", "tachometer": "Tachometer", "tachometer_4": "4-cylinder tachometer"}
				strength := "Standard"
				if s.Weak {
					strength = "Weak"
				}
				return labels[s.RPMInput] + " · " + strength
			}
			d.Before = describe(engineBefore)
			d.After = describe(engineAfter)
		}
		for _, curve := range correctionCurves {
			if curve.Kind == "rail_pressure" {
				for _, point := range curve.Points {
					if d.Section == "Accensione-Cambio" && d.Key == "Prt0019"+strconv.Itoa(point.Index) {
						d.Label = "Low rail pressure · " + point.Label
						if n, e := strconv.Atoi(av[key]); e == nil {
							d.Before = fmt.Sprintf("%.3f bar", float64(n)/1000)
						}
						if n, e := strconv.Atoi(bv[key]); e == nil {
							d.After = fmt.Sprintf("%.3f bar", float64(n)/1000)
						}
					}
				}
				continue
			}
			if curve.Kind == "gas_pressure" {
				continue
			}
			prefix, axisPrefix := "CoeffMot", "RifMot"
			if curve.Kind == "reducer_temperature" {
				prefix, axisPrefix = "Coeff", "Rif"
			}
			for _, point := range curve.Points {
				if point.X != nil && d.Section == "Temperatura" && d.Key == axisPrefix+strconv.Itoa(point.Index) {
					describeSensorTemperature(d, av, bv)
				}
				if d.Section == "Temperatura" && d.Key == prefix+strconv.Itoa(point.Index) {
					d.Label = curve.Title + " correction · " + point.Label
					if n, e := strconv.Atoi(d.Before); e == nil {
						d.Before = fmt.Sprintf("%d %%", n-100)
					}
					if n, e := strconv.Atoi(d.After); e == nil {
						d.After = fmt.Sprintf("%d %%", n-100)
					}
				}
			}
		}
		if tb == nil && ta == nil && d.Section == "Diagnosi" {
			describe := func(s *GasTemperatureLimit) string {
				if !s.Enabled {
					return "Off"
				}
				return fmt.Sprintf("%d °C", s.Celsius)
			}
			if d.Key == "TempDiagnosi2" && temperatureBefore.Low != nil && temperatureAfter.Low != nil {
				d.Label = "Petrol fallback · low gas temperature"
				d.Before = describe(temperatureBefore.Low)
				d.After = describe(temperatureAfter.Low)
			}
			if d.Key == "TempDiagnosi1" && temperatureBefore.High != nil && temperatureAfter.High != nil {
				d.Label = "High gas temperature diagnosis"
				d.Before = describe(temperatureBefore.High)
				d.After = describe(temperatureAfter.High)
			}
		}
		if d.Section == "PressioneDifferenziale" && pb == nil && pa == nil {
			for j := 0; j < 15; j++ {
				if d.Key == fmt.Sprintf("RifPressDiff%d", j) {
					d.Label = fmt.Sprintf("Pressure axis · point %d", j+1)
					if j == 0 {
						d.Label = "Low gas pressure"
					}
					if j == 11 {
						d.Label = "Working pressure"
					}
					d.Before = fmt.Sprintf("%.3f bar", float64(pressureBefore.Axis[j])/1000)
					d.After = fmt.Sprintf("%.3f bar", float64(pressureAfter.Axis[j])/1000)
				}
				if d.Key == fmt.Sprintf("CoeffPressDiff%d", j) {
					d.Label = fmt.Sprintf("Pressure correction · %.3f bar", float64(pressureAfter.Axis[j])/1000)
					d.Before = fmt.Sprintf("%.2f %%", float64(pressureBefore.Corrections[j])/100)
					d.After = fmt.Sprintf("%.2f %%", float64(pressureAfter.Corrections[j])/100)
				}
			}
		}
		if d.Section == "Iniezione" {
			for point := 0; point < 12; point++ {
				if d.Key == fmt.Sprintf("CorrSecondaBancata%d", point) {
					d.Label = fmt.Sprintf("Bank 2 correction · point %d", point+1)
					if n, e := strconv.Atoi(av[key]); e == nil {
						d.Before = fmt.Sprintf("%+d", n)
					}
					if n, e := strconv.Atoi(bv[key]); e == nil {
						d.After = fmt.Sprintf("%+d", n)
					}
				}
			}
		}
		if d.Section == "Sez0001" {
			var row, col int
			if n, _ := fmt.Sscanf(d.Key, "Prt%05d_%d", &row, &col); n == 2 && row >= 0 && row < 2 && col >= 0 && col < 8 {
				kind := "output"
				if row == 1 {
					kind = "group mask"
				}
				d.Label = fmt.Sprintf("Injector sequence · %s %d", kind, col+1)
			}
		}
		if d.Section == "Diagnosi" {
			var group, row int
			isMask := false
			if n, _ := fmt.Sscanf(d.Key, "Abilitazione%d", &group); n == 1 {
				d.Label = fmt.Sprintf("Fault detection · group%d", group+1)
				isMask = true
			}
			if n, _ := fmt.Sscanf(d.Key, "Azione%d_%d", &row, &group); n == 2 {
				d.Label = fmt.Sprintf("Fault response · row%d, group%d", row+1, group+1)
				isMask = true
			}
			if isMask {
				if v, e := strconv.ParseUint(d.Before, 10, 8); e == nil {
					d.Before = fmt.Sprintf("0b%08b", v)
				}
				if v, e := strconv.ParseUint(d.After, 10, 8); e == nil {
					d.After = fmt.Sprintf("0b%08b", v)
				}
			}
		}

		if key == "Generale.Ufficiale" {
			d.Label = "Manufacturer configuration"
			if d.Before == "1" {
				d.Before = "Yes"
			} else if d.Before == "0" {
				d.Before = "No"
			}
			if d.After == "1" {
				d.After = "Yes"
			} else if d.After == "0" {
				d.After = "No"
			}
		}
		if d.Section == "MappaCoefficientiK" {
			var row, column int
			if n, _ := fmt.Sscanf(d.Key, "MappaK%d_%d", &row, &column); n == 2 {
				if mapError == nil && row >= 0 && row < len(mapGrid.PetrolMS) && column >= 0 && column < len(mapGrid.RPM) {
					d.Label = fmt.Sprintf("K · %d rpm · %.2f ms", mapGrid.RPM[column], mapGrid.PetrolMS[row])
				} else if row == 12 && column >= 0 && column < 12 {
					d.Label = fmt.Sprintf("K · stored row 13 · column %d", column+1)
				}
			}
		}
		if sensorChange && sensorError == nil || gasModeChange && gasFamilyError == nil {
			describeSensorTemperature(d, av, bv)
		}
		if s, ok := m.Optional[key]; ok && !offline && optionalUnavailable(s, rr) {
			d.Unavailable = true
			cmp.Unavailable++
			continue
		}
		if f, ok := m.Fields[key]; ok {
			if !offline && nativeUnavailable(f, rr) && !startingRequired && !correctionMapKey(key) && !injectionFilterKey(key) && !calibrationSettingKey(key) && !manualCorrectionKey(key) && !mapAxisKey(key) && key != "Sez0005.Prt0002" {
				d.Unavailable = true
				cmp.Unavailable++
				continue
			}
			s, ok := restorableSource(f, m, rr, offline)
			if ok {
				_, e = restoreInteger(f, s, bv[key])
				d.Supported = e == nil
			}
		}
		// Changing capability/temperature profiles would invalidate the read schema
		// used to verify this release. These are compatibility gates, not defaults.
		switch key {
		case "Accensione-Cambio.Prt00252":
			d.Label = "Injections between cylinders"
			describe := func(value string) string {
				if n, e := strconv.Atoi(value); e == nil {
					if n == 1 {
						return "1 injection"
					}
					return fmt.Sprintf("%d injections", n)
				}
				return value
			}
			d.Before = describe(av[key])
			d.After = describe(bv[key])
		case "Accensione-Cambio.TempoSovrapposizione":
			d.Label = "Petrol/gas overlap"
			describe := func(value string) string {
				if n, e := strconv.Atoi(value); e == nil {
					return fmt.Sprintf("%.2f s", float64(n)/50)
				}
				return value
			}
			d.Before = describe(av[key])
			d.After = describe(bv[key])
		case "Accensione-Cambio.Prt00250":
			d.Label = "Changeover transition control"
			if bv[key] == "0" && av["Accensione-Cambio.Prt00252"] != bv["Accensione-Cambio.Prt00252"] {
				d.Detail = "AEB clears this control when the injection count changes."
			}
		case "Accensione-Cambio.Prt0024":
			d.Label = "Emergency starts allowed"
		case "Emulazione.SmagrimentoRientroCutoff":
			d.Label = "Cut-off return correction"
			if n, e := strconv.Atoi(av[key]); e == nil {
				d.Before = fmt.Sprintf("%d %%", n-100)
			}
			if n, e := strconv.Atoi(bv[key]); e == nil {
				d.After = fmt.Sprintf("%d %%", n-100)
			}
		case "Emulazione.NumeroIniettateSmagrimento":
			d.Label = "Cut-off correction injections"
			describe := func(value string) string {
				if n, e := strconv.Atoi(value); e == nil {
					if n == 1 {
						return "1 injection"
					}
					return fmt.Sprintf("%d injections", n)
				}
				return value
			}
			d.Before = describe(av[key])
			d.After = describe(bv[key])
		case "MappaCoefficientiK.SmagrimentoExtra":
			d.Label = "Mazda leaning"
		case "Sez0003.Prt0003":
			d.Label = "Acceleration response"
			if n, e := strconv.Atoi(av[key]); e == nil {
				d.Before = fmt.Sprintf("%+d", n)
			}
			if n, e := strconv.Atoi(bv[key]); e == nil {
				d.After = fmt.Sprintf("%+d", n)
			}

		case "Emulazione.Prt0012":
			d.Label = "Petrol after cut-off"
			describe := func(value string) string {
				n, e := strconv.Atoi(value)
				if e != nil {
					return value
				}
				if n == 0 {
					return "Off"
				}
				if n == 1 {
					return "1 injection"
				}
				return fmt.Sprintf("%d injections", n)
			}
			d.Before = describe(av[key])
			d.After = describe(bv[key])
		case "Emulazione.SmagrimentoMin":
			d.Label = "Idle-entry leaning"
			describe := func(value string) string {
				n, e := strconv.Atoi(value)
				if e != nil {
					return value
				}
				if n == 0 {
					return "Off"
				}
				return fmt.Sprintf("%d %%", n)
			}
			d.Before = describe(av[key])
			d.After = describe(bv[key])
		case "Iniezione.TempiExtraIniettate1", "Iniezione.TempoMaxExtraInjBenz":
			if key == "Iniezione.TempiExtraIniettate1" {
				d.Label = "Gas extra-injection time"
			} else {
				d.Label = "Extra-injection recognition"
			}
			describe := func(value string) string {
				if n, e := strconv.ParseUint(value, 10, 16); e == nil {
					return fmt.Sprintf("%.2f ms", extraMilliseconds(uint16(n)))
				}
				return value
			}
			d.Before = describe(av[key])
			d.After = describe(bv[key])
			if d.Before == d.After {
				d.Detail = "Stored timing changes from " + av[key] + " to " + bv[key] + " ticks."
			}
		case "SensoreDiLivello.TipoSensore", "SensoreDiLivello.RifSensore0", "SensoreDiLivello.RifSensore1", "SensoreDiLivello.RifSensore2", "SensoreDiLivello.RifSensore3":
			current, ce := ReadLevelSensor(a, reads)
			desired, de := ReadLevelSensor(b, nil)
			// Native complete-file loads already preserve other level profiles as
			// raw36/37 data. Apply editor gates to the installed supported choices;
			// do not reinterpret unknown bulk values as a known sensor/reset.
			fromCode, fromError := strconv.ParseUint(av["SensoreDiLivello.TipoSensore"], 10, 8)
			toCode, toError := strconv.ParseUint(bv["SensoreDiLivello.TipoSensore"], 10, 8)
			_, fromKnown := levelSensorOption(byte(fromCode))
			_, toKnown := levelSensorOption(byte(toCode))
			fromKnown = fromKnown && fromError == nil
			toKnown = toKnown && toError == nil
			if fromKnown && toKnown {
				d.Supported = d.Supported && ce == nil && de == nil && current.CanEdit && desired.CanEdit
			}
			if toError == nil && toCode == 7 && reads != nil {
				caps := restoreReads(reads)[Query{194, -1, -1, true}]
				d.Supported = d.Supported && caps.Available && len(caps.Data) == 30 && caps.Data[8]&4 != 0
			}
			if key == "SensoreDiLivello.TipoSensore" {
				d.Label = "Gas-level sensor"
				if ce == nil && de == nil {
					d.Before = current.Name
					d.After = desired.Name
				}
				if !fromKnown && fromError == nil {
					d.Before = fmt.Sprintf("Sensor type %d", fromCode)
				}
				if !toKnown && toError == nil {
					d.After = fmt.Sprintf("Sensor type %d", toCode)
				}
			} else {
				index := int(key[len(key)-1] - '0')
				d.Label = "Level: " + []string{"Reserve", "1/4", "2/4", "3/4"}[index]
				if ce == nil && de == nil {
					d.Before = strconv.Itoa(current.Thresholds[index])
					d.After = strconv.Itoa(desired.Thresholds[index])
					if d.Before == d.After {
						d.Detail = "Stored sensor counts change from " + av[key] + " to " + bv[key] + "."
					}
				}
			}

		case "Generale.Flag5":
			from, ef := strconv.ParseUint(av[key], 10, 16)
			to, et := strconv.ParseUint(bv[key], 10, 16)
			if ef == nil && et == nil && (from^to)&4096 != 0 {
				full, err := ReadFullTankRecognition(a, reads)
				d.Supported = d.Supported && err == nil && full.CanEdit
			}
			if ef == nil && et == nil && from^to == 4096 {
				d.Label = "Full-tank recognition"
				d.Before = "Off"
				d.After = "Off"
				if from&4096 != 0 {
					d.Before = "On"
				}
				if to&4096 != 0 {
					d.After = "On"
				}
			}
		case "Generale.Flag3":
			from, ef := strconv.ParseUint(av[key], 10, 16)
			to, et := strconv.ParseUint(bv[key], 10, 16)
			if ef == nil && et == nil && (from^to)&minimumGasFallbackMask != 0 {
				settings, err := ReadMinimumGasFallback(a, reads)
				_, targetError := ReadMinimumGasFallback(b, nil)
				d.Supported = d.Supported && err == nil && targetError == nil && settings.CanEdit
			}
			if ef == nil && et == nil && from^to == minimumGasFallbackMask {
				d.Label = "Temporary petrol at minimum gas time"
				d.Before = "Off"
				d.After = "Off"
				if from&minimumGasFallbackMask != 0 {
					d.Before = "On"
				}
				if to&minimumGasFallbackMask != 0 {
					d.After = "On"
				}
			}
			if ef == nil && et == nil && from^to == 1 {
				d.Label = "Cut extra injections"
				d.Before = "Off"
				d.After = "Off"
				if from&1 != 0 {
					d.Before = "On"
				}
				if to&1 != 0 {
					d.After = "On"
				}
			}

			if ef == nil && et == nil && (from^to)&12 != 0 {
				settings, err := ReadEngineOptions(a, reads)
				d.Supported = d.Supported && err == nil && settings.CanEdit
			}
			if ef == nil && et == nil && (from^to == 4 || from^to == 8) {
				d.Label = "Valvetronik"
				if from^to == 8 {
					d.Label = "MultiAir"
				}
				d.Before = "Off"
				d.After = "Off"
				if from&(from^to) != 0 {
					d.Before = "On"
				}
				if to&(from^to) != 0 {
					d.After = "On"
				}
			}

			if ef == nil && et == nil && (from^to)&64 != 0 {
				settings, err := ReadInjectorHeating(a, reads)
				d.Supported = d.Supported && err == nil && settings.CanEdit
			}
			if ef == nil && et == nil && from^to == 64 {
				d.Label = "Injector heating"
				d.Before = "Off"
				d.After = "Off"
				if from&64 != 0 {
					d.Before = "On"
				}
				if to&64 != 0 {
					d.After = "On"
				}
			}

			if ef == nil && et == nil && from^to == 2 {
				d.Label = "Start on gas when warm"
				d.Before = "Off"
				d.After = "Off"
				if from&2 != 0 {
					d.Before = "On"
				}
				if to&2 != 0 {
					d.After = "On"
				}
			}
			if ef == nil && et == nil && from^to == 0x2000 {
				d.Label = "Run diagnostics at startup"
				d.Before = "Off"
				d.After = "Off"
				if from&0x2000 != 0 {
					d.Before = "On"
				}
				if to&0x2000 != 0 {
					d.After = "On"
				}
			}

			if ef == nil && et == nil && from^to == 4096 {
				d.Label = "Start & Stop"
				d.Before = "Off"
				d.After = "Off"
				if from&4096 != 0 {
					d.Before = "On"
				}
				if to&4096 != 0 {
					d.After = "On"
				}
			}
			if ef == nil && et == nil && from^to != 0 && (from^to)&^(uint64(1|2|4|8|64|4096|8192|32768)) == 0 && (from^to)&((from^to)-1) != 0 {
				d.Label = "Vehicle options"
				describe := func(flags uint64) string {
					var parts []string
					for _, option := range []struct {
						mask uint64
						name string
					}{{1, "Cut extra injections"}, {2, "Warm start"}, {4, "Valvetronik"}, {8, "MultiAir"}, {64, "Injector heating"}, {4096, "Start & Stop"}, {8192, "Startup diagnostics"}, {32768, "Minimum gas-time fallback"}} {
						if (from^to)&option.mask != 0 {
							state := "Off"
							if flags&option.mask != 0 {
								state = "On"
							}
							parts = append(parts, option.name+": "+state)
						}
					}
					return strings.Join(parts, " · ")
				}
				d.Before = describe(from)
				d.After = describe(to)
			}

		case "Iniezione.Prt00070", "Iniezione.Prt00071":
			d.Label = "Heating peak duration"
			unit := " µs"
			if key == "Iniezione.Prt00071" {
				d.Label = "Heating pulse period"
				unit = " ms"
			}
			d.Before = av[key] + unit
			d.After = bv[key] + unit
		case "Iniezione.Prt00080":
			d.Label = "Heating temperature"
			for i, values := range []map[string]string{av, bv} {
				raw, err := strconv.ParseUint(values[key], 10, 8)
				curve, ce := changeoverCurve(values)
				if err == nil && ce == nil {
					temp, outside, te := curve.Celsius(byte(raw))
					if te == nil && !outside {
						label := fmt.Sprintf("%d °C", int(temp))
						if i == 0 {
							d.Before = label
						} else {
							d.After = label
						}
					}
				}
			}
		case "Accensione-Cambio.TemperaturaGasCaldo":
			describeSensorTemperature(d, av, bv)
		case "Accensione-Cambio.TemperaturaCambio":
			if _, e := ReadSensorSetup(a, nil); e == nil {
				if _, e = ReadSensorSetup(b, nil); e == nil {
					from, ef := ChangeoverTemperatureCelsius(av)
					to, et := ChangeoverTemperatureCelsius(bv)
					if ef == nil && et == nil {
						d.Before = fmt.Sprintf("%d °C", from)
						d.After = fmt.Sprintf("%d °C", to)
					}
				}
			}
		case preInjectionTemperatureKey:
			d.Label = "Heating gas temperature"
			d.Before = av[key] + " °C"
			d.After = bv[key] + " °C"
			_, e = preInjectionRestoreValue(bv)
			d.Supported = e == nil && (offline || rr[preInjectionTemperatureQuery].Available && len(rr[preInjectionTemperatureQuery].Data) == 2)
		case "Iniezione.TipoIniettoreSoftware":
			d.Label = "Gas injector type"
			if n, err := strconv.Atoi(av[key]); err == nil {
				d.Before = InjectorTypeName(n)
			}
			if n, err := strconv.Atoi(bv[key]); err == nil {
				d.After = InjectorTypeName(n)
			}
		case "Temperatura.TipoSensoreTemperaturaGas":
			d.Label = "Temperature sensors"
			d.Supported = sensorChange && sensorError == nil
			if setup, err := ReadSensorSetup(a, nil); err == nil {
				d.Before = setup.Reducer + " / " + setup.Gas
			}
			if setup, err := ReadSensorSetup(b, nil); err == nil {
				d.After = setup.Reducer + " / " + setup.Gas
			}
			if sensorError != nil {
				d.Detail = sensorError.Error()
			}
		case "Generale.Flag1":
			from, ef := strconv.ParseUint(av[key], 10, 16)
			to, et := strconv.ParseUint(bv[key], 10, 16)
			err := flag1RestoreChange(a, b, reads)
			d.Supported = d.Supported && ef == nil && et == nil && err == nil
			if err != nil {
				d.Detail = err.Error()
			}
			mapChanged := (from^to)&mapModeMask != 0
			sensitivityChanged := (from^to)&extraInjectionDisabledMask != 0
			describeMap := func(flags uint64) string {
				if flags&mapModeMask != 0 {
					return "Fitted"
				}
				return "Not fitted"
			}
			describeSensitivity := func(flags uint64) string {
				if flags&extraInjectionDisabledMask != 0 {
					return "Off"
				}
				return "On"
			}
			switch {
			case sensitivityChanged && !mapChanged:
				d.Label = "Extra-injection sensitivity"
				d.Before = describeSensitivity(from)
				d.After = describeSensitivity(to)
			case sensitivityChanged && mapChanged:
				d.Label = "MAP / extra-injection sensitivity"
				d.Before = "MAP: " + describeMap(from) + " · Sensitivity: " + describeSensitivity(from)
				d.After = "MAP: " + describeMap(to) + " · Sensitivity: " + describeSensitivity(to)
			default:
				d.Label = "MAP sensor"
				d.Before = describeMap(from)
				d.After = describeMap(to)
			}
			if (from^to)&valvePreactivationMask != 0 {
				describe := func(flags uint64) string {
					if flags&valvePreactivationMask != 0 {
						return "On"
					}
					return "Off"
				}
				if !mapChanged && !sensitivityChanged {
					d.Label = "Valve preactivation"
					d.Before, d.After = describe(from), describe(to)
				} else {
					d.Label += " / valve preactivation"
					d.Before += " · Valve preactivation: " + describe(from)
					d.After += " · Valve preactivation: " + describe(to)
				}
			}
			if mapChanged && describeMap(from) == describeMap(to) && err == nil {
				d.Detail = "Pressure mode changes to match the saved sensor calibration."
			}

		case "Sez0004.Prt00000", "Sez0004.Prt00001", "Sez0004.Prt0003":
			d.Label = map[string]string{"Sez0004.Prt00000": "Petrol idle threshold", "Sez0004.Prt00001": "Petrol high-RPM threshold", "Sez0004.Prt0003": "Petrol upper RPM"}[key]
			d.Before = av[key] + " rpm"
			d.After = bv[key] + " rpm"
		case "Sez0004.Prt00011", "Sez0004.Prt00013":
			d.Label = "Petrol injection threshold"
			if key == "Sez0004.Prt00011" {
				d.Label = "Petrol contribution time"
			}
			from, ef := strconv.ParseUint(av[key], 10, 16)
			to, et := strconv.ParseUint(bv[key], 10, 16)
			if ef == nil && et == nil {
				d.Before = fmt.Sprintf("%.2f ms", extraMilliseconds(uint16(from)))
				d.After = fmt.Sprintf("%.2f ms", extraMilliseconds(uint16(to)))
				if d.Before == d.After {
					d.Detail = fmt.Sprintf("Timing changes from%d to%d ticks.", from, to)
				}
			}
		case "Generale.Flag2":
			from, ef := strconv.ParseUint(av[key], 10, 16)
			to, et := strconv.ParseUint(bv[key], 10, 16)
			d.Supported = d.Supported && ef == nil && et == nil && ordinaryFlag2(from) && ordinaryFlag2(to) && (from^to)&^uint64(0x218a) == 0
			if d.Supported && (from^to)&gasTemperatureChangeoverMask != 0 {
				d.Supported = gasFamilyError == nil
				if gasFamilyError != nil {
					d.Detail = gasFamilyError.Error()
				}
			}
			if d.Supported && (from^to)&8 != 0 {
				settings, err := ReadDiagnosticSetup(a, reads)
				d.Supported = err == nil && settings.Master != nil
			}
			if d.Supported && (from^to)&partialPetrolDisabledMask != 0 {
				settings, err := ReadPetrolOperation(a, reads)
				d.Supported = err == nil && settings.CanPartial
			}
			if d.Supported && (from^to)&0x180 != 0 {
				settings, err := ReadPetrolOperation(a, reads)
				_, targetErr := ReadPetrolOperation(b, nil)
				dependentGas := err == nil && settings.CanPartial && from&partialPetrolDisabledMask == 0 && to&partialPetrolDisabledMask != 0 && bv["Sez0004.Prt00001"] == "8500" && bv["Sez0004.Prt0003"] == "9000" && bv["Sez0004.Prt00011"] == "0" && bv["Sez0004.Prt00013"] == "11719"
				d.Supported = err == nil && targetErr == nil && ((from^to)&256 == 0 || settings.CanIdle) && ((from^to)&128 == 0 || (to&128 != 0 && settings.CanContribute) || (to&128 == 0 && (settings.CanHigh || dependentGas)))
			}
			if d.Supported {
				describe := func(flags uint64) string {
					var parts []string
					for _, item := range []struct {
						mask  uint64
						label string
					}{{2, "Gas temperature requirement"}, {8, "Diagnostics"}, {128, "Petrol contribution"}, {256, "Petrol at idle"}, {8192, "Partial petrol at high RPM"}} {
						if (from^to)&item.mask != 0 {
							state := "Off"
							if (flags&item.mask != 0) != (item.mask == partialPetrolDisabledMask) {
								state = "On"
							}
							if from^to == item.mask {
								return state
							}
							parts = append(parts, item.label+": "+state)
						}
					}
					return strings.Join(parts, " · ")
				}
				d.Label = "Petrol / diagnosis options"
				switch from ^ to {
				case 2:
					d.Label = "Gas temperature requirement"
				case 8:
					d.Label = "ECU diagnostics"
				case 128:
					d.Label = "Petrol contribution"
				case 256:
					d.Label = "Petrol at idle"
				case 8192:
					d.Label = "Partial petrol at high RPM"
				}
				d.Before = describe(from)
				d.After = describe(to)
			}
		case "Generale.DescrizAuto":
			_, e = latinDescription(bv[key])
			d.Supported = e == nil && (offline || rr[Query{53, -1, -1, true}].Available)
		case "Generale.Ufficiale":
			d.Supported = (bv[key] == "0" || bv[key] == "1") && (offline || rr[Query{53, -1, -1, true}].Available)
		case "Generale.NoteConfig":
			_, e = noteBytes(bv[key])
			d.Supported = e == nil
			if !offline {
				for n := 0; n < 48; n++ {
					if !rr[Query{27, n, -1, false}].Available {
						d.Supported = false
					}
				}
			}
		}
		if strategy && d.Section == "RiferimentiTempiK" && strings.HasPrefix(d.Key, "RifTempiK") {
			index, e := strconv.Atoi(strings.TrimPrefix(d.Key, "RifTempiK"))
			from, ef := strconv.Atoi(av[key])
			to, et := strconv.Atoi(bv[key])
			if e == nil && ef == nil && et == nil {
				d.Label = fmt.Sprintf("Petrol axis · point %d", index+1)
				d.Before = fmt.Sprintf("%.2f ms", float64(from)*0.00256)
				d.After = fmt.Sprintf("%.2f ms", float64(to)*0.00256)
			}
		}
		if strategy && d.Section == "RiferimentiGiriK" && strings.HasPrefix(d.Key, "RifGiriK") {
			index, e := strconv.Atoi(strings.TrimPrefix(d.Key, "RifGiriK"))
			if e == nil {
				d.Label = fmt.Sprintf("RPM axis · point %d", index+1)
				d.Before = av[key] + " rpm"
				d.After = bv[key] + " rpm"
			}
		}
		if strategy && (key == "Generale.Flag1" || key == "Generale.Flag2" || key == "Generale.Flag4") {
			field := m.Fields[key]
			source, available := restorableSource(field, m, rr, offline)
			if available {
				_, err := restoreInteger(field, source, bv[key])
				d.Supported = err == nil
			}
			d.Detail = ""
			d.Label = "Injection strategy"
			from, _ := ReadInjectionStrategy(a, nil)
			to, _ := ReadInjectionStrategy(b, nil)
			d.Before = from.Name
			d.After = to.Name
			if key == "Generale.Flag2" && from.Turbo != to.Turbo {
				d.Label = "Turbo adaptation"
				d.Before = "Off"
				d.After = "Off"
				if from.Turbo {
					d.Before = "On"
				}
				if to.Turbo {
					d.After = "On"
				}
				if from.Code != to.Code {
					d.Label = "Injection strategy / turbo"
					d.Before = from.Name + " · Turbo " + d.Before
					d.After = to.Name + " · Turbo " + d.After
				}
			}
		}
		for _, field := range advancedHeatingFields {
			if field.Index == 11 || key != advancedHeatingKey(field) {
				continue
			}
			d.Label = field.Label
			d.Before = av[key] + " " + field.Unit
			d.After = bv[key] + " " + field.Unit
			if offline {
				n, err := strconv.ParseFloat(bv[key], 64)
				if err == nil {
					raw, err := advancedHeatingRaw(field, n, bv)
					if err == nil {
						actual, err := advancedHeatingValue(field, raw, bv)
						d.Supported = err == nil && comparableValue(key, actual) == comparableValue(key, bv[key])
					}
				}
			} else {
				_, err := advancedHeatingRestoreWrite(field, av, bv, rr)
				d.Supported = err == nil
			}
		}
		if key == "Generale.Flag1" {
			from, _ := strconv.ParseUint(av[key], 10, 16)
			to, _ := strconv.ParseUint(bv[key], 10, 16)
			if (from^to)&monofuelMask != 0 {
				state := func(n uint64) string {
					if n&monofuelMask != 0 {
						return "On"
					}
					return "Off"
				}
				if (from^to)&^uint64(monofuelMask|0x1800) == 0 {
					d.Label = "Monofuel starting"
					d.Before = state(from)
					d.After = state(to)
				} else {
					d.Label += " / Monofuel"
					d.Before += " · Monofuel " + state(from)
					d.After += " · Monofuel " + state(to)
				}
			}
		}
		for _, f := range monofuelFields {
			if key != monofuelKey(f) {
				continue
			}
			d.Label = f.Label
			if reads != nil && (monofuelMode(av) || monofuelMode(bv)) {
				settings, err := ReadMonofuelSetup(a, reads)
				d.Supported = d.Supported && err == nil && settings.CanEdit
			}
			describe := func(values map[string]string) string {
				n, err := strconv.ParseUint(values[key], 10, 8*f.Width)
				if err != nil {
					return values[key]
				}
				value, err := monofuelValue(f, uint16(n), values)
				if err != nil {
					return values[key]
				}
				text := strconv.FormatFloat(value, 'f', -1, 64)
				if f.Unit != "" {
					text += " " + f.Unit
				}
				return text
			}
			d.Before = describe(av)
			d.After = describe(bv)
			if d.Before == d.After {
				d.Detail = "Stored value changes from " + av[key] + " to " + bv[key] + "."
			}
		}
		if key == "Accensione-Cambio.TemperaturaMotoreCambio" {
			describeSensorTemperature(d, av, bv)
			d.Label = "Gas changeover temperature"
			d.Supported = d.Supported && gasFamilyError == nil
			if gasFamilyError != nil {
				d.Detail = gasFamilyError.Error()
			}
		}
		describeInjectionFilter(d, key, filterBefore, filterAfter, filterBeforeError == nil && filterAfterError == nil)
		describeCalibrationSetting(d, key, calibrationBefore, calibrationAfter, calibrationBeforeError == nil && calibrationAfterError == nil, av, bv)
		describeManualCorrection(d, key, manualBefore, manualAfter, manualBeforeError == nil && manualAfterError == nil)
		describeMapAxis(d, key, av, bv)
		describeMapFactor(d, key, av, bv)
		if !strategy {
			describeCorrectionMap(d, key, correctionMapBefore, correctionMapAfter, correctionMapBeforeError == nil && correctionMapAfterError == nil)
		}
		if key == "Sez0005.Prt0002" && !strategy {
			d.Supported = d.Supported && factorBeforeError == nil && factorAfterError == nil
			if factorBeforeError != nil || factorAfterError != nil {
				d.Detail = "Map K requires a complete matching ECU read."
			}
		}

		if mapAxisKey(key) && !strategy {
			d.Supported = d.Supported && axisBeforeError == nil && axisAfterError == nil
			if axisBeforeError != nil || axisAfterError != nil {
				d.Detail = "Map axes require complete matching axis and timer reads."
			}
		}
		if _, ok := av[key]; !ok {
			d.Supported = false
		}
		if _, ok := bv[key]; !ok {
			d.Supported = false
		}
		if !d.Supported {
			cmp.Blocked++
		}
		changes++
	}
	if strategy {
		sort.SliceStable(cmp.Differences, func(i, j int) bool {
			a, b := cmp.Differences[i], cmp.Differences[j]
			if a.Section != b.Section {
				return a.Section < b.Section
			}
			for _, prefix := range []string{"RifTempiK", "RifGiriK"} {
				if strings.HasPrefix(a.Key, prefix) && strings.HasPrefix(b.Key, prefix) {
					x, ex := strconv.Atoi(strings.TrimPrefix(a.Key, prefix))
					y, ey := strconv.Atoi(strings.TrimPrefix(b.Key, prefix))
					if ex == nil && ey == nil {
						return x < y
					}
				}
			}
			return a.Key < b.Key
		})
	}
	if cmp.Blocked > 0 {
		cmp.Reason = "This file changes settings that cannot be loaded on this ECU."
		return cmp, nil
	}
	cmp.CanRestore = changes > 0
	return cmp, nil
}

// PlanRestore validates the WHOLE target before producing any operations. Each
// payload starts with a fresh read; file-backed elements are patched while
// unrepresented bytes, fault memory, operating counters and override state are
// preserved. Injector type changes synchronize both native type bytes, as AEB
// does, even though only the software byte has a file key. Unsupported optional
// host modules are never written.
func PlanRestore(current Readback, target []byte) (RestorePlan, error) {
	return planRestore(current, target, false)
}
func planRestore(current Readback, target []byte, strategy bool) (RestorePlan, error) {
	cmp, e := compareRestoreConfigurations(current.Data, target, current.Reads, strategy)
	if e != nil {
		return RestorePlan{}, e
	}
	if cmp.Blocked > 0 {
		return RestorePlan{}, fmt.Errorf("%s Nothing was written", cmp.Reason)
	}
	if !cmp.CanRestore {
		return RestorePlan{}, fmt.Errorf("no ECU settings differ")
	}
	m, e := restoreModelData()
	if e != nil {
		return RestorePlan{}, e
	}
	a, _ := OpenDocument(current.Data)
	b, _ := OpenDocument(target)
	av, bv := documentValues(a), documentValues(b)
	rr := restoreReads(current.Reads)
	sensorChange, e := sensorRestoreChange(a, b, current.Reads)
	if e != nil {
		return RestorePlan{}, e
	}
	affected := map[Query]bool{}
	meta := false
	notes := false
	advancedChanged := map[string]bool{}
	preInjection := false
	if sensorChange {
		// Reassert the entire canonical bank vector even when its file values
		// are unchanged; verify it after restart alongside the selector.
		affected[Query{158, -1, -1, true}] = true
		preInjection = reducerSensorChanged(av, bv) && rr[preInjectionTemperatureQuery].Available
	}
	for _, d := range cmp.Differences {
		if d.Unavailable {
			continue
		}
		key := d.Section + "." + d.Key
		switch key {
		case preInjectionTemperatureKey:
			preInjection = true
			continue
		case "Generale.DescrizAuto", "Generale.Ufficiale":
			meta = true
			continue
		case "Generale.NoteConfig":
			notes = true
			continue
		}
		advanced := false
		for _, f := range advancedHeatingFields {
			if f.Index != 11 && key == advancedHeatingKey(f) {
				advancedChanged[key] = true
				advanced = true
				break
			}
		}
		if advanced {
			continue
		}
		s, ok := restorableSource(m.Fields[key], m, rr, false)
		if !ok {
			return RestorePlan{}, fmt.Errorf("setting unavailable: %s", key)
		}
		affected[s.Query] = true
	}
	plan := RestorePlan{Comparison: cmp}
	for _, l := range m.Layouts {
		if !affected[l.Query] {
			continue
		}
		read := rr[l.Query]
		data := append([]byte(nil), read.Data...)
		assigned := map[int]int64{}
		// Every represented element is checked, including unchanged aliases. Two
		// conflicting file values must never silently overwrite the same ECU byte.
		for key, f := range m.Fields {
			s, ok := restorableSource(f, m, rr, false)
			if !ok || s.Query != l.Query {
				continue
			}
			raw, e := nativeInteger(s, read.Data)
			if e != nil {
				return RestorePlan{}, e
			}
			if f.Boolean {
				if uint8(raw) != 0 {
					raw = 1
				} else {
					raw = 0
				}
			}
			expected, e := restoreInteger(f, s, av[key])
			if e != nil {
				return RestorePlan{}, e
			}
			if raw != expected {
				return RestorePlan{}, fmt.Errorf("read source changed for %s", key)
			}
			desired, e := restoreInteger(f, s, bv[key])
			if e != nil {
				return RestorePlan{}, e
			}
			if key == "Generale.Flag1" {
				// Fuel-state bits are observed state, never restored from a file.
				desired = desired & ^int64(0x1800) | raw&0x1800
			}
			if previous, ok := assigned[s.Element]; ok && previous != desired {
				return RestorePlan{}, fmt.Errorf("conflicting values for record %d element %d", s.Record, s.Element)
			}
			assigned[s.Element] = desired
			for n := 0; n < l.Width; n++ {
				data[s.Element*l.Width+n] = byte(uint64(desired) >> uint(n*8))
			}
		}
		if bytes.Equal(data, read.Data) && !(sensorChange && l.Query == (Query{158, -1, -1, true})) {
			continue
		}
		plan.Writes = append(plan.Writes, RestoreWrite{ConfigurationWrite: protocol.ConfigurationWrite{Record: l.Record, Row: l.Row, Column: l.Column, Vector: l.Vector, Data: data}, Query: l.Query, Before: append([]byte(nil), read.Data...)})
	}
	if affected[Query{148, -1, -1, true}] {
		q := Query{148, -1, -1, true}
		read := rr[q]
		if len(read.Data) != 2 {
			return RestorePlan{}, fmt.Errorf("invalid injector type readback")
		}
		expected, e := strconv.Atoi(av["Iniezione.TipoIniettoreSoftware"])
		if e != nil || expected != int(read.Data[1]) {
			return RestorePlan{}, fmt.Errorf("injector type read source changed")
		}
		desired, e := strconv.Atoi(bv["Iniezione.TipoIniettoreSoftware"])
		if e != nil || desired < 0 || desired > 255 {
			return RestorePlan{}, fmt.Errorf("invalid injector type")
		}
		// 5332d7 / 5333f5 and captured 12940116bd / 12940016bc:
		// software index1 first, hardware index0 next. Both receive file type.
		for _, index := range []int{1, 0} {
			plan.Writes = append(plan.Writes, RestoreWrite{ConfigurationWrite: protocol.ConfigurationWrite{Record: 148, Row: index, Column: -1, Data: []byte{byte(desired)}}, Query: q, Before: []byte{read.Data[index]}})
		}
	}
	if notes {
		packed, e := noteBytes(bv["Generale.NoteConfig"])
		if e != nil {
			return RestorePlan{}, e
		}
		for i, v := range packed {
			q := Query{27, i, -1, false}
			read := rr[q]
			if len(read.Data) != 1 {
				return RestorePlan{}, fmt.Errorf("invalid notes readback")
			}
			if read.Data[0] == v {
				continue
			}
			plan.Writes = append(plan.Writes, RestoreWrite{ConfigurationWrite: protocol.ConfigurationWrite{Record: 27, Row: i, Column: -1, Data: []byte{v}}, Query: q, Before: append([]byte(nil), read.Data...)})
		}
	}
	if meta {
		q := Query{53, -1, -1, true}
		read := rr[q]
		if len(read.Data) != 30 {
			return RestorePlan{}, fmt.Errorf("invalid description readback")
		}
		data := append([]byte(nil), read.Data...)
		data[0] &= 0x7f
		if bv["Generale.Ufficiale"] == "1" {
			data[0] |= 0x80
		}
		description, e := latinDescription(bv["Generale.DescrizAuto"])
		if e != nil {
			return RestorePlan{}, e
		}
		clear(data[2:])
		copy(data[2:], description)
		if !bytes.Equal(data, read.Data) {
			plan.Writes = append(plan.Writes, RestoreWrite{ConfigurationWrite: protocol.ConfigurationWrite{Record: 53, Row: -1, Column: -1, Vector: true, Data: data}, Query: q, Before: append([]byte(nil), read.Data...)})
		}
	}
	for _, field := range advancedHeatingFields {
		if !advancedChanged[advancedHeatingKey(field)] {
			continue
		}
		w, err := advancedHeatingRestoreWrite(field, av, bv, rr)
		if err != nil {
			return RestorePlan{}, err
		}
		if !bytes.Equal(w.Data, w.Before) {
			plan.Writes = append(plan.Writes, w)
		}
	}
	// Native component loading follows the complete core configuration phase.
	if preInjection {
		w, e := preInjectionRestoreWrite(av, bv, rr)
		if e != nil {
			return RestorePlan{}, e
		}
		if !bytes.Equal(w.Data, w.Before) {
			plan.Writes = append(plan.Writes, w)
		}
	}
	if len(plan.Writes) == 0 {
		return RestorePlan{}, fmt.Errorf("no verifiable ECU writes in file")
	}
	for _, w := range plan.Writes {
		if _, e := protocol.ConfigurationWriteBody(w.ConfigurationWrite); e != nil {
			return RestorePlan{}, e
		}
	}
	return plan, nil
}

// ReadValue selects the scalar value verified by an indexed injector write.
// Other operations verify the complete payload. Record148 is natively read as a
// two-byte vector and written as individual indexed bytes.
func (w RestoreWrite) ReadValue(back []byte) ([]byte, error) {
	if w.Query == (Query{148, -1, -1, true}) && !w.Vector && w.Record == 148 && w.Column == -1 && (w.Row == 0 || w.Row == 1) {
		if len(back) != 2 {
			return nil, fmt.Errorf("invalid injector type readback")
		}
		return back[w.Row : w.Row+1], nil
	}
	return back, nil
}

// ApplyToRead mirrors a planned operation on a simulated read response.
func (w RestoreWrite) ApplyToRead(back []byte) ([]byte, error) {
	if w.Query == (Query{148, -1, -1, true}) && !w.Vector && w.Record == 148 && w.Column == -1 && (w.Row == 0 || w.Row == 1) {
		if len(back) != 2 || len(w.Data) != 1 {
			return nil, fmt.Errorf("invalid injector type payload")
		}
		out := append([]byte(nil), back...)
		out[w.Row] = w.Data[0]
		return out, nil
	}
	return append([]byte(nil), w.Data...), nil
}
