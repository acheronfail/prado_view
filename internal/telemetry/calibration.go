package telemetry

import (
	"github.com/acheronfail/prado_view/internal/config"
	"fmt"
	"math"
	"strconv"
)

// ApplyConfig implements MAP callback 54ec88 using capability bit 3 and
// parameters 2/3 of vector 120, saved as the external MAP offset/slope.
// The caller explicitly selects the config; a snapshot alone cannot verify
// that a saved calibration belongs to the connected ECU.
func ApplyConfig(m *Main, f config.File) error {
	g := f.Sections["Generale"]
	flags, err := strconv.ParseUint(g["Flag1"], 10, 16)
	if err != nil {
		return fmt.Errorf("configuration Flag1: %w", err)
	}
	var v float64
	if flags&8 != 0 {
		v = (float64(m.MAPRaw)*1000/1020 + 10) / 100
	} else {
		offset, err := strconv.ParseInt(g["OffsetMapEsterno"], 10, 16)
		if err != nil {
			return fmt.Errorf("configuration external MAP offset: %w", err)
		}
		slope, err := strconv.ParseInt(g["PendenzaMapEsterno"], 10, 16)
		if err != nil {
			return fmt.Errorf("configuration external MAP slope: %w", err)
		}
		v = (2*float64(m.MAPRaw)*float64(slope)/1020 + float64(offset)/10) / 100
	}
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return fmt.Errorf("invalid MAP calibration")
	}
	m.CalibratedMAPBar = &v
	m.CalibrationModel = f.Model
	return nil
}
