package config

import (
	"bytes"
	"fmt"
	"strconv"
)

type PressureSensorEdit struct {
	Preset      *int  `json:"preset,omitempty"`
	Offset      *int  `json:"offset_mbar,omitempty"`
	Slope       *int  `json:"slope_mbar_v,omitempty"`
	MAPStandard *bool `json:"map_standard,omitempty"`
	MAPOffset   *int  `json:"map_offset_mbar,omitempty"`
	MAPSlope    *int  `json:"map_slope_mbar_v,omitempty"`
}

// Native454cb4 uses the integer getter8c1a5c: trunc(value+0.5), including
// negative integers. Existing values are preserved unless deliberately edited.
func pressureCalibrationInteger(requested, current, low, high int) (int, error) {
	if requested == current {
		return current, nil
	}
	if requested < low || requested > high {
		return 0, fmt.Errorf("choose calibration from %d to %d in whole units", low, high)
	}
	if requested < 0 {
		return requested + 1, nil
	}
	return requested, nil
}
func EditPressureSensorSettings(data []byte, edit PressureSensorEdit) ([]byte, error) {
	if edit.Preset == nil && edit.Offset == nil && edit.Slope == nil && edit.MAPStandard == nil && edit.MAPOffset == nil && edit.MAPSlope == nil {
		return nil, fmt.Errorf("choose a pressure calibration change")
	}
	if edit.Preset != nil && (edit.Offset != nil || edit.Slope != nil) {
		return nil, fmt.Errorf("choose a preset or custom pressure calibration")
	}
	if edit.MAPStandard != nil && *edit.MAPStandard && (edit.MAPOffset != nil || edit.MAPSlope != nil) {
		return nil, fmt.Errorf("choose standard or custom MAP calibration")
	}
	result := bytes.Clone(data)
	var err error
	if edit.Preset != nil {
		result, err = EditPressureSensor(result, *edit.Preset)
		if err != nil {
			return nil, err
		}
	}
	doc, err := OpenDocument(result)
	if err != nil {
		return nil, err
	}
	setup, err := ReadPressureSensor(doc, nil)
	if err != nil {
		return nil, err
	}
	if len(setup.Options) == 0 {
		return nil, fmt.Errorf("pressure calibration is unavailable for this profile")
	}
	v := documentValues(doc)
	changes := map[string]string{}
	for _, f := range []struct {
		key       string
		requested *int
		low, high int
	}{
		{"OffsetDiff", edit.Offset, -2000, 2000}, {"PendenzaDiff", edit.Slope, 0, 3000},
		{"OffsetMapEsterno", edit.MAPOffset, -2000, 2000}, {"PendenzaMapEsterno", edit.MAPSlope, 0, 2000},
	} {
		if f.requested == nil {
			continue
		}
		current, e := strconv.Atoi(v["Generale."+f.key])
		if e != nil {
			return nil, e
		}
		stored, e := pressureCalibrationInteger(*f.requested, current, f.low, f.high)
		if e != nil {
			return nil, e
		}
		if stored != current {
			changes["Generale."+f.key] = strconv.Itoa(stored)
		}
	}
	if edit.MAPStandard != nil && *edit.MAPStandard {
		for key, value := range map[string]string{"OffsetMapEsterno": "100", "PendenzaMapEsterno": "500"} {
			if v["Generale."+key] != value {
				changes["Generale."+key] = value
			}
		}
	}
	if len(changes) == 0 {
		return result, nil
	}
	changes["Generale.Ufficiale"] = "0"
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
	if len(changes) > 0 {
		return nil, fmt.Errorf("pressure calibration dependencies are incomplete")
	}
	return EncodeDocument(doc)
}
