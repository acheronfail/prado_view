package config

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

const partialPetrolDisabledMask = uint64(0x2000)

type PetrolOperation struct {
	MinimumGas    *MinimumGasFallback  `json:"minimum_gas,omitempty"`
	Partial       bool                 `json:"partial"`
	CanPartial    bool                 `json:"can_partial"`
	IdleMode      string               `json:"idle_mode"`
	IdleRPM       uint16               `json:"idle_rpm"`
	HighMode      string               `json:"high_mode"`
	HighRPM       uint16               `json:"high_rpm"`
	UpperRPM      uint16               `json:"upper_rpm"`
	Threshold     ExtraInjectionTiming `json:"threshold"`
	Contribution  ExtraInjectionTiming `json:"contribution"`
	CanIdle       bool                 `json:"can_idle"`
	CanHigh       bool                 `json:"can_high"`
	CanContribute bool                 `json:"can_contribute"`
}
type PetrolOperationEdit struct {
	MinimumGas   *bool    `json:"minimum_gas,omitempty"`
	Partial      *bool    `json:"partial,omitempty"`
	IdleMode     *string  `json:"idle_mode,omitempty"`
	IdleRPM      *int     `json:"idle_rpm,omitempty"`
	HighMode     *string  `json:"high_mode,omitempty"`
	HighRPM      *int     `json:"high_rpm,omitempty"`
	UpperRPM     *int     `json:"upper_rpm,omitempty"`
	Threshold    *float64 `json:"threshold_ms,omitempty"`
	Contribution *float64 `json:"contribution_ms,omitempty"`
}

func ReadPetrolOperation(doc Document, reads []ReadResult) (PetrolOperation, error) {
	var out PetrolOperation
	v := documentValues(doc)
	f1, e1 := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	f2, e2 := strconv.ParseUint(v["Generale.Flag2"], 10, 16)
	if e1 != nil || e2 != nil || !ordinaryFlag1(f1) || !ordinaryFlag2(f2) || v["Generale.Centralina"] != "MODELLO_2568D" {
		return out, fmt.Errorf("petrol operation profile is not supported")
	}
	keys := []string{"Sez0004.Prt00010", "Sez0004.Prt00011", "Sez0004.Prt00012", "Sez0004.Prt00013", "Sez0004.Prt00000", "Sez0004.Prt00001", "Sez0004.Prt0003"}
	words := make([]uint16, len(keys))
	for i, key := range keys {
		n, e := strconv.ParseUint(v[key], 10, 16)
		if e != nil {
			return out, fmt.Errorf("petrol operation settings are incomplete")
		}
		words[i] = uint16(n)
	}
	if reads != nil {
		rr := restoreReads(reads)
		flags := rr[Query{3, -1, -1, true}]
		if !flags.Available || len(flags.Data) != 4 || uint64(binary.LittleEndian.Uint16(flags.Data))&^uint64(0x1800) != f1&^uint64(0x1800) || uint64(binary.LittleEndian.Uint16(flags.Data[2:])) != f2 {
			return out, fmt.Errorf("petrol operation flags changed")
		}
		for _, group := range []struct {
			q      Query
			values []uint16
		}{{Query{160, -1, -1, true}, words[:4]}, {Query{161, -1, -1, true}, words[4:6]}, {Query{100, -1, -1, false}, words[6:]}} {
			r := rr[group.q]
			if !r.Available || len(r.Data) != 2*len(group.values) {
				return out, fmt.Errorf("petrol operation settings are unavailable")
			}
			for i, n := range group.values {
				if binary.LittleEndian.Uint16(r.Data[2*i:]) != n {
					return out, fmt.Errorf("petrol operation settings changed")
				}
			}
		}
		version := rr[Query{21, -1, -1, false}]
		caps := rr[Query{194, -1, -1, true}]
		if version.Available && len(version.Data) != 1 || caps.Available && len(caps.Data) != 30 {
			return out, fmt.Errorf("petrol operation capability data is malformed")
		}
		modern := version.Available && version.Data[0] >= 2
		out.CanIdle = modern || caps.Available && caps.Data[16]&1 != 0
		out.CanHigh = out.CanIdle
		out.CanContribute = modern || caps.Available && caps.Data[16]&2 != 0
		out.CanPartial = out.CanIdle || out.CanContribute
	} else {
		out.CanIdle = true
		out.CanHigh = true
		out.CanContribute = true
		out.CanPartial = true
	}
	out.Partial = f2&partialPetrolDisabledMask == 0
	out.IdleRPM = words[4]
	out.HighRPM = words[5]
	out.UpperRPM = words[6]
	out.Threshold = ExtraInjectionTiming{Raw: words[3], Milliseconds: extraMilliseconds(words[3])}
	out.Contribution = ExtraInjectionTiming{Raw: words[1], Milliseconds: extraMilliseconds(words[1])}
	switch {
	case f2&256 != 0 && out.IdleRPM != 0:
		out.IdleMode = "petrol"
	case f2&256 == 0 && out.IdleRPM == 0:
		out.IdleMode = "gas"
	default:
		out.IdleMode = "return"
	}
	// Native numeric display rounds to0.01ms before its integer getter adds
	//0.5 and truncates. Exhaustive native widget execution establishes11522 as
	// the first timing word classed as30, independent of float rounding here.
	switch {
	case f2&128 != 0:
		out.HighMode = "contribution"
	case out.HighRPM >= 8500 && words[3] >= 11522:
		out.HighMode = "gas"
	default:
		out.HighMode = "petrol"
	}
	if minimum, e := ReadMinimumGasFallback(doc, reads); e == nil {
		out.MinimumGas = &minimum
	}
	return out, nil
}

