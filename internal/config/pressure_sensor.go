package config

import (
	"bytes"
	"fmt"
	"strconv"
)

// Codes are local preset identities, not ECU selector bytes. AEB derives the
// selection from the differential calibration pair in native vector120.
type PressureSensorOption struct {
	Code int    `json:"code"`
	Name string `json:"name"`
}
type PressureSensorSetup struct {
	PressureSensorOption
	Offset    int                    `json:"offset_mbar"`
	Slope     int                    `json:"slope_mbar_v"`
	MAPOffset int                    `json:"map_offset_mbar"`
	MAPSlope  int                    `json:"map_slope_mbar_v"`
	Options   []PressureSensorOption `json:"options"`
}
type pressurePreset struct {
	name          string
	offset, slope int
	reducer       byte
}

var pressurePresets = []pressurePreset{
	{"AEB013", -108, 542, 0}, {"AEB025", 35, 826, 0}, {"AEB5P5", 30, 1152, 0},
	{"Valtek Type 97", 125, 750, 2}, {"AEB030", 556, 2222, 0},
	{"SENSATA 7 bar", -937, 2875, 5}, {"SENSATA 3 bar", 0, 1000, 5},
}

func ReadPressureSensor(doc Document, reads []ReadResult) (PressureSensorSetup, error) {
	flags, flag2, calibration, err := mapPressureCalibration(doc)
	if err != nil {
		return PressureSensorSetup{}, err
	}
	if _, err = ReadMAPPresence(doc, reads); err != nil {
		return PressureSensorSetup{}, err
	}
	out := PressureSensorSetup{PressureSensorOption: PressureSensorOption{-1, "Custom"}, Offset: calibration[4], Slope: calibration[5], MAPOffset: calibration[2], MAPSlope: calibration[3]}
	for i, p := range pressurePresets {
		if calibration[4] == p.offset && calibration[5] == p.slope {
			out.PressureSensorOption = PressureSensorOption{i, p.name}
		}
	}
	// Readback is useful even if the coupled temperature profile is unavailable.
	base := flags &^ uint64(0x1800)
	audited := (base == 9344 || base == 1152 || base == 1168) && (flag2&^gasTemperatureChangeoverMask == 129 || flag2&^gasTemperatureChangeoverMask == 137)
	if _, err = ReadSensorSetup(doc, reads); err == nil && audited {
		for i, p := range pressurePresets[:3] {
			out.Options = append(out.Options, PressureSensorOption{i, p.name})
		}
	}
	return out, nil
}

// EditPressureSensor stages native471274's calibration, flag and reducer-curve
// changes. Same-preset requests preserve custom settings without re-quantising.
func EditPressureSensor(data []byte, code int) ([]byte, error) {
	if code < 0 || code > 2 {
		return nil, fmt.Errorf("choose AEB013, AEB025 or AEB5P5")
	}
	return editPressurePreset(data, code)
}
func editPressurePreset(data []byte, code int) ([]byte, error) {
	if code < 0 || code >= len(pressurePresets) {
		return nil, fmt.Errorf("choose a supported pressure sensor")
	}
	doc, err := OpenDocument(data)
	if err != nil {
		return nil, err
	}
	current, err := ReadPressureSensor(doc, nil)
	if err != nil {
		return nil, err
	}
	if len(current.Options) == 0 {
		return nil, fmt.Errorf("pressure sensor migration is unavailable for this profile")
	}
	if current.Code == code {
		return bytes.Clone(data), nil
	}
	preset := pressurePresets[code]
	// Canonical migration preserves engineering values, including component raw
	// dependencies. The reviewed complete loader independently checks live sources.
	target, err := EditSensorSetup(data, "reducer", preset.reducer)
	if err != nil {
		return nil, err
	}
	doc, err = OpenDocument(target)
	if err != nil {
		return nil, err
	}
	flags, _, _, err := mapPressureCalibration(doc)
	if err != nil {
		return nil, err
	}
	mode := uint64(0x2000)
	if code == 0 {
		mode = 0x10
	}
	changes := map[string]string{
		"Generale.Flag1":      strconv.FormatUint(flags&^mapModeMask|mode, 10),
		"Generale.OffsetDiff": strconv.Itoa(preset.offset), "Generale.PendenzaDiff": strconv.Itoa(preset.slope),
		"Generale.OffsetMapEsterno": "100", "Generale.PendenzaMapEsterno": "500", "Generale.Ufficiale": "0",
	}
	for i := range doc {
		for j := range doc[i].Entries {
			e := &doc[i].Entries[j]
			key := doc[i].Name + "." + e.Key
			if value, ok := changes[key]; ok {
				e.Value = value
				delete(changes, key)
			}
		}
	}
	if len(changes) != 0 {
		return nil, fmt.Errorf("pressure sensor dependencies are incomplete")
	}
	return EncodeDocument(doc)
}

// The complete-file loader restores supplied calibration and mode together. The
// pressure selector and MAP checkbox intentionally produce different mode bits
// for some presets. Preserve either audited mode when returning a preset/custom
// backup; this does not relax flag-only MAP checkbox validation.
func pressureCalibrationRestorePair(before, after Document, reads []ReadResult) bool {
	a, ea := ReadPressureSensor(before, reads)
	b, eb := ReadPressureSensor(after, nil)
	if ea != nil || eb != nil || len(a.Options) == 0 || len(b.Options) == 0 || a.Code < 0 && b.Code < 0 {
		return false
	}
	av, bv := documentValues(before), documentValues(after)
	for _, key := range pressureCalibrationKeys {
		if av["Generale."+key] != bv["Generale."+key] {
			return true
		}
	}
	return false
}
