package config

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

// BankCorrection keeps the twelve signed values used by AEB's Bank2 control.
// Its native simple editor sets every point to the requested correction level.
// These indices are not cylinder numbers, and no percent unit is inferred.
type BankCorrection struct {
	Values  [12]int `json:"values"`
	Uniform *int    `json:"uniform,omitempty"`
}

func ReadBankCorrection(doc Document, reads []ReadResult) (BankCorrection, error) {
	var out BankCorrection
	values := documentValues(doc)
	flag1, e1 := strconv.ParseUint(values["Generale.Flag1"], 10, 16)
	flag2, e2 := strconv.ParseUint(values["Generale.Flag2"], 10, 16)
	if e1 != nil || e2 != nil || !ordinaryFlag1(flag1) || !ordinaryFlag2(flag2) || values["Generale.Centralina"] != "MODELLO_2568D" {
		return out, fmt.Errorf("bank correction profile is not supported")
	}
	// All established ordinary Flag1 profiles have bit2 clear (two banks).
	// Do not widen the compatible profile to invent a one-bank editor.
	rr := restoreReads(reads)
	if reads != nil {
		flags, bank := rr[Query{3, -1, -1, true}], rr[Query{158, -1, -1, true}]
		if !flags.Available || len(flags.Data) != 4 || binary.LittleEndian.Uint16(flags.Data)&^uint16(0x1800) != uint16(flag1)&^uint16(0x1800) || binary.LittleEndian.Uint16(flags.Data[2:]) != uint16(flag2) {
			return out, fmt.Errorf("bank correction profile evidence changed")
		}
		if !bank.Available || len(bank.Data) != 12 {
			return out, fmt.Errorf("bank correction is unavailable")
		}
	}
	uniform := true
	for i := range out.Values {
		n, e := signedBankCorrection(values, i)
		if e != nil {
			return out, e
		}
		out.Values[i] = int(n)
		if reads != nil && int(int8(rr[Query{158, -1, -1, true}].Data[i])) != out.Values[i] {
			return out, fmt.Errorf("bank correction evidence changed")
		}
		if i > 0 && out.Values[i] != out.Values[0] {
			uniform = false
		}
	}
	if uniform {
		n := out.Values[0]
		out.Uniform = &n
	}
	return out, nil
}

// EditBankCorrection follows the simple AEB Enter handler: replace all12 points.
// Reading or staging never writes to an ECU. A uniform custom no-op is exact.
func EditBankCorrection(data []byte, level int) ([]byte, error) {
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	before, e := ReadBankCorrection(doc, nil)
	if e != nil {
		return nil, e
	}
	if before.Uniform != nil && *before.Uniform == level {
		return append([]byte(nil), data...), nil
	}
	if level < -20 || level > 20 {
		return nil, fmt.Errorf("choose a bank correction from −20 to 20")
	}
	changes := map[string]string{"Generale.Ufficiale": "0"}
	for i := range before.Values {
		changes[fmt.Sprintf("Iniezione.CorrSecondaBancata%d", i)] = strconv.Itoa(level)
	}
	for i := range doc {
		for j := range doc[i].Entries {
			entry := &doc[i].Entries[j]
			key := doc[i].Name + "." + entry.Key
			if v, ok := changes[key]; ok {
				entry.Value = v
				delete(changes, key)
			}
		}
	}
	if len(changes) != 0 {
		return nil, fmt.Errorf("bank correction fields are missing")
	}
	return EncodeDocument(doc)
}
