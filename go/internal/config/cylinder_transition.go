package config

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

// CylinderTransition uses AEB's four-word record226. Only word2 is the
// injection-count input; the Enter handler also clears control word0.
type CylinderTransition struct {
	Injections int `json:"injections"`
}

func readCylinderTransition(doc Document, reads []ReadResult) (*CylinderTransition, error) {
	values := documentValues(doc)
	r := restoreReads(reads)[Query{226, -1, -1, true}]
	if reads != nil && (!r.Available || len(r.Data) != 8) {
		return nil, fmt.Errorf("cylinder transition is unavailable")
	}
	var words [4]uint16
	for i := range words {
		n, err := strconv.ParseUint(values["Accensione-Cambio.Prt0025"+strconv.Itoa(i)], 10, 16)
		if err != nil {
			return nil, fmt.Errorf("invalid cylinder transition configuration")
		}
		words[i] = uint16(n)
		if reads != nil && binary.LittleEndian.Uint16(r.Data[2*i:]) != words[i] {
			return nil, fmt.Errorf("cylinder transition evidence changed")
		}
	}
	return &CylinderTransition{Injections: int(words[2])}, nil
}
