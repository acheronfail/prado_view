package config

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

type DiagnosticMaster struct {
	Enabled bool `json:"enabled"`
}
type DiagnosticEdit struct {
	Enabled *bool `json:"enabled,omitempty"`
	Startup *bool `json:"startup,omitempty"`
}

func ReadDiagnosticSetup(doc Document, reads []ReadResult) (DiagnosticSetup, error) {
	out, startupErr := readStartupDiagnosticSetup(doc, reads)
	if startupErr != nil {
		out = DiagnosticSetup{}
		if reads != nil {
			rr := restoreReads(reads)
			c, f := rr[Query{194, -1, -1, true}], rr[Query{192, -1, -1, true}]
			if c.Available && len(c.Data) == 30 && c.Data[7]&32 != 0 && f.Available {
				return out, startupErr
			}
		}
	}
	v := documentValues(doc)
	flags, e := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	flag2, e2 := strconv.ParseUint(v["Generale.Flag2"], 10, 16)
	if e != nil || e2 != nil || flags & ^uint64(0x1800) != 0x2480 || !ordinaryFlag2(flag2) || v["Generale.Centralina"] != "MODELLO_2568D" {
		return out, fmt.Errorf("diagnostic configuration profile is not supported")
	}
	rr := restoreReads(reads)
	if reads != nil {
		p := rr[Query{3, -1, -1, true}]
		if !p.Available || len(p.Data) != 4 || binary.LittleEndian.Uint16(p.Data)&^uint16(0x1800) != uint16(flags)&^uint16(0x1800) || binary.LittleEndian.Uint16(p.Data[2:]) != uint16(flag2) {
			return out, fmt.Errorf("diagnostic profile evidence changed")
		}
	}
	valid := true
	for row := 0; row < 4; row++ {
		count := 5
		query := Query{28, -1, -1, true}
		prefix := "Diagnosi.Abilitazione"
		if row > 0 {
			query = Query{31, row - 1, -1, true}
			prefix = fmt.Sprintf("Diagnosi.Azione%d_", row-1)
		}
		data := rr[query]
		if reads != nil && (!data.Available || len(data.Data) != count) {
			valid = false
			continue
		}
		for col := 0; col < count; col++ {
			n, err := strconv.ParseUint(v[prefix+strconv.Itoa(col)], 10, 8)
			if err != nil {
				valid = false
				break
			}
			if reads != nil && byte(n) != data.Data[col] {
				return out, fmt.Errorf("diagnostic mask evidence changed")
			}
		}
	}
	if valid {
		out.Master = &DiagnosticMaster{Enabled: flag2&8 != 0}
	}
	if out.Master == nil && !out.CanEditStartup {
		return out, fmt.Errorf("diagnostic settings are unavailable")
	}
	return out, nil
}

// EditDiagnosticSettings uses the installed ordinary legacy product defaults.
// A changed master switch resets five detection bytes and only the3x3 response
// block. No-op switches preserve custom masks; startup is applied independently.
func EditDiagnosticSettings(data []byte, edit DiagnosticEdit) ([]byte, error) {
	if edit.Enabled == nil && edit.Startup == nil {
		return nil, fmt.Errorf("choose diagnostic changes")
	}
	doc, err := OpenDocument(data)
	if err != nil {
		return nil, err
	}
	before, err := ReadDiagnosticSetup(doc, nil)
	if err != nil {
		return nil, err
	}
	result := append([]byte(nil), data...)
	if edit.Enabled != nil {
		if before.Master == nil {
			return nil, fmt.Errorf("master diagnosis settings are unavailable")
		}
		if *edit.Enabled != before.Master.Enabled {
			flags, _ := strconv.Atoi(documentValues(doc)["Generale.Flag2"])
			masks := []int{0, 0, 0, 0, 0}
			if *edit.Enabled {
				flags |= 8
				masks = []int{249, 9, 0, 0, 0}
			} else {
				flags &^= 8
			}
			changes := map[string]string{"Generale.Flag2": strconv.Itoa(flags), "Generale.Ufficiale": "0"}
			for i, n := range masks {
				changes[fmt.Sprintf("Diagnosi.Abilitazione%d", i)] = strconv.Itoa(n)
			}
			for row := 0; row < 3; row++ {
				for col := 0; col < 3; col++ {
					n := 0
					if *edit.Enabled && row == 0 && col == 0 {
						n = 255
					}
					changes[fmt.Sprintf("Diagnosi.Azione%d_%d", row, col)] = strconv.Itoa(n)
				}
			}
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
				return nil, fmt.Errorf("diagnostic default fields missing")
			}
			result, err = EncodeDocument(doc)
			if err != nil {
				return nil, err
			}
		}
	}
	if edit.Startup != nil {
		return EditDiagnosticSetup(result, *edit.Startup)
	}
	return result, nil
}
