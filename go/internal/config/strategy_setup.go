package config

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
)

//go:embed strategy_presets_model2568d.json
var strategyPresetsJSON []byte

type StrategyEdit struct {
	ResetMap bool  `json:"reset_map,omitempty"`
	Choice   *int  `json:"choice,omitempty"`
	Turbo    *bool `json:"turbo,omitempty"`
}
type StrategySetup struct {
	Code    int    `json:"code"`
	Name    string `json:"name"`
	Turbo   bool   `json:"turbo"`
	CanEdit bool   `json:"can_edit"`
}
type strategyPreset struct {
	Code   int               `json:"code"`
	Values map[string]string `json:"values"`
}
type strategyPresetModel struct {
	SHA      string            `json:"exe_sha256"`
	DLL      string            `json:"dll_sha256"`
	Source   string            `json:"source_sha256"`
	Timebase int               `json:"timebase"`
	Mask     int               `json:"factory_mask"`
	Common   map[string]string `json:"common"`
	Presets  []strategyPreset  `json:"presets"`
	Axis     []int             `json:"full_group_axis_raw"`
}

var strategyPresets = sync.OnceValues(func() (*strategyPresetModel, error) {
	var m strategyPresetModel
	if e := json.Unmarshal(strategyPresetsJSON, &m); e != nil {
		return nil, e
	}
	if m.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || m.DLL != "eb7d1200b034f555bbd8e9c3b14d275e20e7d4847b32bfad25efbe806da2ad1e" || len(m.Source) != 64 || m.Timebase != 2560 || m.Mask != 2 || len(m.Presets) != 30 || len(m.Axis) != 12 {
		return nil, fmt.Errorf("strategy preset model is incomplete")
	}
	seen := map[int]bool{}
	for _, p := range m.Presets {
		if seen[p.Code] || len(m.Common)+len(p.Values) != 338 {
			return nil, fmt.Errorf("invalid strategy reset fields")
		}
		seen[p.Code] = true
	}
	return &m, nil
})

