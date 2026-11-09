package config

import (
	"fmt"
	"strconv"
)

// EmergencyStartAllowance follows the primary form's scalar213 byte input.
// It configures the allowance; it is not an engine-start command. No special
// interpretation of255 is inferred beyond AEB's numeric0..255 input.
type EmergencyStartAllowance struct {
	Allowed int  `json:"allowed"`
	CanEdit bool `json:"can_edit"`
}

func ReadEmergencyStartAllowance(doc Document, reads []ReadResult) (*EmergencyStartAllowance, error) {
	if _, e := ReadSensorSetup(doc, reads); e != nil {
		return nil, e
	}
	n, e := strconv.ParseUint(documentValues(doc)["Accensione-Cambio.Prt0024"], 10, 8)
	if e != nil {
		return nil, fmt.Errorf("invalid emergency-start allowance")
	}
	out := &EmergencyStartAllowance{Allowed: int(n), CanEdit: true}
	if reads != nil {
		rr := restoreReads(reads)
		r := rr[Query{213, -1, -1, false}]
		if !r.Available || len(r.Data) != 1 || r.Data[0] != byte(n) {
			return nil, fmt.Errorf("emergency-start allowance is unavailable or changed")
		}
		caps := rr[Query{194, -1, -1, true}]
		if caps.Available && len(caps.Data) != 30 {
			return nil, fmt.Errorf("emergency-start capability is malformed")
		}
		out.CanEdit = caps.Available && caps.Data[8]&1 != 0
	}
	return out, nil
}
