package config

import (
	"fmt"
	"strconv"
)

// CorrectionMap is AEB's DrawGridAdatta: twelve time rows and six RPM
// columns. It is separate from K, the advanced-calibration difference table,
// and the petrol contribution table. Values are displayed as signed integers;
// no firmware fuelling percentage or interpolation model is inferred.
type CorrectionMap struct {
	RPM       []int     `json:"rpm"`
	PetrolMS  []float64 `json:"petrol_ms"`
	PetrolRaw []int     `json:"petrol_raw"`
	Values    [][]int   `json:"values"`
}

// Nil reads permits saved-file inspection. For an ECU snapshot, require every
// row and shared axis to match positive reads, never exporter default values.
func ReadCorrectionMap(doc Document, reads []ReadResult) (CorrectionMap, error) {
	if e := mapAxisEvidence(doc, reads); e != nil {
		return CorrectionMap{}, e
	}
	v := documentValues(doc)
	result := CorrectionMap{Values: make([][]int, 12)}
	rpm := make([]int, 12)
	for i := range rpm {
		rpm[i], _ = strconv.Atoi(v[fmt.Sprintf("RiferimentiGiriK.RifGiriK%d", i)])
		if rpm[i] <= 0 || (i > 0 && rpm[i] <= rpm[i-1]) {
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
		if row > 0 && n <= result.PetrolRaw[row-1] {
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
