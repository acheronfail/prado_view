package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

// CorrectionMap is AEB's DrawGridAdatta: twelve time rows and six RPM
// columns. It is separate from K, the advanced-calibration difference table,
// and the petrol contribution table. Values are displayed as signed integers;
// no firmware fuelling percentage or interpolation model is inferred.
type CorrectionMap struct {
	Editable  bool      `json:"editable"`
	RPM       []int     `json:"rpm"`
	PetrolMS  []float64 `json:"petrol_ms"`
	PetrolRaw []int     `json:"petrol_raw"`
	Values    [][]int   `json:"values"`
}

// Nil reads permits saved-file inspection. For an ECU snapshot, require every
// row and shared axis to match positive reads, never exporter default values.
func ReadCorrectionMap(doc Document, reads []ReadResult) (CorrectionMap, error) {
	return readCorrectionMap(doc, reads, true)
}

// Complete-backup restore checks raw evidence independently of display/editor
// axis constraints, retaining custom values and unusual original axes exactly.
func readCorrectionMap(doc Document, reads []ReadResult, display bool) (CorrectionMap, error) {
	if e := mapAxisEvidence(doc, reads); e != nil {
		return CorrectionMap{}, e
	}
	v := documentValues(doc)
	result := CorrectionMap{Editable: true, Values: make([][]int, 12)}
	rpm := make([]int, 12)
	for i := range rpm {
		rpm[i], _ = strconv.Atoi(v[fmt.Sprintf("RiferimentiGiriK.RifGiriK%d", i)])
		if display && (rpm[i] <= 0 || (i > 0 && rpm[i] <= rpm[i-1])) {
			return CorrectionMap{}, fmt.Errorf("correction map RPM axis must increase")
		}
	}
	for c := 0; c < 6; c++ {
		// DrawGridAdattaDrawCell adds adjacent RPM points, then SHR 1.
		result.RPM = append(result.RPM, (rpm[c*2]+rpm[c*2+1])/2)
	}
	rr := restoreReads(reads)
	for row := range result.Values {
		n, _ := strconv.Atoi(v[fmt.Sprintf("RiferimentiTempiK.RifTempiK%d", row)])
		if display && row > 0 && n <= result.PetrolRaw[row-1] {
			return CorrectionMap{}, fmt.Errorf("correction map time axis must increase")
		}
		result.PetrolRaw = append(result.PetrolRaw, n)
		result.PetrolMS = append(result.PetrolMS, float64(n)*2560/1e6)
		read := rr[Query{235, row, -1, true}]
		if reads != nil && (!read.Available || len(read.Data) != 6) {
			return CorrectionMap{}, fmt.Errorf("correction map requires all twelve complete ECU rows")
		}
		result.Values[row] = make([]int, 6)
		for c := range result.Values[row] {
			n, e := strconv.Atoi(v[fmt.Sprintf("Sez0005.Prt0003%d_%d", row, c)])
			if e != nil || n < -128 || n > 127 {
				return CorrectionMap{}, fmt.Errorf("invalid signed correction map value")
			}
			if reads != nil && int(int8(read.Data[c])) != n {
				return CorrectionMap{}, fmt.Errorf("correction map read does not match the snapshot")
			}
			result.Values[row][c] = n
		}
	}
	return result, nil
}

// CorrectionMapValues contains final staged cell values. The UI's native-backed
// selection operations are reduced to these explicit, independently reviewed
// assignments. No serial I/O occurs here.
type CorrectionMapValues map[string]int

func (out *CorrectionMapValues) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if e := json.Unmarshal(data, &raw); e != nil {
		return e
	}
	values := CorrectionMapValues{}
	for key, b := range raw {
		if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
			return fmt.Errorf("choose whole correction values")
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
func EditCorrectionMap(data []byte, edits CorrectionMapValues) ([]byte, error) {
	if len(edits) == 0 || len(edits) > 72 {
		return nil, fmt.Errorf("choose correction map cells")
	}
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	before, e := ReadCorrectionMap(doc, nil)
	if e != nil {
		return nil, e
	}
	changes := map[string]string{}
	for id, value := range edits {
		found := false
		for r := 0; r < 12; r++ {
			for c := 0; c < 6; c++ {
				if id != fmt.Sprintf("%d:%d", r, c) {
					continue
				}
				found = true
				if value == before.Values[r][c] {
					continue
				}
				if value < -50 || value > 50 {
					return nil, fmt.Errorf("choose correction values from −50 to 50")
				}
				changes[fmt.Sprintf("Sez0005.Prt0003%d_%d", r, c)] = strconv.Itoa(value)
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown correction map cell %q", id)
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
		return nil, fmt.Errorf("correction map fields are missing")
	}
	return EncodeDocument(doc)
}
func correctionMapKey(key string) bool {
	for row := 0; row < 12; row++ {
		for c := 0; c < 6; c++ {
			if key == fmt.Sprintf("Sez0005.Prt0003%d_%d", row, c) {
				return true
			}
		}
	}
	return false
}
func describeCorrectionMap(d *Difference, key string, before, after CorrectionMap, valid bool) {
	if !correctionMapKey(key) {
		return
	}
	for row := 0; row < 12; row++ {
		for c := 0; c < 6; c++ {
			if key != fmt.Sprintf("Sez0005.Prt0003%d_%d", row, c) {
				continue
			}
			d.Label = fmt.Sprintf("Correction map · row %d · column %d", row+1, c+1)
			d.Supported = d.Supported && valid
			if valid {
				d.Before = fmt.Sprintf("%+d", before.Values[row][c])
				d.After = fmt.Sprintf("%+d", after.Values[row][c])
			} else {
				d.Detail = "Correction map requires complete matching rows, axes and timer reads."
			}
		}
	}
}
