package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"strconv"
)

var manualLoadNames = [4]string{"Very low load", "Low load", "Medium load", "Maximum power"}

type ManualCorrections struct {
	Levels [4][2]int `json:"levels"`
	grid   [13][12]int
	slots  [4][4]int
}
type ManualCorrectionValues map[string]int

func (out *ManualCorrectionValues) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if e := json.Unmarshal(data, &fields); e != nil {
		return e
	}
	if len(fields) == 0 {
		return fmt.Errorf("choose manual corrections")
	}
	values := ManualCorrectionValues{}
	for key, b := range fields {
		if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
			return fmt.Errorf("corrections must be whole numbers")
		}
		var n int
		if e := json.Unmarshal(b, &n); e != nil {
			return e
		}
		values[key] = n
	}
	*out = values
	return nil
}

type ManualCorrectionEdit struct {
	Values ManualCorrectionValues `json:"values,omitempty"`
	Step   *int                   `json:"step,omitempty"`
}

func manualRegion(row, col int) int {
	group := row / 3
	if group > 3 {
		group = 3
	}
	side := 0
	if col > 0 {
		side = 1
	}
	return group*4 + side
}
func manualLevelKey(row, col int) string {
	return fmt.Sprintf("AutoTaratura.MappaCorrAutotaratura%d_%d", row, col)
}
func ReadManualCorrections(doc Document, reads []ReadResult) (ManualCorrections, error) {
	var out ManualCorrections
	v := documentValues(doc)
	f1, e1 := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	f2, e2 := strconv.ParseUint(v["Generale.Flag2"], 10, 16)
	if e1 != nil || e2 != nil || !ordinaryFlag1(f1) || !ordinaryFlag2(f2) || v["Generale.Centralina"] != "MODELLO_2568D" || v["MappaCoefficientiK.NumeroRighe"] != "12" || v["MappaCoefficientiK.NumeroColonne"] != "12" {
		return out, fmt.Errorf("manual correction profile is not supported")
	}
	rr := restoreReads(reads)
	if reads != nil {
		flags, clock := rr[Query{3, -1, -1, true}], rr[Query{121, -1, -1, false}]
		if !flags.Available || len(flags.Data) != 4 || uint64(binary.LittleEndian.Uint16(flags.Data))&^uint64(0x1800) != f1&^uint64(0x1800) || uint64(binary.LittleEndian.Uint16(flags.Data[2:])) != f2 || !clock.Available || len(clock.Data) != 2 || binary.LittleEndian.Uint16(clock.Data) != 2560 {
			return out, fmt.Errorf("manual correction profile evidence changed")
		}
	}
	read := func(key string, q Query, index, count, width int, signed bool) (int, error) {
		n, e := strconv.Atoi(v[key])
		if e != nil || signed && (n < -128 || n > 127) || !signed && (n < 0 || n > 255 && width == 1 || n > 65535) {
			return 0, fmt.Errorf("invalid manual correction parameter %s", key)
		}
		if reads != nil {
			r := rr[q]
			if !r.Available || len(r.Data) != count*width {
				return 0, fmt.Errorf("manual corrections require complete matching map and level reads")
			}
			actual := int(r.Data[index*width])
			if signed {
				actual = int(int8(r.Data[index]))
			} else if width == 2 {
				actual = int(binary.LittleEndian.Uint16(r.Data[index*2:]))
			}
			if actual != n {
				return 0, fmt.Errorf("manual correction parameter evidence changed")
			}
		}
		return n, nil
	}
	for i := 0; i < 12; i++ {
		for _, axis := range []struct {
			section, key string
			record       uint16
		}{{"RiferimentiGiriK", "RifGiriK", 61}, {"RiferimentiTempiK", "RifTempiK", 55}} {
			if _, e := read(fmt.Sprintf("%s.%s%d", axis.section, axis.key, i), Query{axis.record, -1, -1, true}, i, 12, 2, false); e != nil {
				return out, e
			}
		}
	}
	for row := range out.grid {
		for col := range out.grid[row] {
			n, e := read(fmt.Sprintf("MappaCoefficientiK.MappaK%d_%d", row, col), Query{84, row, -1, true}, col, 12, 1, false)
			if e != nil {
				return out, e
			}
			out.grid[row][col] = n
		}
	}
	for row := range out.slots {
		for col := range out.slots[row] {
			n, e := read(manualLevelKey(row, col), Query{149, row, -1, true}, col, 4, 1, true)
			if e != nil {
				return out, e
			}
			out.slots[row][col] = n
			if col < 2 {
				out.Levels[row][col] = n
			}
		}
	}
	return out, nil
}

