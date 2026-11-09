package config

import "fmt"

// LevelRange holds native18's low-byte empty and high-byte full readings.
// It is runtime calibration state, omitted by AEB's saved configuration format.
// A zero endpoint is a real sensor count; neither endpoint is a percentage.
type LevelRange struct {
	Empty int `json:"empty"`
	Full  int `json:"full"`
}

func (r LevelRange) Bytes() ([]byte, error) {
	if r.Empty < 0 || r.Empty > 255 || r.Full < 0 || r.Full > 255 {
		return nil, fmt.Errorf("empty and full readings must be whole counts from 0 to 255")
	}
	return []byte{byte(r.Empty), byte(r.Full)}, nil
}
func DecodeLevelRange(data []byte) (LevelRange, error) {
	if len(data) != 2 {
		return LevelRange{}, fmt.Errorf("level reference register must contain two bytes")
	}
	return LevelRange{Empty: int(data[0]), Full: int(data[1])}, nil
}

// Capture replaces one endpoint while preserving the other byte. The acquisition
// owner must separately enforce fresh connected/running/status guards and backup,
// write and readback; this helper performs no ECU I/O or fabricated capture.
func (r LevelRange) Capture(operation string, value int) (LevelRange, error) {
	if _, e := r.Bytes(); e != nil {
		return r, e
	}
	if value < 0 || value > 255 {
		return r, fmt.Errorf("invalid level reading")
	}
	switch operation {
	case "empty":
		r.Empty = value
	case "full":
		r.Full = value
	default:
		return r, fmt.Errorf("choose empty or full capture")
	}
	return r, nil
}

// CalculateLevelThresholds reproduces native47ba2c's fifth-span calculation and
// Confirm450d54 ordering gate. Native5c5190 rounds to nearest. Integer fifths can
// never land on a half, so (n+2)/5 is exact over the complete unsigned-byte domain.
// Directionally valid but too-narrow ranges produce duplicate points: return the
// calculated preview with an error, rather than silently loading it or clearing18.
// This is a staged calculation; only the transaction owner may mutate the ECU.
func CalculateLevelThresholds(code byte, refs LevelRange) (points [4]int, err error) {
	option, known := levelSensorOption(code)
	if !known || !option.Custom {
		return points, fmt.Errorf("this sensor uses preset thresholds")
	}
	if _, err = refs.Bytes(); err != nil {
		return
	}
	inverted := code&128 != 0
	if (!inverted && refs.Empty >= refs.Full) || (inverted && refs.Empty <= refs.Full) {
		return points, fmt.Errorf("empty and full readings must follow the sensor direction")
	}
	base, span := refs.Empty, refs.Full-refs.Empty
	if inverted {
		base, span = refs.Full, refs.Empty-refs.Full
	}
	for i := range points {
		factor := i + 1
		if inverted {
			factor = 4 - i
		}
		points[i] = base + (span*factor+2)/5
	}
	for i := 1; i < 4; i++ {
		if (inverted && points[i-1] <= points[i]) || (!inverted && points[i-1] >= points[i]) {
			return points, fmt.Errorf("empty and full readings are too close to calculate four thresholds")
		}
	}
	return points, nil
}

// ValidateLevelRangeTarget prevents a calculated-level operation being used to
// load unrelated settings. The references are runtime state supplied separately.
func ValidateLevelRangeTarget(before, target []byte, refs LevelRange) error {
	calculated, e := EditLevelSensor(before, LevelSensorEdit{Range: &refs})
	if e != nil {
		return e
	}
	cmp, e := CompareConfigurations(calculated, target)
	if e != nil {
		return e
	}
	if len(cmp.Differences) != 0 {
		return fmt.Errorf("calculated level target contains other changes")
	}
	return nil
}

// PlanLevelRangeRestore allows unchanged file thresholds only for a verified
// calculated-level transaction: clearing the nonzero runtime references remains
// an actual operation. Ordinary file restores still reject no-op plans.
func PlanLevelRangeRestore(before Readback, target []byte, refs LevelRange) (RestorePlan, error) {
	if e := ValidateLevelRangeTarget(before.Data, target, refs); e != nil {
		return RestorePlan{}, e
	}
	cmp, e := CompareRestoreConfigurations(before.Data, target, before.Reads)
	if e != nil {
		return RestorePlan{}, e
	}
	if len(cmp.Differences) == 0 {
		return RestorePlan{Comparison: cmp}, nil
	}
	return PlanRestore(before, target)
}
