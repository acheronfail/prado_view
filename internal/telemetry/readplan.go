package telemetry

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed prado_reads.json
var PradoReads []byte

type ReadSpec struct {
	Kind                 string `json:"kind"`
	Record               uint16 `json:"record"`
	Row                  int    `json:"row"`
	Column               int    `json:"column"`
	Vector               bool   `json:"vector"`
	ObservedPayloadBytes int    `json:"observed_payload_bytes"`
}
type ReadPlan struct {
	Name           string     `json:"name"`
	Identification string     `json:"identification_hex"`
	Version        byte       `json:"protocol_version"`
	Source         string     `json:"source"`
	Reads          []ReadSpec `json:"reads"`
}

func PradoPlan() (ReadPlan, error) {
	var p ReadPlan
	err := json.Unmarshal(PradoReads, &p)
	if err != nil {
		return p, err
	}
	for _, r := range p.Reads {
		if (r.Kind != "packet" && r.Kind != "parameter") || r.Record > 254 || r.Row < -1 || r.Row > 255 || r.Column < -1 || r.Column > 255 || r.Column >= 0 && r.Row < 0 {
			return p, fmt.Errorf("invalid embedded read profile")
		}
	}
	return p, nil
}
