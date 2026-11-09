package config

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

const extraInjectionDisabledMask = uint64(0x200)

// flag1RestoreChange validates the independently recovered MAP and sensitivity
// bits. A sensitivity-only change never normalizes an existing MAP calibration.
func flag1RestoreChange(before, after Document, reads []ReadResult) error {
	a, b := documentValues(before), documentValues(after)
	from, e1 := strconv.ParseUint(a["Generale.Flag1"], 10, 16)
	to, e2 := strconv.ParseUint(b["Generale.Flag1"], 10, 16)
	f2, e3 := strconv.ParseUint(a["Generale.Flag2"], 10, 16)
	t2, e4 := strconv.ParseUint(b["Generale.Flag2"], 10, 16)
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil || !ordinaryFlag1(from) || !ordinaryFlag1(to) || !ordinaryFlag2(f2) || !ordinaryFlag2(t2) || a["Generale.Centralina"] != "MODELLO_2568D" || b["Generale.Centralina"] != "MODELLO_2568D" {
		return fmt.Errorf("configuration flag profile is not supported")
	}
	if (from^to)&^(mapModeMask|0x1800|extraInjectionDisabledMask) != 0 {
		return fmt.Errorf("only recovered MAP and extra-injection flags can change")
	}
	if reads != nil {
		flags := restoreReads(reads)[Query{3, -1, -1, true}]
		if !flags.Available || len(flags.Data) != 4 || uint64(binary.LittleEndian.Uint16(flags.Data))&^uint64(0x1800) != from&^uint64(0x1800) || uint64(binary.LittleEndian.Uint16(flags.Data[2:])) != f2 {
			return fmt.Errorf("configuration flag evidence changed")
		}
	}
	if (from^to)&mapModeMask != 0 {
		return mapRestoreChange(before, after, reads)
	}
	return nil
}
