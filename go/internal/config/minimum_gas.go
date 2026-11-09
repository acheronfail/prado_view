package config

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

const minimumGasFallbackMask = uint64(0x8000)

type MinimumGasFallback struct {
	Enabled bool `json:"enabled"`
	CanEdit bool `json:"can_edit"`
}

// ReadMinimumGasFallback follows the native capability predicate and sequence
// guard. AEB hides its checkbox separately; visibility is not an ECU capability.
// The ordinary profile excludes the coupled advance-sequence Flag1 bit0x20.
func ReadMinimumGasFallback(doc Document, reads []ReadResult) (MinimumGasFallback, error) {
	var out MinimumGasFallback
	v := documentValues(doc)
	f1, e1 := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	f2, e2 := strconv.ParseUint(v["Generale.Flag2"], 10, 16)
	f3, e3 := strconv.ParseUint(v["Generale.Flag3"], 10, 16)
	f4, e4 := strconv.ParseUint(v["Generale.Flag4"], 10, 16)
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil || !ordinaryFlag1(f1) || !ordinaryFlag2(f2) || f1&32 != 0 || v["Generale.Centralina"] != "MODELLO_2568D" {
		return out, fmt.Errorf("minimum gas-time fallback profile is not supported")
	}
	out.Enabled = f3&minimumGasFallbackMask != 0
	out.CanEdit = true
	if reads != nil {
		rr := restoreReads(reads)
		flags, options, caps := rr[Query{3, -1, -1, true}], rr[Query{192, -1, -1, true}], rr[Query{194, -1, -1, true}]
		if !flags.Available || len(flags.Data) != 4 || uint64(binary.LittleEndian.Uint16(flags.Data))&^uint64(0x1800) != f1&^uint64(0x1800) || uint64(binary.LittleEndian.Uint16(flags.Data[2:])) != f2 || !options.Available || len(options.Data) != 4 || uint64(binary.LittleEndian.Uint16(options.Data)) != f3 || uint64(binary.LittleEndian.Uint16(options.Data[2:])) != f4 {
			return out, fmt.Errorf("minimum gas-time fallback evidence changed")
		}
		if caps.Available && len(caps.Data) != 30 {
			return out, fmt.Errorf("minimum gas-time fallback capability is malformed")
		}
		out.CanEdit = caps.Available && caps.Data[8]&2 != 0
	}
	return out, nil
}
