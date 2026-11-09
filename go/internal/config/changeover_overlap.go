package config

import (
	"fmt"
	"strconv"
)

// ChangeoverOverlap retains AEB's twenty-millisecond scalar109 ticks.
// Existing custom values remain readable and unchanged until explicitly edited.
type ChangeoverOverlap struct {
	Milliseconds int `json:"milliseconds"`
}

func readChangeoverOverlap(doc Document, reads []ReadResult) (*ChangeoverOverlap, error) {
	n, e := strconv.ParseUint(documentValues(doc)["Accensione-Cambio.TempoSovrapposizione"], 10, 8)
	if e != nil {
		return nil, fmt.Errorf("invalid changeover overlap")
	}
	if reads != nil {
		r := restoreReads(reads)[Query{109, -1, -1, false}]
		if !r.Available || len(r.Data) != 1 || r.Data[0] != byte(n) {
			return nil, fmt.Errorf("changeover overlap is unavailable or changed")
		}
	}
	return &ChangeoverOverlap{Milliseconds: int(n) * 20}, nil
}
