package config

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

// DiagnosticSetup projects independently available startup and master controls.
// Runtime fault clearing remains a separate operation.
type DiagnosticSetup struct {
	Startup        bool              `json:"startup"`
	CanEditStartup bool              `json:"can_edit_startup"`
	Master         *DiagnosticMaster `json:"master,omitempty"`
}

func readStartupDiagnosticSetup(doc Document, reads []ReadResult) (DiagnosticSetup, error) {
	var out DiagnosticSetup
	v := documentValues(doc)
	flags, err := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	if err != nil || !ordinaryFlag1(uint64(flags)) || !ordinaryFlag2Text(v["Generale.Flag2"]) || v["Generale.Centralina"] != "MODELLO_2568D" {
		return out, fmt.Errorf("diagnostic configuration profile is not supported")
	}
	f3, err := strconv.ParseUint(v["Generale.Flag3"], 10, 16)
	if err != nil {
		return out, err
	}
	f4, err := strconv.ParseUint(v["Generale.Flag4"], 10, 16)
	if err != nil {
		return out, err
	}
	if reads != nil {
		rr := restoreReads(reads)
		profile, f, caps := rr[Query{3, -1, -1, true}], rr[Query{192, -1, -1, true}], rr[Query{194, -1, -1, true}]
		if !profile.Available || len(profile.Data) != 4 || binary.LittleEndian.Uint16(profile.Data)&^uint16(0x1800) != uint16(flags)&^uint16(0x1800) || !ordinaryFlag2(uint64(binary.LittleEndian.Uint16(profile.Data[2:]))) {
			return out, fmt.Errorf("diagnostic capability profile changed")
		}
		if !caps.Available || len(caps.Data) != 30 || caps.Data[7]&32 == 0 {
			return out, fmt.Errorf("startup diagnosis is unavailable on this ECU")
		}
		if !f.Available || len(f.Data) != 4 || binary.LittleEndian.Uint16(f.Data) != uint16(f3) || binary.LittleEndian.Uint16(f.Data[2:]) != uint16(f4) {
			return out, fmt.Errorf("diagnostic configuration evidence changed")
		}
	}
	out.Startup = f3&0x2000 != 0
	out.CanEditStartup = true
	return out, nil
}
func EditDiagnosticSetup(data []byte, startup bool) ([]byte, error) {
	doc, err := OpenDocument(data)
	if err != nil {
		return nil, err
	}
	before, err := readStartupDiagnosticSetup(doc, nil)
	if err != nil {
		return nil, err
	}
	if before.Startup == startup {
		return append([]byte(nil), data...), nil
	}
	v := documentValues(doc)
	flags, _ := strconv.Atoi(v["Generale.Flag3"])
	if startup {
		flags |= 0x2000
	} else {
		flags &^= 0x2000
	}
	changes := map[string]string{"Generale.Flag3": strconv.Itoa(flags), "Generale.Ufficiale": "0"}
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
		return nil, fmt.Errorf("diagnostic configuration fields missing")
	}
	return EncodeDocument(doc)
}
