package config

import (
	"bytes"
	"fmt"
	"strconv"
)

type LevelSensorOption struct {
	Code     byte   `json:"code"`
	Name     string `json:"name"`
	Custom   bool   `json:"custom"`
	Defaults []int  `json:"defaults,omitempty"`
}
type LevelSensor struct {
	FullTank   *FullTankRecognition `json:"full_tank,omitempty"`
	References *LevelRange          `json:"references,omitempty"`
	Code       byte                 `json:"code"`
	Name       string               `json:"name"`
	Thresholds [4]int               `json:"thresholds"`
	Custom     bool                 `json:"custom"`
	CanEdit    bool                 `json:"can_edit"`
	Options    []LevelSensorOption  `json:"options"`
}
type LevelSensorEdit struct {
	FullTank   *bool       `json:"full_tank,omitempty"`
	Range      *LevelRange `json:"range,omitempty"`
	Sensor     *int        `json:"sensor,omitempty"`
	Reset      bool        `json:"reset,omitempty"`
	Thresholds []int       `json:"thresholds,omitempty"`
}

// This is the installed DLL's model38 list, not all19 generic selector IDs.
// CARTESIO additionally requires194 byte8 bit4. Defaults are native displayed
// counts; the inverse scale is applied before writing the saved raw vector.
func levelSensorOptions(cartesio bool) []LevelSensorOption {
	options := []LevelSensorOption{{129, "AEB", false, []int{199, 140, 93, 39}}}
	if cartesio {
		options = append(options, LevelSensorOption{7, "CARTESIO", true, []int{51, 95, 140, 184}})
	}
	return append(options, LevelSensorOption{2, "0–90 ohm", false, []int{17, 44, 77, 100}}, LevelSensorOption{4, "Non-standard", true, nil}, LevelSensorOption{131, "Non-standard inverted", true, nil})
}
func levelSensorOption(code byte) (LevelSensorOption, bool) {
	for _, o := range levelSensorOptions(true) {
		if o.Code == code {
			return o, true
		}
	}
	return LevelSensorOption{}, false
}
func levelDisplay(code byte, raw int) int {
	if code&128 != 0 {
		return 255 - raw
	}
	return raw
}

func ReadLevelSensor(doc Document, reads []ReadResult) (LevelSensor, error) {
	var out LevelSensor
	if _, e := ReadSensorSetup(doc, reads); e != nil {
		return out, e
	}
	values := documentValues(doc)
	selector, e := strconv.ParseUint(values["SensoreDiLivello.TipoSensore"], 10, 8)
	if e != nil {
		return out, fmt.Errorf("level sensor selector is incomplete")
	}
	out.Code = byte(selector)
	raw := make([]byte, 4)
	for i := range raw {
		n, e := strconv.ParseUint(values[fmt.Sprintf("SensoreDiLivello.RifSensore%d", i)], 10, 8)
		if e != nil {
			return out, fmt.Errorf("level sensor thresholds are incomplete")
		}
		raw[i] = byte(n)
		out.Thresholds[i] = levelDisplay(out.Code, int(n))
	}
	cartesio := true
	if reads != nil {
		rr := restoreReads(reads)
		s, t, c := rr[Query{36, -1, -1, false}], rr[Query{37, -1, -1, true}], rr[Query{194, -1, -1, true}]
		if !s.Available || !bytes.Equal(s.Data, []byte{out.Code}) || !t.Available || !bytes.Equal(t.Data, raw) {
			return out, fmt.Errorf("level sensor data is unavailable or changed")
		}
		if c.Available && len(c.Data) != 30 {
			return out, fmt.Errorf("level sensor capability is malformed")
		}
		cartesio = c.Available && c.Data[8]&4 != 0
	}
	if reads != nil {
		reference := restoreReads(reads)[Query{18, -1, -1, false}]
		if reference.Available {
			refs, e := DecodeLevelRange(reference.Data)
			if e != nil {
				return out, e
			}
			out.References = &refs
		}
	}
	if full, e := ReadFullTankRecognition(doc, reads); e == nil {
		out.FullTank = &full
	}
	out.Options = levelSensorOptions(cartesio)
	option, known := levelSensorOption(out.Code)
	out.Name = "Other sensor"
	out.CanEdit = known && (out.Code != 7 || cartesio)
	if known {
		out.Name = option.Name
		out.Custom = option.Custom
	}
	return out, nil
}

