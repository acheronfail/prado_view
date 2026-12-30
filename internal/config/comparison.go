package config

import (
	"github.com/acheronfail/prado_view/internal/temperature"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

type Difference struct {
	Section     string `json:"section"`
	Key         string `json:"key"`
	Label       string `json:"label"`
	Before      string `json:"before"`
	After       string `json:"after"`
	Supported   bool   `json:"supported"`
	Detail      string `json:"detail,omitempty"`
	Unavailable bool   `json:"unavailable,omitempty"`
	Dependent   bool   `json:"dependent,omitempty"`
}
type Comparison struct {
	Differences []Difference `json:"differences"`
	Blocked     int          `json:"blocked"`
	CanRestore  bool         `json:"can_restore"`
	Reason      string       `json:"reason,omitempty"`
	Unavailable int          `json:"unavailable,omitempty"`
}

func documentValues(doc Document) map[string]string {
	out := map[string]string{}
	for _, s := range doc {
		for _, e := range s.Entries {
			out[s.Name+"."+e.Key] = e.Value
		}
	}
	return out
}
func metadataKey(key string) bool {
	switch key {
	case "Generale.NomeConfigurazione", "Sez0000.Prt0001", "Sez0000.Prt0002", "Iniezione.NomeIniettore":
		return true
	}
	return false
}
func comparableValue(key, value string) string {
	if key == preInjectionTemperatureKey {
		if n, err := strconv.ParseFloat(value, 64); err == nil && !math.IsNaN(n) && !math.IsInf(n, 0) {
			return strconv.FormatFloat(n, 'g', 6, 64)
		}
	}
	if key == "Generale.NoteConfig" {
		return strings.TrimRight(value, " ")
	}
	if _, known := changeoverKeys[key]; known {
		if n, err := strconv.ParseUint(value, 10, 16); err == nil {
			return strconv.FormatUint(n, 10)
		}
	}
	if key == "Generale.Flag1" {
		if n, e := strconv.ParseUint(value, 10, 32); e == nil {
			return strconv.FormatUint(n & ^uint64(0x1800), 10)
		}
	}
	return value
}

var changeoverKeys = map[string]string{
	"Accensione-Cambio.GiriPerCambio":       "Changeover mode and speed",
	"Accensione-Cambio.RitardoMinimoCambio": "Petrol-to-gas delay",
	"Accensione-Cambio.TemperaturaCambio":   "Reducer temperature",
}

func comparisonValue(key, value string) string {
	n, err := strconv.ParseUint(value, 10, 16)
	if err != nil {
		return value
	}
	switch key {
	case "Accensione-Cambio.GiriPerCambio":
		if n == 0 {
			return "Start on gas"
		}
		mode := "Acceleration"
		if n&1 != 0 {
			mode = "Deceleration"
		}
		return fmt.Sprintf("%s · %d rpm", mode, n&65534)
	case "Accensione-Cambio.RitardoMinimoCambio":
		return fmt.Sprintf("%d s", n)
	case "Accensione-Cambio.TemperaturaCambio":
		if temperature.ValidDefaultRaw(uint16(n)) {
			c, _, _ := temperature.DefaultCelsius(byte(n))
			return fmt.Sprintf("%.0f °C", c)
		}
	}
	return value
}
func fileChangeover(values map[string]string) (Changeover, error) {
	read := func(key string) (uint16, error) {
		n, e := strconv.ParseUint(values["Accensione-Cambio."+key], 10, 16)
		return uint16(n), e
	}
	speed, e := read("GiriPerCambio")
	if e != nil {
		return Changeover{}, fmt.Errorf("invalid saved changeover speed")
	}
	delay, e := read("RitardoMinimoCambio")
	if e != nil {
		return Changeover{}, fmt.Errorf("invalid saved changeover delay")
	}
	c := Changeover{Speed: speed, Delay: delay}
	raw, e := read("TemperaturaCambio")
	flags, ef := strconv.ParseUint(values["Generale.Flag2"], 10, 16)
	selector, es := strconv.ParseUint(values["Temperatura.TipoSensoreTemperaturaGas"], 10, 16)
	if e == nil && ef == nil && es == nil && selector == 0 && flags&4 == 0 && temperature.ValidDefaultRaw(raw) {
		c.Temperature = &raw
	}
	return c, nil
}

// CompareConfigurations compares complete native documents. Only producer/OS,
// filename and transient fuel-request bits are ignored. Unknown/extra settings
// remain visible and block loading; no unsupported difference is silently lost.
func CompareConfigurations(before, target []byte) (Comparison, error) {
	a, e := OpenDocument(before)
	if e != nil {
		return Comparison{}, e
	}
	b, e := OpenDocument(target)
	if e != nil {
		return Comparison{}, e
	}
	for _, doc := range []Document{a, b} {
		for _, section := range doc {
			if strings.Contains(section.Name, ".") {
				return Comparison{}, fmt.Errorf("ambiguous configuration section name")
			}
			for _, entry := range section.Entries {
				if strings.Contains(entry.Key, ".") {
					return Comparison{}, fmt.Errorf("ambiguous configuration setting name")
				}
			}
		}
	}
	av, bv := documentValues(a), documentValues(b)
	keys := map[string]bool{}
	for k := range av {
		keys[k] = true
	}
	for k := range bv {
		keys[k] = true
	}
	order := make([]string, 0, len(keys))
	for k := range keys {
		order = append(order, k)
	}
	sort.Strings(order)
	result := Comparison{Differences: []Difference{}}
	for _, key := range order {
		if metadataKey(key) {
			continue
		}
		from, fromOK := av[key]
		to, toOK := bv[key]
		if fromOK == toOK && comparableValue(key, from) == comparableValue(key, to) {
			continue
		}
		at := strings.LastIndexByte(key, '.')
		section, name := key[:at], key[at+1:]
		label, supported := changeoverKeys[key]
		switch key {
		case "Arricchimento.TipoIniezione":
			label = "Cylinders"
			for _, value := range []struct {
				raw string
				out *string
			}{{from, &from}, {to, &to}} {
				if n, e := strconv.Atoi(value.raw); e == nil {
					switch n + 1 {
					case 3, 4, 5, 6, 8:
						*value.out = strconv.Itoa(n + 1)
					}
				}
			}
		case "Generale.NoteConfig":
			label = "Notes"
		case "Generale.DescrizAuto":
			label = "Vehicle name"
		}
		if !fromOK || !toOK {
			supported = false
		}
		if label == "" {
			label = name
		}
		// Showing Celsius requires an established default curve in BOTH documents.
		if key == "Accensione-Cambio.TemperaturaCambio" {
			ac, ae := fileChangeover(av)
			bc, be := fileChangeover(bv)
			if ae != nil || be != nil || ac.Temperature == nil || bc.Temperature == nil {
				supported = false
			} else {
				from = comparisonValue(key, from)
				to = comparisonValue(key, to)
			}
		} else if supported {
			from = comparisonValue(key, from)
			to = comparisonValue(key, to)
		}
		if !fromOK {
			from = "Not present"
		}
		if !toOK {
			to = "Not present"
		}
		detail := ""
		if supported && from == to && av[key] != bv[key] {
			detail = fmt.Sprintf("Stored value: %s → %s", av[key], bv[key])
		}
		result.Differences = append(result.Differences, Difference{Section: section, Key: name, Label: label, Before: from, After: to, Supported: supported, Detail: detail})
		if !supported {
			result.Blocked++
		}
	}
	if result.Blocked > 0 {
		result.Reason = "This file changes settings that cannot be loaded yet."
		return result, nil
	}
	if len(result.Differences) == 0 {
		return result, nil
	}
	old, e := fileChangeover(av)
	if e != nil {
		result.Reason = e.Error()
		return result, nil
	}
	desired, e := fileChangeover(bv)
	if e != nil {
		result.Reason = e.Error()
		return result, nil
	}
	if e = desired.Validate(); e != nil {
		result.Reason = e.Error()
		return result, nil
	}
	if old.Temperature == nil && desired.Temperature != nil {
		result.Reason = "The current temperature profile cannot be restored."
		return result, nil
	}
	result.CanRestore = true
	return result, nil
}

// RestoreSettings refuses the entire load if even one difference is unverified.
// It does not claim to implement AEB's bulk-write/reset procedure.
func RestoreSettings(before, target []byte) (Changeover, Changeover, error) {
	cmp, e := CompareConfigurations(before, target)
	if e != nil {
		return Changeover{}, Changeover{}, e
	}
	if len(cmp.Differences) == 0 {
		return Changeover{}, Changeover{}, fmt.Errorf("no changes to load; compare with the ECU again if its settings have changed")
	}
	if len(cmp.Differences) > 0 && !cmp.CanRestore {
		return Changeover{}, Changeover{}, fmt.Errorf("%s Nothing was written", cmp.Reason)
	}
	a, _ := OpenDocument(before)
	b, _ := OpenDocument(target)
	old, e := fileChangeover(documentValues(a))
	if e != nil {
		return Changeover{}, Changeover{}, e
	}
	desired, e := fileChangeover(documentValues(b))
	if e != nil {
		return Changeover{}, Changeover{}, e
	}
	// No temperature change means no temperature write or inverse normalisation.
	if old.Temperature == nil || (desired.Temperature != nil && *old.Temperature == *desired.Temperature) {
		desired.Temperature = nil
		old.Temperature = nil
	}
	return old, desired, nil
}
func IsDemoConfiguration(data []byte) bool {
	doc, e := OpenDocument(data)
	return e == nil && IsDemoMarker(documentValues(doc)["Sez0000.Prt0001"])
}

func IsDemoMarker(value string) bool {
	return value == "GasScope demo" || value == "PradoView demo"
}