// Native saturation skips individual K cells; applying the opposite delta is
// not an undo. The last stored row participates even though it is not displayed.
func (m *ManualCorrections) adjust(row, col, delta int) {
	for r := range m.grid {
		for c := range m.grid[r] {
			next := m.grid[r][c] + delta
			if manualRegion(r, c) == row*4+col && next >= 0 && next <= 255 {
				m.grid[r][c] = next
			}
		}
	}
	next := m.slots[row][col] + delta
	if next < -128 {
		next = -128
	}
	if next > 127 {
		next = 127
	}
	m.slots[row][col] = next
	m.Levels[row][col] = next
}
func EditManualCorrections(data []byte, edit ManualCorrectionEdit) ([]byte, error) {
	if edit.Step == nil && len(edit.Values) == 0 || edit.Step != nil && len(edit.Values) > 0 {
		return nil, fmt.Errorf("choose correction levels or a whole-table step")
	}
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	before, e := ReadManualCorrections(doc, nil)
	if e != nil {
		return nil, e
	}
	after := before
	if edit.Step != nil {
		delta := *edit.Step
		if delta != -5 && delta != 5 {
			return nil, fmt.Errorf("choose a correction step of −5 or +5")
		}
		for row := 0; row < 4; row++ {
			for col := 0; col < 2; col++ {
				level := after.Levels[row][col]
				if delta < 0 && level > -50 || delta > 0 && level < 50 {
					after.adjust(row, col, delta)
				}
			}
		}
	} else {
		for id, value := range edit.Values {
			found := false
			for row := 0; row < 4; row++ {
				for col := 0; col < 2; col++ {
					if id == fmt.Sprintf("%d:%d", row, col) {
						found = true
						if value == after.Levels[row][col] {
							continue
						}
						if value < -50 || value > 50 {
							return nil, fmt.Errorf("choose corrections from −50 to 50")
						}
						after.adjust(row, col, value-after.Levels[row][col])
					}
				}
			}
			if !found {
				return nil, fmt.Errorf("unknown correction region %q", id)
			}
		}
	}
	changes := map[string]string{}
	for row := range before.grid {
		for col := range before.grid[row] {
			if before.grid[row][col] != after.grid[row][col] {
				changes[fmt.Sprintf("MappaCoefficientiK.MappaK%d_%d", row, col)] = strconv.Itoa(after.grid[row][col])
			}
		}
	}
	for row := 0; row < 4; row++ {
		for col := 0; col < 2; col++ {
			if before.Levels[row][col] != after.Levels[row][col] {
				changes[manualLevelKey(row, col)] = strconv.Itoa(after.Levels[row][col])
			}
		}
	}
	if len(changes) == 0 {
		return bytes.Clone(data), nil
	}
	changes["Generale.Ufficiale"] = "0"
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
		return nil, fmt.Errorf("manual correction fields are missing")
	}
	return EncodeDocument(doc)
}
func manualCorrectionKey(key string) bool {
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			if key == manualLevelKey(row, col) {
				return true
			}
		}
	}
	return false
}
func describeManualCorrection(d *Difference, key string, before, after ManualCorrections, valid bool) {
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			if key == manualLevelKey(row, col) {
				if col < 2 {
					side := "Idle"
					if col == 1 {
						side = "Off idle"
					}
					d.Label = "Manual K correction · " + manualLoadNames[row] + " · " + side
				} else {
					d.Label = fmt.Sprintf("Stored correction · row %d · column %d", row+1, col+1)
				}
				d.Supported = d.Supported && valid
				if valid {
					d.Before = fmt.Sprintf("%+d", before.slots[row][col])
					d.After = fmt.Sprintf("%+d", after.slots[row][col])
				} else {
					d.Detail = "Manual corrections require complete matching map, level and axis reads."
				}
				return
			}
		}
	}
}