// EditLevelSensor follows native selection/reset then optional Confirm. Selecting
// a preset resets its points; selecting a custom type retains stored raw points.
// Reset explicitly reapplies a current preset. Ordinary unchanged drafts do not.
func EditLevelSensor(data []byte, edit LevelSensorEdit) ([]byte, error) {
	if edit.Sensor == nil && !edit.Reset && edit.Thresholds == nil && edit.Range == nil && edit.FullTank == nil {
		return nil, fmt.Errorf("choose a level sensor change")
	}
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	before, e := ReadLevelSensor(doc, nil)
	if e != nil {
		return nil, e
	}
	if !before.CanEdit {
		return nil, fmt.Errorf("this level sensor profile is not supported")
	}
	code := before.Code
	if edit.Sensor != nil {
		if *edit.Sensor < 0 || *edit.Sensor > 255 {
			return nil, fmt.Errorf("choose a supported level sensor")
		}
		code = byte(*edit.Sensor)
	}
	option, known := levelSensorOption(code)
	if !known {
		return nil, fmt.Errorf("choose a supported level sensor")
	}
	points := before.Thresholds
	for i := range points {
		points[i] = levelDisplay(code, levelDisplay(before.Code, points[i]))
	}
	if edit.Reset || code != before.Code {
		if edit.Reset && len(option.Defaults) == 0 {
			return nil, fmt.Errorf("this sensor has no threshold preset")
		}
		if len(option.Defaults) == 4 {
			copy(points[:], option.Defaults)
		}
	}
	if edit.Range != nil {
		if edit.Thresholds != nil {
			return nil, fmt.Errorf("choose calculated or manual thresholds")
		}
		calculated, e := CalculateLevelThresholds(code, *edit.Range)
		if e != nil {
			return nil, e
		}
		edit.Thresholds = calculated[:]
	}

	if edit.Thresholds != nil {
		if len(edit.Thresholds) != 4 {
			return nil, fmt.Errorf("provide all four level thresholds")
		}
		changed := false
		for i, n := range edit.Thresholds {
			if n != points[i] {
				changed = true
			}
		}
		if changed {
			if !option.Custom {
				return nil, fmt.Errorf("this level sensor uses preset thresholds")
			}
			for i, n := range edit.Thresholds {
				if n < 0 || n > 255 {
					return nil, fmt.Errorf("level thresholds must be whole counts from 0 to 255")
				}
				if i > 0 && ((code&128 != 0 && edit.Thresholds[i-1] <= n) || (code&128 == 0 && edit.Thresholds[i-1] >= n)) {
					return nil, fmt.Errorf("level thresholds must follow the sensor direction")
				}
			}
			copy(points[:], edit.Thresholds)
		}
	}
	values := documentValues(doc)
	changes := map[string]string{"SensoreDiLivello.TipoSensore": strconv.Itoa(int(code))}
	for i, n := range points {
		changes[fmt.Sprintf("SensoreDiLivello.RifSensore%d", i)] = strconv.Itoa(levelDisplay(code, n))
	}
	if edit.FullTank != nil {
		if before.FullTank == nil || !before.FullTank.CanEdit {
			return nil, fmt.Errorf("full-tank recognition is unavailable")
		}
		flags, _ := strconv.ParseUint(values["Generale.Flag5"], 10, 16)
		flags &^= 4096
		if *edit.FullTank {
			flags |= 4096
		}
		changes["Generale.Flag5"] = strconv.FormatUint(flags, 10)
	}
	changed := false
	for key, value := range changes {
		if values[key] != value {
			changed = true
		}
	}
	if !changed {
		return bytes.Clone(data), nil
	}
	changes["Generale.Ufficiale"] = "0"
	for i := range doc {
		for j := range doc[i].Entries {
			entry := &doc[i].Entries[j]
			key := doc[i].Name + "." + entry.Key
			if v, ok := changes[key]; ok {
				entry.Value = v
				delete(changes, key)
			}
		}
	}
	if len(changes) != 0 {
		return nil, fmt.Errorf("level sensor fields are missing")
	}
	return EncodeDocument(doc)
}
