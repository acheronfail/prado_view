package config

import (
	"encoding/json"
	"os"
	"testing"
)

func TestPetrolExtensionsNativeRoutingEvidence(t *testing.T) {
	data, e := os.ReadFile("../../research/petrol_extensions_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var proof struct {
		SHA     string              `json:"exe_sha256"`
		Minimum [][]json.RawMessage `json:"minimum_cases"`
		Partial [][]json.RawMessage `json:"partial_cases"`
		Gate    [][]json.RawMessage `json:"minimum_gate"`
		Timing  [][]json.RawMessage `json:"timing_routing"`
		Radio   [][]json.RawMessage `json:"radio_setter"`
	}
	if e = json.Unmarshal(data, &proof); e != nil || proof.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(proof.Minimum) != 192 || len(proof.Partial) != 80 || len(proof.Gate) != 40 || len(proof.Timing) != 6 || len(proof.Radio) != 16 {
		t.Fatal("native extension evidence", e)
	}
	number := func(row []json.RawMessage, i int) int {
		var n int
		if e := json.Unmarshal(row[i], &n); e != nil {
			t.Fatal(e)
		}
		return n
	}
	bit := func(row []json.RawMessage, i int) bool {
		var b bool
		if e := json.Unmarshal(row[i], &b); e != nil {
			t.Fatal(e)
		}
		return b
	}
	for _, row := range proof.Minimum {
		want := number(row, 0)
		if !bit(row, 2) {
			if bit(row, 3) {
				want |= 0x8000
			} else {
				want &^= 0x8000
			}
		}
		if number(row, 5) != want {
			t.Fatal("minimum-time option is not Flag3 bit15")
		}
	}
	for _, row := range proof.Partial {
		want := number(row, 0)
		if !bit(row, 2) {
			if bit(row, 1) {
				want &^= 0x2000
			} else {
				want |= 0x2000
			}
		}
		if number(row, 5) != want || bit(row, 6) != (!bit(row, 2) && want&0x2000 != 0 && !bit(row, 3)) {
			t.Fatal("inverted partial-petrol dependency changed")
		}
	}
	for _, row := range proof.Gate {
		if bit(row, 4) || bit(row, 5) != (bit(row, 0) && number(row, 1)&2 != 0 && !bit(row, 2)) {
			t.Fatal("visibility and capability were conflated")
		}
	}
	for _, row := range proof.Timing {
		want := number(row, 0) != 0 && bit(row, 1)
		if bit(row, 2) != want || bit(row, 3) != want {
			t.Fatal("timing access routing changed")
		}
	}
	for _, row := range proof.Radio {
		want := bit(row, 0) != bit(row, 1) && bit(row, 1) && !bit(row, 2) && bit(row, 3)
		if bit(row, 4) != want {
			t.Fatal("native radio-property callback dependency changed")
		}
	}
	// The existing ordinary profile must not claim new complete-file support
	// merely because a checkbox handler's individual flag write was recovered.
	for _, f2 := range []uint64{1, 9, 129, 137, 257, 265, 385, 393} {
		if ordinaryFlag2(f2 | 0x2000) {
			t.Fatal("unaudited partial-off profile admitted")
		}
	}
}
