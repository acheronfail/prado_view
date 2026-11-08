package config

import (
	"fmt"
	"math"
	"strconv"
)

// ComponentFormat is the file conversion metadata of an AEB component. Native
// TAebNumber.WriteToFile (8caf30) writes its stored integer directly in the new
// mode; OldReadFileMode applies ConvertToUser (8c8ddc) and prints with "%g".
// Vector/matrix writers use the same element conversion.
type ComponentFormat struct {
	OldReadFileMode bool      `json:"OldReadFileMode"`
	Width           int       `json:"DataLength"`
	Mask            uint32    `json:"DataMask"`
	Signed          bool      `json:"Signed"`
	Transformation  string    `json:"Transformation"`
	Coefficients    []float64 `json:"Coeffs"`
}

// FormatValue serializes a stored ECU integer. It does not read the ECU, select
// defaults or invoke component callbacks. The complete exporter must establish
// those inputs first; unsupported/custom transformations remain explicit errors.
func (f ComponentFormat) FormatValue(raw int64) (string, error) {
	if raw < math.MinInt32 || raw > math.MaxInt32 {
		return "", fmt.Errorf("component value does not fit a native integer")
	}
	if !f.OldReadFileMode {
		// Preserve the entire stored value, including bits outside a component's
		// mask. The native integer writer does not call ConvertToUser.
		return strconv.FormatInt(raw, 10), nil
	}
	width := f.Width
	if width == 0 {
		width = 1
	}
	if width != 1 && width != 2 {
		return "", fmt.Errorf("unsupported component width %d", width)
	}
	masked := int64(uint32(raw) & f.Mask)
	if f.Signed {
		if width == 1 {
			masked = int64(int8(masked))
		} else {
			masked = int64(int16(masked))
		}
	}
	value := float64(masked)
	switch f.Transformation {
	case "", "ttNone":
	case "ttFormula":
		if len(f.Coefficients) != 4 {
			return "", fmt.Errorf("component formula needs four coefficients")
		}
		c := f.Coefficients
		denominator := c[2]*value + c[3]
		if denominator == 0 {
			return "", fmt.Errorf("component formula denominator is zero")
		}
		value = (c[0]*value + c[1]) / denominator
	default:
		return "", fmt.Errorf("unresolved component transformation %q", f.Transformation)
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return "", fmt.Errorf("component formula produced a non-finite value")
	}
	return strconv.FormatFloat(value, 'g', 6, 64), nil
}
