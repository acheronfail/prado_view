package config

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strconv"
)

// InjectionStrategy is a native setting readback, not detection of engine
// hardware. Codes are AEB's combo indices; -1 is its unrecognised combination.
// This read codec does not authorise writes or widen native reader profiles.
type InjectionStrategy struct {
	Code  int
	Name  string
	Turbo bool
}

func ReadInjectionStrategy(doc Document, reads []ReadResult) (InjectionStrategy, error) {
	var out InjectionStrategy
	values := documentValues(doc)
	if values["Generale.Centralina"] != "MODELLO_2568D" {
		return out, fmt.Errorf("injection strategy profile is not supported")
	}
	var flags [4]uint16
	for i := range flags {
		n, e := strconv.ParseUint(values[fmt.Sprintf("Generale.Flag%d", i+1)], 10, 16)
		if e != nil {
			return out, fmt.Errorf("injection strategy flags are incomplete")
		}
		flags[i] = uint16(n)
	}
	if reads != nil {
		rr := restoreReads(reads)
		for i, record := range []uint16{3, 192} {
			r := rr[Query{record, -1, -1, true}]
			want := make([]byte, 4)
			binary.LittleEndian.PutUint16(want, flags[i*2])
			binary.LittleEndian.PutUint16(want[2:], flags[i*2+1])
			if !r.Available || !bytes.Equal(r.Data, want) {
				return out, fmt.Errorf("injection strategy flags are unavailable or changed")
			}
		}
	}
	group, mj, groupMJ := flags[0]&64 != 0, flags[1]&16384 != 0, flags[3]&64 != 0
	out.Code = -1
	out.Name = "Unrecognised strategy"
	out.Turbo = flags[1]&32 != 0
	switch {
	case !group && !mj && !groupMJ:
		out.Code = 0
		out.Name = "Sequential"
	case !group && mj && !groupMJ:
		out.Code = 1
		out.Name = "Sequential MJ"
	case group && !mj && !groupMJ:
		out.Code = 2
		out.Name = "Full group"
	case !group && !mj && groupMJ:
		out.Code = 3
		out.Name = "Other strategy"
	case group && !mj && groupMJ:
		out.Code = 4
		out.Name = "Other strategy"
	}
	return out, nil
}

// strategyReadFlags is the ten-context native core/component audit boundary.
// It admits additional READ profiles only; ordinary typed editors remain strict.
func strategyReadFlags(f1, f2 uint16) bool {
	return f1&^uint16(64) == 9344 && f2&^uint16(32|16384) == 137 && !(f1&64 != 0 && f2&16384 != 0)
}
func extendedStrategyReadDocument(doc Document) bool {
	v := documentValues(doc)
	f1, e1 := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	f2, e2 := strconv.ParseUint(v["Generale.Flag2"], 10, 16)
	return e1 == nil && e2 == nil && strategyReadFlags(uint16(f1), uint16(f2)) && (!ordinaryFlag1(f1) || !ordinaryFlag2(f2))
}

// CheckConfigurationEditing separates the newly verified read/backup profiles
// from configuration mutation. Runtime fuel/injector controls are independent.
func CheckConfigurationEditing(doc Document) error {
	if extendedStrategyReadDocument(doc) {
		return fmt.Errorf("this injection strategy can be read and backed up; configuration editing is not yet supported")
	}
	return nil
}
