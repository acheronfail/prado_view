package telemetry

import (
	"bytes"
	"encoding/hex"
	"fmt"
)

func validateEmergencyStartsAction(a ECUAction) error {
	if len(a.Writes) > 2 {
		return fmt.Errorf("used-start reset has unrelated writes")
	}
	var metadata [][]byte
	for _, p := range a.Parameters {
		raw, e := hex.DecodeString(p.Hex)
		if e != nil || p.Record != 53 || !p.Vector || p.Index != nil || p.Column != nil || ((a.Result == "prepared" || a.Result == "verified") && len(raw) != 30) {
			return fmt.Errorf("invalid used-start metadata evidence")
		}
		metadata = append(metadata, raw)
	}
	for i, w := range a.Writes {
		if w.Vector || w.Column != nil {
			return fmt.Errorf("invalid used-start reset write")
		}
		if i == 0 {
			if w.Record != 78 || w.Index != nil || w.Hex != "00" {
				return fmt.Errorf("invalid used-start counter write")
			}
		} else {
			if len(metadata) == 0 || len(metadata[0]) != 30 || metadata[0][0]&128 == 0 || w.Record != 53 || w.Index == nil || *w.Index != 0 || w.Hex != fmt.Sprintf("%02x", metadata[0][0]&^128) {
				return fmt.Errorf("invalid used-start metadata write")
			}
		}
	}
	if a.Result == "prepared" || a.Result == "verified" || a.WriteAttempted {
		if a.Before == nil || a.Before.EmergencyStartsUsed == nil || *a.Before.EmergencyStartsUsed == 0 {
			return fmt.Errorf("used-start reset has no original count")
		}
	}
	if a.Result == "prepared" {
		if a.WriteAttempted || len(a.Writes) > 0 {
			return fmt.Errorf("used-start preparation already wrote")
		}
		if !a.Simulated && len(metadata) != 1 {
			return fmt.Errorf("used-start preparation has no metadata")
		}
	}
	if a.Result == "verified" {
		if a.After == nil || a.After.EmergencyStartsUsed == nil || *a.After.EmergencyStartsUsed != 0 {
			return fmt.Errorf("used-start reset has no zero readback")
		}
		if !a.Simulated {
			if len(metadata) != 3 || !bytes.Equal(metadata[0], metadata[1]) {
				return fmt.Errorf("used-start metadata preflight differs")
			}
			want := bytes.Clone(metadata[0])
			want[0] &^= 128
			if !bytes.Equal(want, metadata[2]) {
				return fmt.Errorf("used-start metadata readback differs")
			}
			writes := 1
			if metadata[0][0]&128 != 0 {
				writes = 2
			}
			if !a.WriteAttempted || !a.Acknowledged || len(a.Writes) != writes {
				return fmt.Errorf("used-start reset was not acknowledged")
			}
			for _, w := range a.Writes {
				if !w.Acknowledged {
					return fmt.Errorf("used-start reset write was not acknowledged")
				}
			}
		}
	}
	return nil
}