func strategyProfile(doc Document) error {
	v := documentValues(doc)
	current, e := ReadInjectionStrategy(doc, nil)
	if e != nil {
		return e
	}
	f1, e1 := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	f2, e2 := strconv.ParseUint(v["Generale.Flag2"], 10, 16)
	if e1 != nil || e2 != nil || !strategyReadFlags(uint16(f1), uint16(f2)) || v["Generale.Flag3"] != "0" || v["Generale.Flag4"] != "0" || current.Code < 0 || current.Code > 2 || v["Temperatura.TipoSensoreTemperaturaGas"] != "0" {
		return fmt.Errorf("strategy editing is unavailable for this profile")
	}
	count, e := strconv.Atoi(v["Arricchimento.TipoIniezione"])
	if e != nil {
		return e
	}
	if _, ok := engineSequences[count+1]; !ok {
		return fmt.Errorf("strategy cylinder count is unsupported")
	}
	if v["MappaCoefficientiK.NumeroRighe"] != "12" || v["MappaCoefficientiK.NumeroColonne"] != "12" {
		return fmt.Errorf("strategy reset requires the twelve by twelve map")
	}
	if version := v["AutoCal.MODULE_VERSION0"]; version != "" && version != "0" {
		return fmt.Errorf("strategy component profile is unsupported")
	}
	m, e := strategyPresets()
	if e != nil {
		return e
	}
	code, e := strconv.Atoi(v["Iniezione.TipoIniettoreSoftware"])
	if e != nil {
		return e
	}
	for _, p := range m.Presets {
		if p.Code == code {
			return nil
		}
	}
	return fmt.Errorf("strategy reset is unavailable for this injector type")
}
func ReadStrategySetup(doc Document, reads []ReadResult) (StrategySetup, error) {
	current, e := ReadInjectionStrategy(doc, reads)
	if e != nil {
		return StrategySetup{}, e
	}
	out := StrategySetup{Code: current.Code, Name: current.Name, Turbo: current.Turbo}
	if e = strategyProfile(doc); e != nil {
		return out, nil
	}
	if _, e = ReadCalibrationMap(normalizeStrategyDocument(doc), nil); e != nil {
		return out, nil
	}
	if reads != nil {
		if e = strategyLiveReads(doc, reads); e != nil {
			return out, nil
		}
	}
	out.CanEdit = true
	return out, nil
}
func normalizeStrategyDocument(doc Document) Document {
	out := make(Document, len(doc))
	for i, s := range doc {
		out[i] = s
		out[i].Entries = append([]Entry(nil), s.Entries...)
		for j := range out[i].Entries {
			entry := &out[i].Entries[j]
			if s.Name != "Generale" {
				continue
			}
			switch entry.Key {
			case "Flag1":
				n, _ := strconv.Atoi(entry.Value)
				entry.Value = strconv.Itoa(n &^ 64)
			case "Flag2":
				n, _ := strconv.Atoi(entry.Value)
				entry.Value = strconv.Itoa(n &^ (16384 | 32))
			case "Flag4":
				n, _ := strconv.Atoi(entry.Value)
				entry.Value = strconv.Itoa(n &^ 64)
			}
		}
	}
	return out
}
func strategyLiveReads(doc Document, reads []ReadResult) error {
	v := documentValues(doc)
	rr := restoreReads(reads)
	require := func(q Query, want []byte) error {
		r := rr[q]
		if !r.Available || !bytes.Equal(r.Data, want) {
			return fmt.Errorf("strategy reset source %d is unavailable or changed", q.Record)
		}
		return nil
	}
	if e := require(Query{121, -1, -1, false}, []byte{0, 10}); e != nil {
		return e
	}
	selector := rr[Query{134, -1, -1, false}]
	if !selector.Available || (len(selector.Data) != 1 && len(selector.Data) != 2) || !bytes.Equal(selector.Data, make([]byte, len(selector.Data))) {
		return fmt.Errorf("strategy temperature profile is unavailable")
	}
	count, _ := strconv.Atoi(v["Arricchimento.TipoIniezione"])
	if e := require(Query{52, -1, -1, false}, []byte{byte(count)}); e != nil {
		return e
	}
	code, _ := strconv.Atoi(v["Iniezione.TipoIniettoreSoftware"])
	if e := require(Query{148, -1, -1, true}, []byte{byte(code), byte(code)}); e != nil {
		return e
	}
	manufacturer := rr[Query{53, -1, -1, true}]
	if !manufacturer.Available || len(manufacturer.Data) != 30 {
		return fmt.Errorf("manufacturer backup data is unavailable")
	}
	for _, axis := range []struct {
		record          uint16
		section, prefix string
	}{{61, "RiferimentiGiriK", "RifGiriK"}, {55, "RiferimentiTempiK", "RifTempiK"}} {
		raw := make([]byte, 24)
		for i := 0; i < 12; i++ {
			n, e := strconv.ParseUint(v[axis.section+"."+axis.prefix+strconv.Itoa(i)], 10, 16)
			if e != nil {
				return e
			}
			binary.LittleEndian.PutUint16(raw[i*2:], uint16(n))
		}
		if e := require(Query{axis.record, -1, -1, true}, raw); e != nil {
			return e
		}
	}
	for row := 0; row < 13; row++ {
		raw := make([]byte, 12)
		for col := range raw {
			n, e := strconv.ParseUint(v[fmt.Sprintf("MappaCoefficientiK.MappaK%d_%d", row, col)], 10, 8)
			if e != nil {
				return e
			}
			raw[col] = byte(n)
		}
		if e := require(Query{84, row, -1, true}, raw); e != nil {
			return e
		}
	}
	if r := rr[Query{188, -1, -1, false}]; r.Available {
		n, e := strconv.ParseUint(v["Sez0005.Prt0002"], 10, 8)
		if e != nil || !bytes.Equal(r.Data, []byte{byte(n)}) {
			return fmt.Errorf("strategy factory state changed")
		}
	}
	return nil
}

