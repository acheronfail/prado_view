package config

import (
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
)

// PressureSetup is the ordinary legacy differential-pressure table. Axis entries
// are millibar; signed correction words are hundredths of a percent.
type PressureSetup struct {
	Sensor      *PressureSensorSetup `json:"sensor,omitempty"`
	MAP         *MAPPresence         `json:"map_sensor,omitempty"`
	Low         int                  `json:"low_mbar"`
	Working     int                  `json:"working_mbar"`
	WorkingMin  int                  `json:"working_min_mbar"`
	WorkingMax  int                  `json:"working_max_mbar"`
	Axis        []int                `json:"axis_mbar"`
	Corrections []int                `json:"corrections_raw"`
}

func ReadPressureSetup(doc Document, reads []ReadResult) (PressureSetup, error) {
	v := documentValues(doc)
	flags, e := strconv.Atoi(v["Generale.Flag1"])
	if e != nil || !ordinaryFlag1(uint64(flags)) || !ordinaryFlag2Text(v["Generale.Flag2"]) || v["Generale.Centralina"] != "MODELLO_2568D" || v["PressioneDifferenziale.CoeffPressDiffByte"] != "0" {
		return PressureSetup{}, fmt.Errorf("pressure correction profile is not supported")
	}
	s := PressureSetup{Axis: make([]int, 15), Corrections: make([]int, 15)}
	for i := 0; i < 15; i++ {
		n, e := strconv.Atoi(v[fmt.Sprintf("PressioneDifferenziale.RifPressDiff%d", i)])
		if e != nil || n <= 0 || n > 65535 || (i > 0 && n <= s.Axis[i-1]) {
			return PressureSetup{}, fmt.Errorf("invalid pressure correction axis")
		}
		s.Axis[i] = n
		c, e := strconv.Atoi(v[fmt.Sprintf("PressioneDifferenziale.CoeffPressDiff%d", i)])
		if e != nil || c < -32768 || c > 32767 {
			return PressureSetup{}, fmt.Errorf("invalid pressure correction value")
		}
		s.Corrections[i] = c
	}
	s.Low = s.Axis[0]
	s.Working = s.Axis[11]
	s.WorkingMin = s.Axis[10] + 1
	s.WorkingMax = s.Axis[12] - 1
	if reads != nil {
		rr := restoreReads(reads)
		for q, size := range map[Query]int{{3, -1, -1, true}: 4, {123, -1, -1, true}: 30, {124, -1, -1, true}: 30} {
			r := rr[q]
			if !r.Available || len(r.Data) != size {
				return PressureSetup{}, fmt.Errorf("pressure settings are unavailable from this ECU")
			}
		}
		actualFlags := rr[Query{3, -1, -1, true}].Data
		if binary.LittleEndian.Uint16(actualFlags)&^uint16(0x1800) != uint16(flags)&^uint16(0x1800) || !ordinaryFlag2(uint64(binary.LittleEndian.Uint16(actualFlags[2:]))) {
			return PressureSetup{}, fmt.Errorf("pressure capability evidence changed")
		}
		for i := range s.Axis {
			if int(binary.LittleEndian.Uint16(rr[Query{123, -1, -1, true}].Data[2*i:])) != s.Axis[i] || int(int16(binary.LittleEndian.Uint16(rr[Query{124, -1, -1, true}].Data[2*i:]))) != s.Corrections[i] {
				return PressureSetup{}, fmt.Errorf("pressure curve evidence changed")
			}
		}
	}
	if mapSensor, err := ReadMAPPresence(doc, reads); err == nil {
		s.MAP = &mapSensor
	}
	if sensor, err := ReadPressureSensor(doc, reads); err == nil {
		s.Sensor = &sensor
	}
	return s, nil
}

// nativePressureCurve mirrors 47b5cf and setters 506394/50622c. Explicit
// float64 temporaries retain the native 53-bit operation order (no fused ops).
func nativePressureCurve(low, working int) (axis, corrections []int) {
	l, n := float64(low)/1000, float64(working)/1000
	upper := float64(n - .95)
	upper = float64(upper * 1.176470588235294)
	upper = float64(upper + 1.1)
	axis = make([]int, 15)
	corrections = make([]int, 15)
	for i := range axis {
		var pressure float64
		switch {
		case i == 0:
			pressure = l
		case i == 11:
			pressure = n
		case i == 14:
			pressure = upper
		case i < 11:
			pressure = float64(n - l)
			pressure = float64(pressure * float64(i))
			pressure = float64(pressure / 11)
			pressure = float64(pressure + l)
		default:
			pressure = float64(upper - n)
			pressure = float64(pressure * float64(i-11))
			pressure = float64(pressure / 3)
			pressure = float64(pressure + n)
		}
		axis[i] = int(float64(pressure * 1000))
		correction := float64(1 - math.Sqrt(float64(pressure/n)))
		correction = float64(correction * 125)
		correction = math.Max(-99.9, math.Min(99.9, correction))
		corrections[i] = int(float64(correction * 100))
	}
	return
}

