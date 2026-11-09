package config

import (
	"fmt"
	"strconv"
)

// EngineSetup describes the legacy MODELLO_2568D controls. RPM input is encoded
// with cylinder count in scalar 20; scalar 52 stores physical cylinders minus 1.
type EngineSetup struct {
	Cylinders int    `json:"cylinders"`
	RPMInput  string `json:"rpm_input"`
	Weak      bool   `json:"weak"`
}

var engineSequences = map[int][8]int{
	3: {1, 2, 12},
	4: {1, 2, 4, 8},
	5: {1, 2, 12, 0, 16, 32},
	6: {1, 2, 12, 0, 16, 32, 192},
	8: {1, 2, 4, 8, 16, 32, 64, 128},
}

func ReadEngineSetup(doc Document, reads []ReadResult) (EngineSetup, error) {
	v := documentValues(doc)
	integer := func(key string, max int) (int, error) {
		n, e := strconv.Atoi(v[key])
		if e != nil || n < 0 || n > max {
			return 0, fmt.Errorf("invalid engine setting %s", key)
		}
		return n, nil
	}
	flags, e := integer("Generale.Flag1", 65535)
	if e != nil {
		return EngineSetup{}, e
	}
	flags2, e := integer("Generale.Flag2", 65535)
	if e != nil {
		return EngineSetup{}, e
	}
	if !ordinaryFlag1(uint64(flags)) || !ordinaryFlag2(uint64(flags2)) {
		return EngineSetup{}, fmt.Errorf("engine setup profile is not supported")
	}
	count, e := integer("Arricchimento.TipoIniezione", 255)
	if e != nil {
		return EngineSetup{}, e
	}
	count++
	if _, ok := engineSequences[count]; !ok {
		return EngineSetup{}, fmt.Errorf("this cylinder encoding is not supported")
	}
	raw, e := integer("Accensione-Cambio.NumeroCilindri", 255)
	if e != nil {
		return EngineSetup{}, e
	}
	s := EngineSetup{Cylinders: count, Weak: raw&0x40 != 0}
	switch raw & 0x3f {
	case 1:
		s.RPMInput = "single_coil"
	case 2:
		s.RPMInput = "dual_coil"
	case count:
		s.RPMInput = "tachometer"
	case 4:
		s.RPMInput = "tachometer_4"
	default:
		return EngineSetup{}, fmt.Errorf("this RPM input encoding is not supported")
	}
	// A cylinder edit rebuilds both sequence rows. Never stage it from fabricated
	// defaults for rows the ECU did not actually return.
	for row := 0; row < 2; row++ {
		for col := 0; col < 8; col++ {
			if _, e := integer(fmt.Sprintf("Sez0001.Prt%05d_%d", row, col), 255); e != nil {
				return EngineSetup{}, e
			}
		}
	}
	if reads != nil {
		rr := restoreReads(reads)
		for _, q := range []Query{{3, -1, -1, true}, {20, -1, -1, false}, {52, -1, -1, false}, {53, -1, -1, true}, {13, 0, -1, true}, {13, 1, -1, true}} {
			if !rr[q].Available {
				return EngineSetup{}, fmt.Errorf("engine setup is unavailable from this ECU")
			}
		}
	}
	return s, nil
}

// EditEngineSetup stages a complete configuration, including AEB's dependent
// sequence reset on a cylinder change. It never communicates with an ECU.
func EditEngineSetup(data []byte, desired EngineSetup) ([]byte, error) {
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	before, e := ReadEngineSetup(doc, nil)
	if e != nil {
		return nil, e
	}
	sequence, ok := engineSequences[desired.Cylinders]
	if !ok {
		return nil, fmt.Errorf("choose 3, 4, 5, 6 or 8 cylinders")
	}
	core := 0
	switch desired.RPMInput {
	case "single_coil":
		core = 1
	case "dual_coil":
		core = 2
	case "tachometer":
		core = desired.Cylinders
	case "tachometer_4":
		core = 4
	default:
		return nil, fmt.Errorf("choose a supported RPM input")
	}
	v := documentValues(doc)
	raw, _ := strconv.Atoi(v["Accensione-Cambio.NumeroCilindri"])
	raw = raw&0x80 | core // Preserve the separate RPM flag, replace strength only.
	if desired.Weak {
		raw |= 0x40
	}
	changes := map[string]string{
		"Accensione-Cambio.NumeroCilindri": strconv.Itoa(raw),
		"Arricchimento.TipoIniezione":      strconv.Itoa(desired.Cylinders - 1),
	}
	if desired.Cylinders != before.Cylinders {
		for col, mask := range sequence {
			slot := col
			if mask == 0 {
				slot = 0xb6
			}
			changes[fmt.Sprintf("Sez0001.Prt00000_%d", col)] = strconv.Itoa(slot)
			changes[fmt.Sprintf("Sez0001.Prt00001_%d", col)] = strconv.Itoa(mask)
		}
	}
	changed := false
	for key, value := range changes {
		if v[key] != value {
			changed = true
		}
	}
	if changed {
		changes["Generale.Ufficiale"] = "0"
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
	if len(changes) != 0 {
		return nil, fmt.Errorf("engine settings are missing from the configuration")
	}
	return EncodeDocument(doc)
}
