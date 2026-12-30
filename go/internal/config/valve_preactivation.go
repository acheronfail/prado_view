package config

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strconv"
)

const valvePreactivationMask = uint64(128)

type ValvePreactivation struct {
	Enabled bool `json:"enabled"`
	CanEdit bool `json:"can_edit"`
}

// The MODELLO_2568D UI reads capability194 byte16 mask04. A stored Flag1
// value alone does not establish that the ECU supports this control.
func ReadValvePreactivation(doc Document, reads []ReadResult) (ValvePreactivation, error) {
	var out ValvePreactivation
	if _, err := ReadSensorSetup(doc, reads); err != nil {
		return out, err
	}
	v := documentValues(doc)
	f1, e1 := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	f2, e2 := strconv.ParseUint(v["Generale.Flag2"], 10, 16)
	if e1 != nil || e2 != nil {
		return out, fmt.Errorf("valve-preactivation flags are incomplete")
	}
	out.Enabled, out.CanEdit = f1&valvePreactivationMask != 0, true
	if reads != nil {
		rr := restoreReads(reads)
		flags, caps := rr[Query{3, -1, -1, true}], rr[Query{194, -1, -1, true}]
		if !flags.Available || len(flags.Data) != 4 || uint64(binary.LittleEndian.Uint16(flags.Data))&^uint64(0x1800) != f1&^uint64(0x1800) || uint64(binary.LittleEndian.Uint16(flags.Data[2:])) != f2 {
			return out, fmt.Errorf("valve-preactivation flags are unavailable or changed")
		}
		if caps.Available && len(caps.Data) != 30 {
			return out, fmt.Errorf("valve-preactivation capability is malformed")
		}
		out.CanEdit = caps.Available && caps.Data[16]&4 != 0
	}
	return out, nil
}

// Native474898 changes only Flag1 mask80 through setter500058 (enum19).
// Its informational dialog follows the write; no timing or calibration resets
// occur. PradoView stages the setting and uses the complete restore owner.
func EditValvePreactivation(data []byte, enabled bool) ([]byte, error) {
	doc, err := OpenDocument(data)
	if err != nil {
		return nil, err
	}
	before, err := ReadValvePreactivation(doc, nil)
	if err != nil {
		return nil, err
	}
	if before.Enabled == enabled {
		return bytes.Clone(data), nil
	}
	v := documentValues(doc)
	flags, _ := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	flags ^= valvePreactivationMask
	for i := range doc {
		for j := range doc[i].Entries {
			e := &doc[i].Entries[j]
			switch doc[i].Name + "." + e.Key {
			case "Generale.Flag1":
				e.Value = strconv.FormatUint(flags, 10)
			case "Generale.Ufficiale":
				e.Value = "0"
			}
		}
	}
	return EncodeDocument(doc)
}