func EditPetrolOperation(data []byte, edit PetrolOperationEdit) ([]byte, error) {
	if edit.MinimumGas == nil && edit.Partial == nil && edit.IdleMode == nil && edit.IdleRPM == nil && edit.HighMode == nil && edit.HighRPM == nil && edit.UpperRPM == nil && edit.Threshold == nil && edit.Contribution == nil {
		return nil, fmt.Errorf("choose petrol operation changes")
	}
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	before, e := ReadPetrolOperation(doc, nil)
	if e != nil {
		return nil, e
	}
	v := documentValues(doc)
	flags, _ := strconv.ParseUint(v["Generale.Flag2"], 10, 16)
	changes := map[string]string{}
	if edit.MinimumGas != nil {
		if before.MinimumGas == nil || !before.MinimumGas.CanEdit {
			return nil, fmt.Errorf("minimum gas-time fallback is unavailable")
		}
		if *edit.MinimumGas != before.MinimumGas.Enabled {
			f3, _ := strconv.ParseUint(v["Generale.Flag3"], 10, 16)
			f3 &^= minimumGasFallbackMask
			if *edit.MinimumGas {
				f3 |= minimumGasFallbackMask
			}
			changes["Generale.Flag3"] = strconv.FormatUint(f3, 10)
		}
	}
	idle, high := before.IdleMode, before.HighMode
	if edit.IdleMode != nil {
		idle = *edit.IdleMode
		if idle != "gas" && idle != "return" && idle != "petrol" {
			return nil, fmt.Errorf("choose an idle fuel mode")
		}
		if idle != before.IdleMode {
			flags &^= 256
			if idle == "petrol" {
				flags |= 256
			}
			rpm := 1100
			if idle == "gas" {
				rpm = 0
			}
			changes["Sez0004.Prt00000"] = strconv.Itoa(rpm)
		}
	}
	setHigh := func(mode string) {
		flags &^= 128
		rpm, threshold, contribution := 4500, 5859, 0
		if mode == "gas" {
			rpm = 8500
			threshold = 11719
		}
		if mode == "contribution" {
			flags |= 128
			contribution = 781
		}
		changes["Sez0004.Prt00001"] = strconv.Itoa(rpm)
		changes["Sez0004.Prt0003"] = "9000"
		changes["Sez0004.Prt00011"] = strconv.Itoa(contribution)
		changes["Sez0004.Prt00013"] = strconv.Itoa(threshold)
		high = mode
	}
	if edit.Partial != nil && *edit.Partial != before.Partial {
		if *edit.Partial {
			flags &^= partialPetrolDisabledMask
		} else {
			flags |= partialPetrolDisabledMask
			if high != "gas" {
				setHigh("gas")
			}
		}
	}
	if edit.HighMode != nil {
		requested := *edit.HighMode
		if requested != "gas" && requested != "petrol" && requested != "contribution" {
			return nil, fmt.Errorf("choose a high-RPM fuel mode")
		}
		// A later explicit mode selection follows the partial-checkbox callback.
		if requested != high {
			setHigh(requested)
		}
	}
	for _, f := range []struct {
		value    *int
		current  uint16
		key      string
		min, max int
		active   bool
	}{{edit.IdleRPM, before.IdleRPM, "Sez0004.Prt00000", 0, 2000, idle != "gas"}, {edit.HighRPM, before.HighRPM, "Sez0004.Prt00001", 100, 9000, high != "gas"}, {edit.UpperRPM, before.UpperRPM, "Sez0004.Prt0003", 100, 9000, high != "gas"}} {
		if f.value == nil {
			continue
		}
		if *f.value == int(f.current) && changes[f.key] == "" {
			continue
		}
		if !f.active || *f.value < f.min || *f.value > f.max {
			return nil, fmt.Errorf("choose an active petrol RPM value within its limits")
		}
		changes[f.key] = strconv.Itoa(*f.value)
	}
	for _, f := range []struct {
		value   *float64
		current ExtraInjectionTiming
		key     string
		min     float64
		active  bool
	}{{edit.Threshold, before.Threshold, "Sez0004.Prt00013", 0, high != "gas"}, {edit.Contribution, before.Contribution, "Sez0004.Prt00011", .5, high == "contribution"}} {
		if f.value == nil {
			continue
		}
		if *f.value == f.current.Milliseconds && changes[f.key] == "" {
			continue
		}
		if !f.active || *f.value < f.min || !extraGrid(*f.value, 30, 100) {
			return nil, fmt.Errorf("choose an active petrol timing in 0.01 ms steps")
		}
		changes[f.key] = strconv.Itoa(int(extraTicks(*f.value)))
	}
	if strconv.FormatUint(flags, 10) != v["Generale.Flag2"] {
		changes["Generale.Flag2"] = strconv.FormatUint(flags, 10)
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
	if len(changes) != 0 {
		return nil, fmt.Errorf("petrol operation fields are missing")
	}
	return EncodeDocument(doc)
}
