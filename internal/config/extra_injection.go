package config

import (
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
)

type ExtraInjectionTiming struct {
	Raw          uint16  `json:"raw"`
	Milliseconds float64 `json:"milliseconds"`
}
type ExtraInjectionSetup struct {
	Enabled     bool                  `json:"enabled"`
	Cut         *bool                 `json:"cut,omitempty"`
	GasTime     *ExtraInjectionTiming `json:"gas_time,omitempty"`
	Recognition *ExtraInjectionTiming `json:"recognition,omitempty"`
}
type ExtraInjectionEdit struct {
	Enabled     *bool    `json:"enabled,omitempty"`
	Cut         *bool    `json:"cut,omitempty"`
	GasTime     *float64 `json:"gas_time_ms,omitempty"`
	Recognition *float64 `json:"recognition_ms,omitempty"`
}

func extraMilliseconds(raw uint16) float64 { return math.Round(float64(raw)*.00256*100) / 100 }
func extraTicks(ms float64) uint16 {
	scale := float64(2560)
	scale = scale / 4000 * .004
	return uint16(math.Trunc(ms/scale + .5))
}
func extraGrid(ms, max, steps float64) bool {
	return !math.IsNaN(ms) && !math.IsInf(ms, 0) && ms >= 0 && ms <= max && math.Abs(ms*steps-math.Round(ms*steps)) < 1e-8
}

func ReadExtraInjectionSetup(doc Document, reads []ReadResult) (ExtraInjectionSetup, error) {
	var out ExtraInjectionSetup
	v := documentValues(doc)
	f1, e1 := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	f2, e2 := strconv.ParseUint(v["Generale.Flag2"], 10, 16)
	if e1 != nil || e2 != nil || !ordinaryFlag1(f1) || !ordinaryFlag2(f2) || v["Generale.Centralina"] != "MODELLO_2568D" {
		return out, fmt.Errorf("extra-injection profile is not supported")
	}
	rr := restoreReads(reads)
	if reads != nil {
		f := rr[Query{3, -1, -1, true}]
		if !f.Available || len(f.Data) != 4 || uint64(binary.LittleEndian.Uint16(f.Data))&^uint64(0x1800) != f1&^uint64(0x1800) || uint64(binary.LittleEndian.Uint16(f.Data[2:])) != f2 {
			return out, fmt.Errorf("extra-injection flags changed")
		}
	}
	out.Enabled = f1&extraInjectionDisabledMask == 0
	f3, e3 := strconv.ParseUint(v["Generale.Flag3"], 10, 16)
	f4, e4 := strconv.ParseUint(v["Generale.Flag4"], 10, 16)
	if e3 == nil && e4 == nil {
		r := rr[Query{192, -1, -1, true}]
		if reads == nil || r.Available {
			if reads != nil && (len(r.Data) != 4 || binary.LittleEndian.Uint16(r.Data) != uint16(f3) || binary.LittleEndian.Uint16(r.Data[2:]) != uint16(f4)) {
				return out, fmt.Errorf("extra-injection cut flags changed")
			}
			cut := f3&1 != 0
			out.Cut = &cut
		}
	}
	var words [3]uint16
	valid := true
	for i := range words {
		n, e := strconv.ParseUint(v[fmt.Sprintf("Iniezione.TempiExtraIniettate%d", i)], 10, 16)
		if e != nil {
			valid = false
			break
		}
		words[i] = uint16(n)
	}
	if valid {
		r := rr[Query{155, -1, -1, true}]
		if reads == nil || r.Available {
			if reads != nil {
				if len(r.Data) != 6 {
					return out, fmt.Errorf("extra-injection timing vector is malformed")
				}
				for i, n := range words {
					if binary.LittleEndian.Uint16(r.Data[2*i:]) != n {
						return out, fmt.Errorf("extra-injection timings changed")
					}
				}
			}
			out.GasTime = &ExtraInjectionTiming{Raw: words[1], Milliseconds: extraMilliseconds(words[1])}
		}
	}
	if n, e := strconv.ParseUint(v["Iniezione.TempoMaxExtraInjBenz"], 10, 16); e == nil {
		r := rr[Query{156, -1, -1, false}]
		if reads == nil || r.Available {
			if reads != nil && (len(r.Data) != 2 || binary.LittleEndian.Uint16(r.Data) != uint16(n)) {
				return out, fmt.Errorf("extra-injection recognition changed")
			}
			out.Recognition = &ExtraInjectionTiming{Raw: uint16(n), Milliseconds: extraMilliseconds(uint16(n))}
		}
	}
	return out, nil
}
func EditExtraInjectionSetup(data []byte, edit ExtraInjectionEdit) ([]byte, error) {
	if edit.Enabled == nil && edit.Cut == nil && edit.GasTime == nil && edit.Recognition == nil {
		return nil, fmt.Errorf("choose extra-injection changes")
	}
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	before, e := ReadExtraInjectionSetup(doc, nil)
	if e != nil {
		return nil, e
	}
	v := documentValues(doc)
	changes := map[string]string{}
	enabled := before.Enabled
	cut := before.Cut != nil && *before.Cut
	if edit.Cut != nil {
		if before.Cut == nil {
			return nil, fmt.Errorf("extra-injection cut is unavailable")
		}
		cut = *edit.Cut
		if cut != *before.Cut {
			flags, _ := strconv.ParseUint(v["Generale.Flag3"], 10, 16)
			if cut {
				flags |= 1
			} else {
				flags &^= 1
			}
			changes["Generale.Flag3"] = strconv.FormatUint(flags, 10)
		}
	}
	if edit.Enabled != nil && *edit.Enabled != before.Enabled {
		if cut {
			return nil, fmt.Errorf("turn off extra-injection cut before changing sensitivity")
		}
		enabled = *edit.Enabled
		flags, _ := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
		if enabled {
			flags &^= extraInjectionDisabledMask
		} else {
			flags |= extraInjectionDisabledMask
		}
		changes["Generale.Flag1"] = strconv.FormatUint(flags, 10)
	}
	for _, f := range []struct {
		value      *float64
		current    *ExtraInjectionTiming
		max, steps float64
		key        string
		gas        bool
	}{{edit.GasTime, before.GasTime, 3.6, 5, "Iniezione.TempiExtraIniettate1", true}, {edit.Recognition, before.Recognition, 20, 50, "Iniezione.TempoMaxExtraInjBenz", false}} {
		if f.value == nil {
			continue
		}
		if f.current == nil {
			return nil, fmt.Errorf("extra-injection timing is unavailable")
		}
		if *f.value == f.current.Milliseconds {
			continue
		}
		if f.gas && (cut || !enabled) {
			return nil, fmt.Errorf("enable sensitivity without cut before changing gas extra-injection time")
		}
		if !extraGrid(*f.value, f.max, f.steps) {
			return nil, fmt.Errorf("choose a valid extra-injection timing step")
		}
		changes[f.key] = strconv.Itoa(int(extraTicks(*f.value)))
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
		return nil, fmt.Errorf("extra-injection fields are missing")
	}
	return EncodeDocument(doc)
}
