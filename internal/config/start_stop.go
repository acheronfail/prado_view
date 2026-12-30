package config

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

// StartStopSetup is AEB's vehicle Start & Stop adaptation flag, not an engine
// start/stop command. The capability controls visibility of the native checkbox.
type StartStopSetup struct {
	Enabled bool `json:"enabled"`
}

func readStartStopSetup(doc Document, reads []ReadResult) (*StartStopSetup, error) {
	v := documentValues(doc)
	flag3, e := strconv.ParseUint(v["Generale.Flag3"], 10, 16)
	if e != nil {
		return nil, e
	}
	flag4, e := strconv.ParseUint(v["Generale.Flag4"], 10, 16)
	if e != nil {
		return nil, e
	}
	if reads != nil {
		rr := restoreReads(reads)
		f, c := rr[Query{192, -1, -1, true}], rr[Query{194, -1, -1, true}]
		if !c.Available || len(c.Data) != 30 || c.Data[7]&64 == 0 {
			return nil, fmt.Errorf("Start & Stop capability is unavailable")
		}
		if !f.Available || len(f.Data) != 4 || binary.LittleEndian.Uint16(f.Data) != uint16(flag3) || binary.LittleEndian.Uint16(f.Data[2:]) != uint16(flag4) {
			return nil, fmt.Errorf("Start & Stop flags are unavailable or changed")
		}
	}
	return &StartStopSetup{Enabled: flag3&4096 != 0}, nil
}
