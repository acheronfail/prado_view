package telemetry

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

type Field struct {
	Form       string `json:"form"`
	Name       string `json:"name"`
	Class      string `json:"class"`
	Offset     string `json:"file_offset"`
	Properties struct {
		Code           uint16    `json:"SerialCode"`
		Width          int       `json:"DataLength"`
		Mask           uint32    `json:"DataMask"`
		Signed         bool      `json:"Signed"`
		Transformation string    `json:"Transformation"`
		Coeffs         []float64 `json:"Coeffs"`
		Callback       string    `json:"OnConvertToUser"`
		Type           string    `json:"Type"`
		Row            int       `json:"RowIndex"`
		Column         int       `json:"ColIndex"`
		Rows           int       `json:"RowCount"`
		Columns        int       `json:"ColCount"`
		PayloadOffset  int       `json:"Offset"`
		Unit           string    `json:"MeasureUnit"`
	} `json:"properties"`
}

func FindField(name string) (Field, error) {
	var catalog struct {
		Components []Field `json:"components"`
	}
	if err := json.Unmarshal(Catalog, &catalog); err != nil {
		return Field{}, err
	}
	found := []Field{}
	for _, f := range catalog.Components {
		if strings.EqualFold(f.Form+"."+f.Name, name) || strings.EqualFold(f.Name, name) {
			found = append(found, f)
		}
	}
	if len(found) != 1 {
		return Field{}, fmt.Errorf("field %q matched %d entries; use Form.Name from catalog", name, len(found))
	}
	return found[0], nil
}

type FieldValue struct {
	Field              string    `json:"field"`
	SerialCode         uint16    `json:"serial_code"`
	RawHex             string    `json:"payload_hex"`
	Raw                []int64   `json:"raw_values"`
	Values             []float64 `json:"values,omitempty"`
	Unit               string    `json:"measure_unit,omitempty"`
	UnresolvedCallback string    `json:"unresolved_callback,omitempty"`
}

// DecodeField applies only the full-width integer and rational formula paths
// established in the native code. Custom callbacks remain explicitly raw.
func DecodeField(f Field, b []byte) (FieldValue, error) {
	p := f.Properties
	result := FieldValue{Field: f.Form + "." + f.Name, SerialCode: p.Code, RawHex: hex.EncodeToString(b), Unit: p.Unit}
	width := p.Width
	if width == 0 {
		width = 1
	}
	if width != 1 && width != 2 {
		return result, fmt.Errorf("unsupported width %d", width)
	}
	if f.Class == "TAebPacketData" {
		if p.PayloadOffset+width > len(b) {
			return result, fmt.Errorf("packet too short for field")
		}
		b = b[p.PayloadOffset : p.PayloadOffset+width]
	}
	if len(b)%width != 0 {
		return result, fmt.Errorf("payload length %d is not divisible by width %d", len(b), width)
	}
	for i := 0; i < len(b); i += width {
		var v int64
		if width == 1 {
			v = int64(b[i])
			if p.Signed {
				v = int64(int8(b[i]))
			}
		} else {
			v = int64(binary.LittleEndian.Uint16(b[i:]))
			if p.Signed {
				v = int64(int16(v))
			}
		}
		result.Raw = append(result.Raw, v)
	}
	if p.Transformation == "ttCustom" {
		result.UnresolvedCallback = p.Callback
		if result.UnresolvedCallback == "" {
			result.UnresolvedCallback = "ttCustom"
		}
		return result, nil
	}
	for _, raw := range result.Raw {
		value := float64(raw)
		if p.Transformation == "ttFormula" {
			if len(p.Coeffs) != 4 {
				return result, fmt.Errorf("formula needs four coefficients")
			}
			denominator := p.Coeffs[2]*value + p.Coeffs[3]
			if denominator == 0 {
				return result, fmt.Errorf("formula denominator is zero")
			}
			value = (p.Coeffs[0]*value + p.Coeffs[1]) / denominator
		}
		result.Values = append(result.Values, value)
	}
	return result, nil
}