// EditStrategy follows native flags, factory-mask2 and outer full-group55 reset.
// Turbo's separate factory-mask128 path resets188 plus manufacturer metadata.
func EditStrategy(data []byte, edit StrategyEdit) ([]byte, error) {
	if edit.ResetMap && (edit.Choice != nil || edit.Turbo != nil) {
		return nil, fmt.Errorf("choose a map reset separately from engine strategy changes")
	}
	if edit.Choice == nil && edit.Turbo == nil && !edit.ResetMap {
		return nil, fmt.Errorf("choose a strategy change")
	}
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	setup, e := ReadStrategySetup(doc, nil)
	if e != nil {
		return nil, e
	}
	if !setup.CanEdit {
		return nil, fmt.Errorf("strategy editing is unavailable for this configuration")
	}
	choice, turbo := setup.Code, setup.Turbo
	if edit.Choice != nil {
		choice = *edit.Choice
	}
	if choice < 0 || choice > 2 {
		return nil, fmt.Errorf("choose Sequential, Sequential MJ or Full group")
	}
	if edit.Turbo != nil {
		turbo = *edit.Turbo
	}
	if choice == setup.Code && turbo == setup.Turbo && !edit.ResetMap {
		return bytes.Clone(data), nil
	}
	v := documentValues(doc)
	changes := map[string]string{}
	if choice != setup.Code || edit.ResetMap {
		m, e := strategyPresets()
		if e != nil {
			return nil, e
		}
		code, _ := strconv.Atoi(v["Iniezione.TipoIniettoreSoftware"])
		for k, n := range m.Common {
			changes[k] = n
		}
		for _, p := range m.Presets {
			if p.Code == code {
				for k, n := range p.Values {
					changes[k] = n
				}
			}
		}
		if choice == 2 {
			for i, n := range m.Axis {
				changes[fmt.Sprintf("RiferimentiTempiK.RifTempiK%d", i)] = strconv.Itoa(n)
			}
		}
	}
	f1, _ := strconv.Atoi(v["Generale.Flag1"])
	f2, _ := strconv.Atoi(v["Generale.Flag2"])
	f4, _ := strconv.Atoi(v["Generale.Flag4"])
	f1 &^= 64
	f2 &^= 16384 | 32
	f4 &^= 64
	if choice == 2 {
		f1 |= 64
	}
	if choice == 1 {
		f2 |= 16384
	}
	if turbo {
		f2 |= 32
	}
	changes["Generale.Flag1"] = strconv.Itoa(f1)
	changes["Generale.Flag2"] = strconv.Itoa(f2)
	changes["Generale.Flag4"] = strconv.Itoa(f4)
	changes["Generale.Ufficiale"] = "0"
	if turbo != setup.Turbo {
		changes["Sez0005.Prt0002"] = "128"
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
	if len(changes) > 0 {
		return nil, fmt.Errorf("strategy reset fields are incomplete")
	}
	return EncodeDocument(doc)
}
func ValidateStrategyTarget(before, target []byte, edit StrategyEdit) error {
	wanted, e := EditStrategy(before, edit)
	if e != nil {
		return e
	}
	cmp, e := CompareConfigurations(wanted, target)
	if e != nil {
		return e
	}
	if len(cmp.Differences) > 0 {
		return fmt.Errorf("strategy target contains unrelated or incomplete reset changes")
	}
	return nil
}
func CompareStrategyConfigurations(before, target []byte, reads []ReadResult, edit StrategyEdit) (Comparison, error) {
	if e := ValidateStrategyTarget(before, target, edit); e != nil {
		return Comparison{}, e
	}
	doc, e := OpenDocument(before)
	if e != nil {
		return Comparison{}, e
	}
	settings, e := ReadStrategySetup(doc, reads)
	if e != nil {
		return Comparison{}, e
	}
	if !settings.CanEdit {
		return Comparison{}, fmt.Errorf("fresh strategy reset sources are unavailable")
	}
	return compareRestoreConfigurations(before, target, reads, true)
}
func PlanStrategyRestore(before Readback, target []byte, edit StrategyEdit) (RestorePlan, error) {
	if _, e := CompareStrategyConfigurations(before.Data, target, before.Reads, edit); e != nil {
		return RestorePlan{}, e
	}
	return planRestore(before, target, true)
}

// AEB's complete-file loader restores supplied values rather than running the
// combo's factory reset. Permit that separate path for the audited profiles so
// original custom-map backups can be restored after a strategy change.
func strategyFileRestorePair(before, after Document, reads []ReadResult, av, bv map[string]string) bool {
	if av["Generale.Flag1"] == bv["Generale.Flag1"] && av["Generale.Flag2"] == bv["Generale.Flag2"] && av["Generale.Flag4"] == bv["Generale.Flag4"] {
		f1, _ := strconv.ParseUint(av["Generale.Flag1"], 10, 16)
		f2, _ := strconv.ParseUint(av["Generale.Flag2"], 10, 16)
		if ordinaryFlag1(f1) && ordinaryFlag2(f2) {
			return false
		}
	}
	a, ea := ReadInjectionStrategy(before, nil)
	b, eb := ReadInjectionStrategy(after, nil)
	if ea != nil || eb != nil || a.Code == b.Code && a.Turbo == b.Turbo && !extendedStrategyReadDocument(before) {
		return false
	}
	current, e := ReadStrategySetup(before, reads)
	if e != nil || !current.CanEdit {
		return false
	}
	target, e := ReadStrategySetup(after, nil)
	return e == nil && target.CanEdit
}
