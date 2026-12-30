package config

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strconv"
)

type EngineOptions struct {
	Valvetronik bool `json:"valvetronik"`
	MultiAir    bool `json:"multiair"`
	CanEdit     bool `json:"can_edit"`
}
type EngineOptionsEdit struct {
	Valvetronik *bool `json:"valvetronik,omitempty"`
	MultiAir    *bool `json:"multiair,omitempty"`
}

func ReadEngineOptions(doc Document, reads []ReadResult) (EngineOptions, error) {
	var out EngineOptions
	if _, e := ReadSensorSetup(doc, reads); e != nil {
		return out, e
	}
	v := documentValues(doc)
	if v["Generale.Centralina"] != "MODELLO_2568D" {
		return out, fmt.Errorf("engine options profile is not supported")
	}
	f3, e3 := strconv.ParseUint(v["Generale.Flag3"], 10, 16)
	f4, e4 := strconv.ParseUint(v["Generale.Flag4"], 10, 16)
	if e3 != nil || e4 != nil {
		return out, fmt.Errorf("engine option flags are incomplete")
	}
	out.Valvetronik = f3&4 != 0
	out.MultiAir = f3&8 != 0
	out.CanEdit = true
	if reads != nil {
		rr := restoreReads(reads)
		flags, caps := rr[Query{192, -1, -1, true}], rr[Query{194, -1, -1, true}]
		expected := make([]byte, 4)
		binary.LittleEndian.PutUint16(expected, uint16(f3))
		binary.LittleEndian.PutUint16(expected[2:], uint16(f4))
		if !flags.Available || !bytes.Equal(flags.Data, expected) {
			return out, fmt.Errorf("engine option flags are unavailable or changed")
		}
		if caps.Available && len(caps.Data) != 30 {
			return out, fmt.Errorf("engine option capability is malformed")
		}
		out.CanEdit = caps.Available && caps.Data[6]&128 != 0
	}
	return out, nil
}

// EditEngineOptions stages the native independent Flag3 bits, preserving every
// other option and all injector/RPM settings. MultiAir's native finalisation is
// handled by the complete restore owner, after review and the original backup.
func EditEngineOptions(data []byte, edit EngineOptionsEdit) ([]byte, error) {
	if edit.Valvetronik == nil && edit.MultiAir == nil {
		return nil, fmt.Errorf("choose an engine option")
	}
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	if _, e = ReadEngineOptions(doc, nil); e != nil {
		return nil, e
	}
	v := documentValues(doc)
	flags, _ := strconv.ParseUint(v["Generale.Flag3"], 10, 16)
	before := flags
	for _, option := range []struct {
		mask    uint64
		enabled *bool
	}{{4, edit.Valvetronik}, {8, edit.MultiAir}} {
		if option.enabled != nil {
			flags &^= option.mask
			if *option.enabled {
				flags |= option.mask
			}
		}
	}
	if flags == before {
		return bytes.Clone(data), nil
	}
	changes := map[string]string{"Generale.Flag3": strconv.FormatUint(flags, 10), "Generale.Ufficiale": "0"}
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
	if len(changes) != 0 {
		return nil, fmt.Errorf("engine option fields are missing")
	}
	return EncodeDocument(doc)
}
