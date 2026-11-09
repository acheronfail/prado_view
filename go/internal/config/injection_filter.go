package config

import (
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
)

// InjectionFilter uses AEB's displayed scale. The matrix and release curve
// intentionally have no physical unit: the recovered helpers establish their
// encoding, not a percentage or an injection-time interpretation.
type InjectionFilter struct {
	RPM       []int       `json:"rpm"`
	TimeMS    []float64   `json:"time_ms"`
	Values    [][]float64 `json:"values"`
	Release   []int       `json:"release"`
	MaximumMS float64     `json:"maximum_ms"`
}

// ReadInjectionFilter supports the audited ordinary 12x12 profile. Nil reads
// means a saved file. Live views require every value to match a positive read;
// exporter defaults must never masquerade as measurements from an ECU.
func ReadInjectionFilter(doc Document, reads []ReadResult) (InjectionFilter, error) {
	var out InjectionFilter
	v := documentValues(doc)
	f1, e1 := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	f2, e2 := strconv.ParseUint(v["Generale.Flag2"], 10, 16)
	if e1 != nil || e2 != nil || !ordinaryFlag1(f1) || !ordinaryFlag2(f2) || v["Generale.Centralina"] != "MODELLO_2568D" || v["MappaCoefficientiK.NumeroRighe"] != "12" || v["MappaCoefficientiK.NumeroColonne"] != "12" {
		return out, fmt.Errorf("injection filter profile is not supported")
	}
	rr := restoreReads(reads)
	if reads != nil {
		flags, clock := rr[Query{3, -1, -1, true}], rr[Query{121, -1, -1, false}]
		if !flags.Available || len(flags.Data) != 4 || uint64(binary.LittleEndian.Uint16(flags.Data))&^uint64(0x1800) != f1&^uint64(0x1800) || uint64(binary.LittleEndian.Uint16(flags.Data[2:])) != f2 || !clock.Available || len(clock.Data) != 2 || binary.LittleEndian.Uint16(clock.Data) != 2560 {
			return out, fmt.Errorf("injection filter profile evidence changed")
		}
	}
	value := func(key string, q Query, index, count, width int) (int, error) {
		n, e := strconv.ParseUint(v[key], 10, width*8)
		if e != nil {
			return 0, fmt.Errorf("invalid injection filter parameter %s", key)
		}
		if reads != nil {
			r := rr[q]
			if !r.Available || len(r.Data) != count*width {
				return 0, fmt.Errorf("injection filter parameter is unavailable")
			}
			raw := uint64(r.Data[index*width])
			if width == 2 {
				raw = uint64(binary.LittleEndian.Uint16(r.Data[index*2:]))
			}
			if n != raw {
				return 0, fmt.Errorf("injection filter parameter evidence changed")
			}
		}
		return int(n), nil
	}
	for i := 0; i < 12; i++ {
		rpm, e := value(fmt.Sprintf("RiferimentiGiriK.RifGiriK%d", i), Query{61, -1, -1, true}, i, 12, 2)
		if e != nil {
			return out, e
		}
		time, e := value(fmt.Sprintf("Sez0003.Prt0001%d", i), Query{114, -1, -1, true}, i, 12, 2)
		if e != nil {
			return out, e
		}
		release, e := value(fmt.Sprintf("Sez0003.Prt0002%d", i), Query{115, -1, -1, true}, i, 12, 1)
		if e != nil {
			return out, e
		}
		out.RPM = append(out.RPM, rpm)
		out.TimeMS = append(out.TimeMS, float64(time)/1000)
		out.Release = append(out.Release, release)
		row := make([]float64, 12)
		for c := range row {
			raw, e := value(fmt.Sprintf("Sez0003.Prt0000%d_%d", i, c), Query{113, i, -1, true}, c, 12, 1)
			if e != nil {
				return out, e
			}
			row[c] = float64(raw) / 5
		}
		out.Values = append(out.Values, row)
	}
	maximum, e := value("TInjFiltro.TInjFiltro6", Query{152, -1, -1, true}, 6, 8, 2)
	if e != nil {
		return out, e
	}
	// Real numeric-widget precision is .02 ms, applied after the timer getter.
	out.MaximumMS = math.Round(float64(maximum)*.00256*50) / 50
	return out, nil
}
