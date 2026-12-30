package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestInjectionStrategyMatchesAllNativeReadCombinations(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/injection_strategy_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var native struct {
		SHA   string   `json:"exe_sha256"`
		Cases [][2]int `json:"read_cases"`
	}
	if e = json.Unmarshal(b, &native); e != nil || native.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(native.Cases) != 8 {
		t.Fatal("native strategy evidence", e)
	}
	before, _ := fullTankFixture(t)
	for _, c := range native.Cases {
		for _, turbo := range []bool{false, true} {
			f1, f2, f4 := 0x2480, 137, 0
			if c[0]&1 != 0 {
				f1 |= 64
			}
			if c[0]&2 != 0 {
				f2 |= 16384
			}
			if c[0]&4 != 0 {
				f4 |= 64
			}
			if turbo {
				f2 |= 32
			}
			data := before.Data
			for _, v := range []struct {
				key   string
				value int
			}{{"Flag1", f1}, {"Flag2", f2}, {"Flag4", f4}} {
				data = mutateConfiguration(t, data, "Generale", v.key, strconv.Itoa(v.value))
			}
			got, e := ReadInjectionStrategy(mustDoc(t, data), nil)
			if e != nil || got.Code != c[1] || got.Turbo != turbo {
				t.Fatal("native read mismatch", c, turbo, got, e)
			}
		}
	}
}
func TestInjectionStrategyRequiresExactLiveEvidenceAndCannotBeChangedByEngineEdit(t *testing.T) {
	t.Parallel()
	before, _ := fullTankFixture(t)
	doc := mustDoc(t, before.Data)
	for _, kind := range []string{"measured", "missing", "unavailable", "short", "stale", "flag4-changed"} {
		t.Run(kind, func(t *testing.T) {
			reads := append([]ReadResult(nil), before.Reads...)
			for i := range reads {
				if reads[i].Record == 192 {
					reads[i].Data = bytes.Clone(reads[i].Data)
					switch kind {
					case "missing":
						reads[i].Query.Record = 999
					case "unavailable":
						reads[i].Available = false
					case "short":
						reads[i].Data = []byte{0}
					case "stale":
						reads[i].Data[0] ^= 1
					case "flag4-changed":
						binary.LittleEndian.PutUint16(reads[i].Data[2:], 64)
					}
				}
			}
			got, e := ReadInjectionStrategy(doc, reads)
			if (kind == "measured") != (e == nil) {
				t.Fatal(kind, got, e)
			}
		})
	}
	before = engineFixture(t)
	doc = mustDoc(t, before.Data)
	setup, e := ReadEngineSetup(doc, nil)
	if e != nil {
		t.Fatal(e)
	}
	setup.Weak = !setup.Weak
	edited, e := EditEngineSetup(before.Data, setup)
	if e != nil {
		t.Fatal(e)
	}
	original, _ := ReadInjectionStrategy(doc, nil)
	after, e := ReadInjectionStrategy(mustDoc(t, edited), nil)
	if e != nil || original != after {
		t.Fatal("engine edit changed strategy", e)
	}
}
