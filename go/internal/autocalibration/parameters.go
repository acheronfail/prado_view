package autocalibration

import "fmt"

// AdvancedParameters is the complete raw record233 block. Its first six bytes
// are the region acquisition requirements shown by AEB. Remaining bytes stay
// opaque. Decode actual replies; native initializer defaults are not live data
// and this block is not preserved by the established core .ml8 file bindings.
type AdvancedParameters struct{ Raw [10]byte }
type RegionRequirement struct {
	Region   string
	Required byte
}

func DecodeAdvancedParameters(payload []byte) (AdvancedParameters, error) {
	var out AdvancedParameters
	if len(payload) != len(out.Raw) {
		return out, fmt.Errorf("advanced calibration parameters require ten bytes; received %d", len(payload))
	}
	copy(out.Raw[:], payload)
	return out, nil
}

// RegionRequirements retains native region names and unsigned values. AEB's
// editor range1..15 must not normalize existing/custom values during a read.
// The abbreviations do not establish physical cylinder/bank or axis mapping.
func (p AdvancedParameters) RegionRequirements() [6]RegionRequirement {
	names := [6]string{"LL", "LH", "ML", "MH", "HL", "HH"}
	var out [6]RegionRequirement
	for i, name := range names {
		out[i] = RegionRequirement{Region: name, Required: p.Raw[i]}
	}
	return out
}
