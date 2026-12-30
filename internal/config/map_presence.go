package config

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strconv"
)

const mapModeMask = uint64(0x2010)

// ordinaryFlag1 retains the established fuel-state bits and exactly the three
// MAP modes, both extra-injection sensitivity states and both valve-preactivation
// states and Monofuel verified by native core and component audits. Both MAP bits together
// are not a supported mode, even though the native checkbox can normalise them.
func ordinaryFlag1(flags uint64) bool {
	return flags <= 65535 && flags & ^uint64(0x3b90) == 0x400 && flags&mapModeMask != mapModeMask
}

type MAPPresence struct {
	Present bool `json:"present"`
}

var pressureCalibrationKeys = []string{"OffsetMapInterno", "PendenzaMapInterno", "OffsetMapEsterno", "PendenzaMapEsterno", "OffsetDiff", "PendenzaDiff"}

func mapPressureCalibration(doc Document) (uint64, uint64, []int, error) {
	values := documentValues(doc)
	flags, e1 := strconv.ParseUint(values["Generale.Flag1"], 10, 16)
	flag2, e2 := strconv.ParseUint(values["Generale.Flag2"], 10, 16)
	if e1 != nil || e2 != nil || !ordinaryFlag1(flags) || !ordinaryFlag2(flag2) || values["Generale.Centralina"] != "MODELLO_2568D" {
		return 0, 0, nil, fmt.Errorf("MAP configuration profile is not supported")
	}
	calibration := make([]int, 6)
	for i, key := range pressureCalibrationKeys {
		n, err := strconv.ParseInt(values["Generale."+key], 10, 16)
		if err != nil {
			return 0, 0, nil, fmt.Errorf("pressure sensor calibration is incomplete")
		}
		calibration[i] = int(n)
	}
	return flags, flag2, calibration, nil
}
func nativeMAPMode(present bool, calibration []int) uint64 {
	if !present {
		return 0
	}
	if calibration[4] == 35 && calibration[5] == 826 {
		return 0x2000
	}
	return 0x10
}

func ReadMAPPresence(doc Document, reads []ReadResult) (MAPPresence, error) {
	flags, flag2, calibration, err := mapPressureCalibration(doc)
	if err != nil {
		return MAPPresence{}, err
	}
	if reads != nil {
		rr := restoreReads(reads)
		f, p := rr[Query{3, -1, -1, true}], rr[Query{120, -1, -1, true}]
		if !f.Available || len(f.Data) != 4 || !p.Available || len(p.Data) != 12 {
			return MAPPresence{}, fmt.Errorf("MAP setting or pressure sensor calibration is unavailable")
		}
		if uint64(binary.LittleEndian.Uint16(f.Data)) != flags || uint64(binary.LittleEndian.Uint16(f.Data[2:])) != flag2 {
			return MAPPresence{}, fmt.Errorf("MAP mode evidence changed")
		}
		for i, n := range calibration {
			if int(int16(binary.LittleEndian.Uint16(p.Data[2*i:]))) != n {
				return MAPPresence{}, fmt.Errorf("pressure sensor calibration evidence changed")
			}
		}
	}
	return MAPPresence{Present: flags&mapModeMask != 0}, nil
}

func EditMAPPresence(data []byte, present bool) ([]byte, error) {
	doc, err := OpenDocument(data)
	if err != nil {
		return nil, err
	}
	before, err := ReadMAPPresence(doc, nil)
	if err != nil {
		return nil, err
	}
	if before.Present == present {
		return bytes.Clone(data), nil
	}
	flags, _, calibration, err := mapPressureCalibration(doc)
	if err != nil {
		return nil, err
	}
	next := (flags & ^mapModeMask) | nativeMAPMode(present, calibration)
	changes := map[string]string{"Generale.Flag1": strconv.FormatUint(next, 10), "Generale.Ufficiale": "0"}
	for i := range doc {
		for j := range doc[i].Entries {
			entry := &doc[i].Entries[j]
			key := doc[i].Name + "." + entry.Key
			if value, ok := changes[key]; ok {
				entry.Value = value
				delete(changes, key)
			}
		}
	}
	if len(changes) > 0 {
		return nil, fmt.Errorf("MAP configuration fields are missing")
	}
	return EncodeDocument(doc)
}

func mapRestoreChange(before, after Document, reads []ReadResult) error {
	_, e1 := ReadMAPPresence(before, reads)
	to, e2 := ReadMAPPresence(after, nil)
	if e1 != nil {
		return e1
	}
	if e2 != nil {
		return e2
	}
	a, _, _, _ := mapPressureCalibration(before)
	b, _, calibration, _ := mapPressureCalibration(after)
	if (a^b) & ^(mapModeMask|0x1800|extraInjectionDisabledMask|valvePreactivationMask|monofuelMask) != 0 {
		return fmt.Errorf("only recovered MAP and extra-injection flags can change")
	}
	if b&mapModeMask != nativeMAPMode(to.Present, calibration) && !pressureCalibrationRestorePair(before, after, reads) {
		return fmt.Errorf("MAP mode does not match the saved pressure sensor calibration")
	}
	return nil
}
