package config

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
)

//go:embed injector_presets_model2568d.json
var injectorPresetsJSON []byte

type InjectorOption struct {
	Code int    `json:"code"`
	Name string `json:"name"`
}
type InjectorSetup struct {
	Code    int              `json:"code"`
	Name    string           `json:"name"`
	Options []InjectorOption `json:"options"`
}
type injectorPreset struct {
	InjectorOption
	Values map[string]string `json:"values"`
}
type injectorPresetModel struct {
	SHA     string            `json:"exe_sha256"`
	DLL     string            `json:"dll_sha256"`
	Common  map[string]string `json:"common"`
	Presets []injectorPreset  `json:"presets"`
}

var injectorPresets = sync.OnceValues(func() (*injectorPresetModel, error) {
	var m injectorPresetModel
	if e := json.Unmarshal(injectorPresetsJSON, &m); e != nil {
		return nil, e
	}
	if m.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || m.DLL != "eb7d1200b034f555bbd8e9c3b14d275e20e7d4847b32bfad25efbe806da2ad1e" || len(m.Presets) != 30 {
		return nil, fmt.Errorf("injector preset schema mismatch")
	}
	return &m, nil
})

func ReadInjectorSetup(doc Document, reads []ReadResult) (InjectorSetup, error) {
	v := documentValues(doc)
	if v["Generale.Centralina"] != "MODELLO_2568D" {
		return InjectorSetup{}, fmt.Errorf("injector presets are unavailable for this ECU")
	}
	f1, e1 := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	f2, e2 := strconv.ParseUint(v["Generale.Flag2"], 10, 16)
	if e1 != nil || e2 != nil || !ordinaryFlag1(f1) || !ordinaryFlag2(f2) {
		return InjectorSetup{}, fmt.Errorf("injector preset profile is not supported")
	}
	count, ce := strconv.Atoi(v["Arricchimento.TipoIniezione"])
	if ce != nil {
		return InjectorSetup{}, fmt.Errorf("invalid engine cylinder count")
	}
	switch count + 1 {
	case 3, 4, 5, 6, 8:
	default:
		return InjectorSetup{}, fmt.Errorf("injector presets are unavailable for this cylinder encoding")
	}
	grid, e := ReadCalibrationMap(doc, reads)
	if e != nil {
		return InjectorSetup{}, e
	}
	if len(grid.RPM) != 12 || len(grid.PetrolMS) != 12 || v["Temperatura.TipoSensoreTemperaturaGas"] != "0" {
		return InjectorSetup{}, fmt.Errorf("injector preset profile is not supported")
	}
	offset, oe := strconv.ParseInt(v["Generale.OffsetDiff"], 10, 16)
	slope, se := strconv.ParseInt(v["Generale.PendenzaDiff"], 10, 16)
	if oe != nil || se != nil {
		return InjectorSetup{}, fmt.Errorf("invalid pressure sensor calibration")
	}
	if offset == -108 && slope == 542 {
		return InjectorSetup{}, fmt.Errorf("injector presets require an unsupported pressure sensor profile")
	}
	code, e := strconv.Atoi(v["Iniezione.TipoIniettoreSoftware"])
	if e != nil || code < 0 || code > 255 {
		return InjectorSetup{}, fmt.Errorf("invalid injector type")
	}
	if reads != nil {
		rr := restoreReads(reads)
		if !rr[Query{52, -1, -1, false}].Available || !rr[Query{3, -1, -1, true}].Available || !rr[Query{134, -1, -1, false}].Available || !rr[Query{120, -1, -1, true}].Available || len(rr[Query{120, -1, -1, true}].Data) != 12 {
			return InjectorSetup{}, fmt.Errorf("injector preset profile is unavailable from this ECU")
		}
		r := rr[Query{148, -1, -1, true}]
		if !r.Available || len(r.Data) != 2 {
			return InjectorSetup{}, fmt.Errorf("injector type is unavailable from this ECU")
		}
		// Presets reset the extra stored row as well as the displayed grid.
		if !rr[Query{84, 12, -1, true}].Available {
			return InjectorSetup{}, fmt.Errorf("complete injector map is unavailable from this ECU")
		}
	}
	m, e := injectorPresets()
	if e != nil {
		return InjectorSetup{}, e
	}
	s := InjectorSetup{Code: code, Name: InjectorTypeName(code), Options: []InjectorOption{}}
	flags, err := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	flag2, e2 := strconv.ParseUint(v["Generale.Flag2"], 10, 16)
	if err != nil || e2 != nil || flags & ^uint64(0x1800) != 0x2480 || flag2 & ^uint64(8) != 0x81 {
		// MAP profile reads are established independently of the thirty native
		// preset reset sequences. Keep the fitted type visible, but do not widen
		// that write capability without corresponding reset evidence. This also
		// retains the original two diagnosis states when petrol-mode read
		// compatibility is expanded independently of preset execution.
		return s, nil
	}
	for _, p := range m.Presets {
		s.Options = append(s.Options, p.InjectorOption)
	}
	return s, nil
}

// EditInjectorPreset stages the entire established native reset, including K
// tables and electrical/timing values. Host vehicle identity and notes remain
// intact. It cannot write an ECU; full comparison gates every eventual load.
func EditInjectorPreset(data []byte, code int) ([]byte, error) {
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	before, e := ReadInjectorSetup(doc, nil)
	if e != nil {
		return nil, e
	}
	m, e := injectorPresets()
	if e != nil {
		return nil, e
	}
	var preset *injectorPreset
	for i := range m.Presets {
		if m.Presets[i].Code == code {
			preset = &m.Presets[i]
			break
		}
	}
	if preset == nil {
		return nil, fmt.Errorf("choose a supported injector type")
	}
	if before.Code == code {
		return EncodeDocument(doc)
	}
	if len(before.Options) == 0 {
		return nil, fmt.Errorf("injector preset changes are unavailable for this pressure mode")
	}
	changes := map[string]string{}
	for k, v := range m.Common {
		changes[k] = v
	}
	for k, v := range preset.Values {
		changes[k] = v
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
		return nil, fmt.Errorf("injector preset settings are missing from this file")
	}
	return EncodeDocument(doc)
}
