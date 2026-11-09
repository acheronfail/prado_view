package config

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strconv"
)

// FullTankRecognition is native5015cc enum6: Flag5 bit12, not Flag3's
// identically positioned Start & Stop bit. The entire Flag5/6 vector is retained.
type FullTankRecognition struct {
	Enabled bool `json:"enabled"`
	CanEdit bool `json:"can_edit"`
}

func ReadFullTankRecognition(doc Document, reads []ReadResult) (FullTankRecognition, error) {
	var out FullTankRecognition
	if _, e := ReadSensorSetup(doc, reads); e != nil {
		return out, e
	}
	values := documentValues(doc)
	f5, e5 := strconv.ParseUint(values["Generale.Flag5"], 10, 16)
	f6, e6 := strconv.ParseUint(values["Generale.Flag6"], 10, 16)
	if e5 != nil || e6 != nil {
		return out, fmt.Errorf("full-tank flags are incomplete")
	}
	out.Enabled = f5&4096 != 0
	out.CanEdit = true
	if reads != nil {
		rr := restoreReads(reads)
		f, c := rr[Query{250, -1, -1, true}], rr[Query{194, -1, -1, true}]
		want := make([]byte, 4)
		binary.LittleEndian.PutUint16(want, uint16(f5))
		binary.LittleEndian.PutUint16(want[2:], uint16(f6))
		if !f.Available || !bytes.Equal(f.Data, want) {
			return out, fmt.Errorf("full-tank flags are unavailable or changed")
		}
		if c.Available && len(c.Data) != 30 {
			return out, fmt.Errorf("full-tank capability is malformed")
		}
		out.CanEdit = c.Available && c.Data[15]&16 != 0
	}
	return out, nil
}
