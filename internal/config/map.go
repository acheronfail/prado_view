package config

import (
	"fmt"
	"strconv"
)

// CalibrationMap is the displayed K grid, not every stored row. The native
// grid has NumeroRighe/Colonne cells plus headers; its extra stored row is kept
// in the complete document and never included in displayed-cell edits.
type CalibrationMap struct {
	RPM       []int     `json:"rpm"`
	PetrolMS  []float64 `json:"petrol_ms"`
	PetrolRaw []int     `json:"petrol_raw"`
	Values    [][]int   `json:"values"`
	Editable  bool      `json:"editable"`
	Reason    string    `json:"reason,omitempty"`
	Timebase  uint16    `json:"timebase"`
}
type MapCellEdit struct {
	Row    int `json:"row"`
	Column int `json:"column"`
	Value  int `json:"value"`
}

// ReadCalibrationMap uses the same 2560 timebase/profile established by the
// native exporter. Nil reads means a saved file, never a live availability claim.
func ReadCalibrationMap(doc Document, reads []ReadResult) (CalibrationMap, error) {
	values := documentValues(doc)
	integer := func(section, key string, min, max int) (int, error) {
		n, e := strconv.Atoi(values[section+"."+key])
		if e != nil || n < min || n > max {
			return 0, fmt.Errorf("invalid calibration map %s", key)
		}
		return n, nil
	}
	flag, e := integer("Generale", "Flag1", 0, 65535)
	if e != nil {
		return CalibrationMap{}, e
	}
	flag2, e := integer("Generale", "Flag2", 0, 65535)
	if e != nil {
		return CalibrationMap{}, e
	}
	extended := !ordinaryFlag1(uint64(flag)) || !ordinaryFlag2(uint64(flag2))
	if extended {
		if e := strategyProfile(doc); e != nil {
			return CalibrationMap{}, fmt.Errorf("calibration map timing profile is not supported")
		}
		if _, e := ReadInjectionStrategy(doc, reads); e != nil {
			return CalibrationMap{}, e
		}
	}
	rows, e := integer("MappaCoefficientiK", "NumeroRighe", 2, 12)
	if e != nil {
		return CalibrationMap{}, e
	}
	columns, e := integer("MappaCoefficientiK", "NumeroColonne", 2, 12)
	if e != nil {
		return CalibrationMap{}, e
	}
	result := CalibrationMap{Timebase: 2560, Editable: !extended, Values: make([][]int, rows)}
	if extended {
		result.Reason = "Map editing is unavailable for this injection strategy."
	}
	for c := 0; c < columns; c++ {
		n, e := integer("RiferimentiGiriK", fmt.Sprintf("RifGiriK%d", c), 1, 32767)
		if e != nil {
			return result, e
		}
		if c > 0 && n <= result.RPM[c-1] {
			return result, fmt.Errorf("calibration map RPM axis must increase")
		}
		result.RPM = append(result.RPM, n)
	}
	for r := 0; r < rows; r++ {
		n, e := integer("RiferimentiTempiK", fmt.Sprintf("RifTempiK%d", r), 0, 32767)
		if e != nil {
			return result, e
		}
		if r > 0 && n <= result.PetrolRaw[r-1] {
			return result, fmt.Errorf("calibration map timing axis must increase")
		}
		result.PetrolRaw = append(result.PetrolRaw, n)
		result.PetrolMS = append(result.PetrolMS, float64(n)*float64(result.Timebase)/1e6)
		result.Values[r] = make([]int, columns)
		for c := 0; c < columns; c++ {
			n, e := integer("MappaCoefficientiK", fmt.Sprintf("MappaK%d_%d", r, c), 0, 255)
			if e != nil {
				return result, e
			}
			result.Values[r][c] = n
		}
	}
	if reads != nil {
		rr := restoreReads(reads)
		for _, q := range []Query{{55, -1, -1, true}, {61, -1, -1, true}} {
			if !rr[q].Available {
				return result, fmt.Errorf("calibration map axes are unavailable from this ECU")
			}
		}
		for r := 0; r < rows; r++ {
			if !rr[Query{84, r, -1, true}].Available {
				return result, fmt.Errorf("calibration map is unavailable from this ECU")
			}
		}
	}
	return result, nil
}

// EditCalibrationMap stages a complete file. It does no serial I/O and changes
// only explicitly addressed visible cells, preserving axes, padding and metadata.
func EditCalibrationMap(data []byte, edits []MapCellEdit) ([]byte, error) {
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	grid, e := ReadCalibrationMap(doc, nil)
	if e != nil {
		return nil, e
	}
	if !grid.Editable {
		return nil, fmt.Errorf("%s", grid.Reason)
	}
	if len(edits) == 0 || len(edits) > len(grid.RPM)*len(grid.PetrolMS) {
		return nil, fmt.Errorf("choose calibration map cells to edit")
	}
	changes := map[string]int{}
	for _, edit := range edits {
		if edit.Row < 0 || edit.Row >= len(grid.Values) || edit.Column < 0 || edit.Column >= len(grid.RPM) || edit.Value < 0 || edit.Value > 255 {
			return nil, fmt.Errorf("calibration map cell is outside its range")
		}
		key := fmt.Sprintf("MappaK%d_%d", edit.Row, edit.Column)
		if _, ok := changes[key]; ok {
			return nil, fmt.Errorf("duplicate calibration map cell")
		}
		changes[key] = edit.Value
	}
	for i := range doc {
		if doc[i].Name != "MappaCoefficientiK" {
			continue
		}
		for j := range doc[i].Entries {
			entry := &doc[i].Entries[j]
			if n, ok := changes[entry.Key]; ok {
				entry.Value = strconv.Itoa(n)
				delete(changes, entry.Key)
			}
		}
	}
	if len(changes) > 0 {
		return nil, fmt.Errorf("calibration map cell missing from file")
	}
	return EncodeDocument(doc)
}
