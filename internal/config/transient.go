package config

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

type TransientSetup struct {
	CutoffCorrection           *int `json:"cutoff_correction_percent,omitempty"`
	CutoffCorrectionInjections *int `json:"cutoff_correction_injections,omitempty"`
	MazdaLeaning               *int `json:"mazda_leaning,omitempty"`
	Acceleration               *int `json:"acceleration_response,omitempty"`
	IdleLeaning                *int `json:"idle_leaning_percent,omitempty"`
	CutoffPetrol               *int `json:"cutoff_petrol_injections,omitempty"`
}
type TransientEdit struct {
	CutoffCorrection           *int  `json:"cutoff_correction_percent,omitempty"`
	CutoffCorrectionInjections *int  `json:"cutoff_correction_injections,omitempty"`
	MazdaLeaning               *int  `json:"mazda_leaning,omitempty"`
	Acceleration               *int  `json:"acceleration_response,omitempty"`
	IdleEnabled                *bool `json:"idle_leaning_enabled,omitempty"`
	IdlePercent                *int  `json:"idle_leaning_percent,omitempty"`
	CutoffEnabled              *bool `json:"cutoff_petrol_enabled,omitempty"`
	CutoffInjections           *int  `json:"cutoff_petrol_injections,omitempty"`
}

func ReadTransientSetup(doc Document, reads []ReadResult) (TransientSetup, error) {
	var out TransientSetup
	v := documentValues(doc)
	flags, err := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	flag2, e2 := strconv.ParseUint(v["Generale.Flag2"], 10, 16)
	if err != nil || e2 != nil || !ordinaryFlag1(uint64(flags)) || !ordinaryFlag2(flag2) || v["Generale.Centralina"] != "MODELLO_2568D" {
		return out, fmt.Errorf("transient configuration profile is not supported")
	}
	rr := restoreReads(reads)
	if reads != nil {
		r := rr[Query{3, -1, -1, true}]
		if !r.Available || len(r.Data) != 4 || binary.LittleEndian.Uint16(r.Data)&^uint16(0x1800) != uint16(flags)&^uint16(0x1800) || binary.LittleEndian.Uint16(r.Data[2:]) != uint16(flag2) {
			return out, fmt.Errorf("transient profile evidence changed")
		}
	}
	for _, f := range []struct {
		key      string
		record   uint16
		min, max int
		offset   int
		target   **int
	}{{"Sez0003.Prt0003", 116, -128, 127, 0, &out.Acceleration}, {"Emulazione.SmagrimentoMin", 180, 0, 255, 0, &out.IdleLeaning}, {"Emulazione.Prt0012", 106, 0, 255, 0, &out.CutoffPetrol}, {"MappaCoefficientiK.SmagrimentoExtra", 22, 0, 255, 0, &out.MazdaLeaning}, {"Emulazione.SmagrimentoRientroCutoff", 136, 0, 255, 100, &out.CutoffCorrection}, {"Emulazione.NumeroIniettateSmagrimento", 137, 0, 255, 0, &out.CutoffCorrectionInjections}} {
		n, e := strconv.Atoi(v[f.key])
		if e != nil || n < f.min || n > f.max {
			continue
		}
		if reads != nil {
			r := rr[Query{f.record, -1, -1, false}]
			if !r.Available {
				continue
			}
			if len(r.Data) != 1 || r.Data[0] != byte(n) {
				return out, fmt.Errorf("transient setting evidence changed")
			}
		}
		value := n - f.offset
		*f.target = &value
	}
	if out.Acceleration == nil && out.IdleLeaning == nil && out.CutoffPetrol == nil && out.MazdaLeaning == nil && out.CutoffCorrection == nil && out.CutoffCorrectionInjections == nil {
		return out, fmt.Errorf("transient settings are unavailable")
	}
	return out, nil
}
func EditTransientSetup(data []byte, edit TransientEdit) ([]byte, error) {
	if edit.CutoffCorrection == nil && edit.CutoffCorrectionInjections == nil && edit.MazdaLeaning == nil && edit.Acceleration == nil && edit.IdleEnabled == nil && edit.IdlePercent == nil && edit.CutoffEnabled == nil && edit.CutoffInjections == nil {
		return nil, fmt.Errorf("choose transient changes")
	}
	doc, err := OpenDocument(data)
	if err != nil {
		return nil, err
	}
	before, err := ReadTransientSetup(doc, nil)
	if err != nil {
		return nil, err
	}
	changes := map[string]string{}
	for _, field := range []struct {
		requested, current *int
		key, label         string
		min, max, offset   int
	}{
		{edit.CutoffCorrection, before.CutoffCorrection, "Emulazione.SmagrimentoRientroCutoff", "cut-off correction", -100, 100, 100},
		{edit.CutoffCorrectionInjections, before.CutoffCorrectionInjections, "Emulazione.NumeroIniettateSmagrimento", "cut-off correction injections", 0, 254, 0},
	} {
		if field.requested == nil {
			continue
		}
		if field.current == nil {
			return nil, fmt.Errorf("%s is unavailable", field.label)
		}
		if *field.requested == *field.current {
			continue
		}
		if *field.requested < field.min || *field.requested > field.max {
			return nil, fmt.Errorf("choose %s from %d to %d", field.label, field.min, field.max)
		}
		changes[field.key] = strconv.Itoa(*field.requested + field.offset)
	}
	if edit.MazdaLeaning != nil {
		if before.MazdaLeaning == nil {
			return nil, fmt.Errorf("Mazda leaning is unavailable")
		}
		if *edit.MazdaLeaning != *before.MazdaLeaning {
			if *edit.MazdaLeaning < 0 || *edit.MazdaLeaning > 50 {
				return nil, fmt.Errorf("choose Mazda leaning from 0 to 50")
			}
			changes["MappaCoefficientiK.SmagrimentoExtra"] = strconv.Itoa(*edit.MazdaLeaning)
		}
	}
	if edit.Acceleration != nil {
		if before.Acceleration == nil {
			return nil, fmt.Errorf("acceleration response is unavailable")
		}
		if *edit.Acceleration < -50 || *edit.Acceleration > 50 {
			return nil, fmt.Errorf("choose acceleration response from−50 to50")
		}
		if *edit.Acceleration != *before.Acceleration {
			changes["Sez0003.Prt0003"] = strconv.Itoa(*edit.Acceleration)
		}
	}
	if edit.IdleEnabled != nil || edit.IdlePercent != nil {
		if before.IdleLeaning == nil {
			return nil, fmt.Errorf("idle-entry leaning is unavailable")
		}
		enabled := *before.IdleLeaning != 0
		if edit.IdleEnabled != nil {
			enabled = *edit.IdleEnabled
		}
		value := *before.IdleLeaning
		if !enabled {
			if edit.IdlePercent != nil {
				return nil, fmt.Errorf("enable idle-entry leaning before choosing its percentage")
			}
			value = 0
		} else if edit.IdlePercent != nil {
			if *edit.IdlePercent < 1 || *edit.IdlePercent > 99 {
				return nil, fmt.Errorf("choose idle-entry leaning from1 to99 percent")
			}
			value = *edit.IdlePercent
		} else if value == 0 {
			value = 6
		}
		if value != *before.IdleLeaning {
			changes["Emulazione.SmagrimentoMin"] = strconv.Itoa(value)
		}
	}

	if edit.CutoffEnabled != nil || edit.CutoffInjections != nil {
		if before.CutoffPetrol == nil {
			return nil, fmt.Errorf("petrol after cut-off is unavailable")
		}
		value := *before.CutoffPetrol
		enabled := value != 0
		if edit.CutoffEnabled != nil {
			enabled = *edit.CutoffEnabled
		}
		if !enabled {
			if edit.CutoffInjections != nil {
				return nil, fmt.Errorf("enable petrol after cut-off before choosing its injection count")
			}
			value = 0
		} else if edit.CutoffInjections != nil {
			if *edit.CutoffInjections < 1 || *edit.CutoffInjections > 255 {
				return nil, fmt.Errorf("choose petrol after cut-off from1 to255 injections")
			}
			value = *edit.CutoffInjections
		} else if value == 0 {
			value = 1
		}
		if value != *before.CutoffPetrol {
			changes["Emulazione.Prt0012"] = strconv.Itoa(value)
		}
	}
	if len(changes) == 0 {
		return append([]byte(nil), data...), nil
	}
	changes["Generale.Ufficiale"] = "0"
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
		return nil, fmt.Errorf("transient configuration fields missing")
	}
	return EncodeDocument(doc)
}
