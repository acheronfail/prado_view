package config

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

// Low rail-pressure thresholds use AEB's twelve petrol timing headings and an
// independent unsigned millibar vector. The threshold table is used with MAP
// absent; availability must come from actual reads, not saved defaults.
func readRailPressure(doc Document, reads []ReadResult) (CorrectionCurve, error) {
	mode, err := ReadMAPPresence(doc, reads)
	if err != nil || mode.Present {
		return CorrectionCurve{}, fmt.Errorf("low rail-pressure table requires MAP-absent configuration")
	}
	values := documentValues(doc)
	if values["MappaCoefficientiK.NumeroRighe"] != "12" {
		return CorrectionCurve{}, fmt.Errorf("low rail-pressure timing profile requires twelve headings")
	}
	rr := restoreReads(reads)
	if reads != nil {
		for q, size := range map[Query]int{{121, -1, -1, false}: 2, {55, -1, -1, true}: 24, {189, -1, -1, true}: 24} {
			r := rr[q]
			if !r.Available || len(r.Data) != size {
				return CorrectionCurve{}, fmt.Errorf("low rail-pressure table is unavailable")
			}
		}
		if binary.LittleEndian.Uint16(rr[Query{121, -1, -1, false}].Data) != 2560 {
			return CorrectionCurve{}, fmt.Errorf("low rail-pressure timing scale changed")
		}
	}
	curve := CorrectionCurve{Kind: "rail_pressure", Title: "Low rail pressure", Unit: "ms", ValueUnit: "bar", Step: .001, Min: 0, Max: 12}
	previous := 0
	for i := 0; i < 12; i++ {
		axis, err := strconv.Atoi(values[fmt.Sprintf("RiferimentiTempiK.RifTempiK%d", i)])
		if err != nil || axis <= previous || axis > 32767 {
			return CorrectionCurve{}, fmt.Errorf("invalid low rail-pressure timing headings")
		}
		previous = axis
		pressure, err := strconv.Atoi(values["Accensione-Cambio.Prt0019"+strconv.Itoa(i)])
		if err != nil || pressure < 0 || pressure > 65535 {
			return CorrectionCurve{}, fmt.Errorf("invalid low rail-pressure threshold")
		}
		if reads != nil && (int(binary.LittleEndian.Uint16(rr[Query{55, -1, -1, true}].Data[2*i:])) != axis || int(binary.LittleEndian.Uint16(rr[Query{189, -1, -1, true}].Data[2*i:])) != pressure) {
			return CorrectionCurve{}, fmt.Errorf("low rail-pressure evidence changed")
		}
		x := float64(axis) * 2560 / 1e6
		curve.Points = append(curve.Points, CorrectionPoint{Index: i, X: &x, Label: fmt.Sprintf("%.2f ms", x), Value: float64(pressure) / 1000})
	}
	return curve, nil
}