// EditPressureSetup stages the dependent curve without communicating with an ECU.
// A no-op preserves custom corrections rather than resetting them.
func EditPressureSetup(data []byte, low int) ([]byte, error) {
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	before, e := ReadPressureSetup(doc, nil)
	if e != nil {
		return nil, e
	}
	if low == before.Low {
		return EncodeDocument(doc)
	}
	if low < 400 || low > 2000 || low%5 != 0 {
		return nil, fmt.Errorf("choose low pressure from 0.400 to 2.000 bar in 0.005 bar steps")
	}
	if low >= before.Working {
		return nil, fmt.Errorf("low pressure must be below working pressure")
	}
	axis, corrections := nativePressureCurve(low, before.Working)
	changes := map[string]string{"Generale.Ufficiale": "0"}
	for i := range axis {
		if axis[i] <= 0 || axis[i] > 65535 || (i > 0 && axis[i] <= axis[i-1]) {
			return nil, fmt.Errorf("these settings do not produce an increasing pressure axis")
		}
		changes[fmt.Sprintf("PressioneDifferenziale.RifPressDiff%d", i)] = strconv.Itoa(axis[i])
		changes[fmt.Sprintf("PressioneDifferenziale.CoeffPressDiff%d", i)] = strconv.Itoa(corrections[i])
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
		return nil, fmt.Errorf("pressure settings are missing from the configuration")
	}
	return EncodeDocument(doc)
}

// Native pressure-axis setter506394 multiplies the binary floating-point bar
// input by1000 and truncates. Keep its operation sequence for stored-value previews.
func nativePressureAxisValue(mbar int) int {
	pressure := float64(mbar) / 1000
	return int(float64(pressure * 1000))
}

type PressureEdit struct {
	Low     *int
	Working *int
	MAP     *bool
}

// EditPressureSettings follows the native axis edit for working pressure before
// applying an optional low-threshold handler. Working-only edits preserve every
// correction; a changed low threshold regenerates the native curve afterwards.
func EditPressureSettings(data []byte, edit PressureEdit) ([]byte, error) {
	if edit.Low == nil && edit.Working == nil && edit.MAP == nil {
		return nil, fmt.Errorf("choose a pressure change")
	}
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	before, e := ReadPressureSetup(doc, nil)
	if e != nil {
		return nil, e
	}
	result := append([]byte(nil), data...)
	if edit.Working != nil && *edit.Working != before.Working {
		requested := *edit.Working
		if requested <= before.Axis[10] || requested >= before.Axis[12] {
			return nil, fmt.Errorf("working pressure must be between %.3f and %.3f bar", float64(before.Axis[10])/1000, float64(before.Axis[12])/1000)
		}
		stored := nativePressureAxisValue(requested)
		if stored <= before.Axis[10] || stored >= before.Axis[12] {
			return nil, fmt.Errorf("stored working pressure must remain strictly between neighbouring pressure points")
		}
		if stored != before.Working {
			found := false
			official := false
			for i := range doc {
				for j := range doc[i].Entries {
					entry := &doc[i].Entries[j]
					key := doc[i].Name + "." + entry.Key
					if key == "PressioneDifferenziale.RifPressDiff11" {
						entry.Value = strconv.Itoa(stored)
						found = true
					}
					if key == "Generale.Ufficiale" {
						entry.Value = "0"
						official = true
					}
				}
			}
			if !found || !official {
				return nil, fmt.Errorf("pressure settings are missing")
			}
			result, e = EncodeDocument(doc)
			if e != nil {
				return nil, e
			}
		}
	}
	if edit.Low != nil {
		result, e = EditPressureSetup(result, *edit.Low)
		if e != nil {
			return nil, e
		}
	}
	if edit.MAP != nil {
		return EditMAPPresence(result, *edit.MAP)
	}
	return result, nil
}
