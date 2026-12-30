package config

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strconv"
)

type MapFactorChoice struct {
	Index int    `json:"index"`
	Label string `json:"label"`
	Raw   int    `json:"raw"`
}

var mapFactorChoices = []MapFactorChoice{{0, "1×", 128}, {1, "1.5×", 85}, {2, "2×", 64}, {3, "2.5×", 51}}

type MapFactor struct {
	Raw     int               `json:"raw"`
	Factor  float64           `json:"factor"`
	Choice  *int              `json:"choice,omitempty"`
	Label   string            `json:"label"`
	Options []MapFactorChoice `json:"options"`
}

func mapFactorValue(raw int) MapFactor {
	m := MapFactor{Raw: raw, Factor: 1, Label: "Custom", Options: mapFactorChoices}
	if raw != 0 {
		m.Factor = 128 / float64(raw)
	}
	for _, c := range mapFactorChoices {
		if c.Raw == raw {
			index := c.Index
			m.Choice = &index
			m.Label = c.Label
		}
	}
	return m
}
func ReadMapFactor(doc Document, reads []ReadResult) (MapFactor, error) {
	v := documentValues(doc)
	f1, e1 := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	f2, e2 := strconv.ParseUint(v["Generale.Flag2"], 10, 16)
	if e1 != nil || e2 != nil || !ordinaryFlag1(f1) || !ordinaryFlag2(f2) || v["Generale.Centralina"] != "MODELLO_2568D" {
		return MapFactor{}, fmt.Errorf("map K profile is not supported")
	}
	raw, e := strconv.Atoi(v["Sez0005.Prt0002"])
	if e != nil || raw < 0 || raw > 255 {
		return MapFactor{}, fmt.Errorf("invalid map K value")
	}
	if reads != nil {
		rr := restoreReads(reads)
		flags, r := rr[Query{3, -1, -1, true}], rr[Query{188, -1, -1, false}]
		if !flags.Available || len(flags.Data) != 4 || uint64(binary.LittleEndian.Uint16(flags.Data))&^uint64(0x1800) != f1&^uint64(0x1800) || uint64(binary.LittleEndian.Uint16(flags.Data[2:])) != f2 || !r.Available || len(r.Data) != 1 || int(r.Data[0]) != raw {
			return MapFactor{}, fmt.Errorf("map K requires a complete matching ECU read")
		}
	}
	return mapFactorValue(raw), nil
}
func EditMapFactor(data []byte, index int) ([]byte, error) {
	if index < 0 || index >= len(mapFactorChoices) {
		return nil, fmt.Errorf("choose map K 1, 1.5, 2 or 2.5")
	}
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	before, e := ReadMapFactor(doc, nil)
	if e != nil {
		return nil, e
	}
	raw := mapFactorChoices[index].Raw
	if raw == before.Raw {
		return bytes.Clone(data), nil
	}
	for i := range doc {
		for j := range doc[i].Entries {
			entry := &doc[i].Entries[j]
			if doc[i].Name == "Sez0005" && entry.Key == "Prt0002" {
				entry.Value = strconv.Itoa(raw)
				return EncodeDocument(doc)
			}
		}
	}
	return nil, fmt.Errorf("map K field is missing")
}
func describeMapFactor(d *Difference, key string, av, bv map[string]string) {
	if key != "Sez0005.Prt0002" {
		return
	}
	d.Label = "Map K"
	display := func(s string) string {
		raw, e := strconv.Atoi(s)
		if e != nil || raw < 0 || raw > 255 {
			return s
		}
		m := mapFactorValue(raw)
		if m.Choice == nil {
			return fmt.Sprintf("Custom · %.4g×", m.Factor)
		}
		return m.Label
	}
	d.Before = display(av[key])
	d.After = display(bv[key])
}
