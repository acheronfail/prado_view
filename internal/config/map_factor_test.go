package config

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"strconv"
	"testing"
)

func TestMapFactorMatchesNativeReadbacksAndChangesOnly188(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/map_factor_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var p struct {
		SHA      string `json:"exe_sha256"`
		Raw      []int  `json:"raw_values"`
		Readback [][3]float64
		Setters  [][3]int
		Handlers [][]json.RawMessage
	}
	if e = json.Unmarshal(b, &p); e != nil || p.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(p.Readback) != 256 || len(p.Setters) != 1024 || len(p.Handlers) != 48 {
		t.Fatal("incomplete native map-factor proof", e)
	}
	before := calibrationMapFixture(t)
	for _, x := range p.Readback {
		m := mapFactorValue(int(x[0]))
		if math.Abs(m.Factor-x[2]) > 1e-12 {
			t.Fatal("native readback differs", x, m)
		}
		known := false
		for i, n := range p.Raw {
			if n == m.Raw {
				known = true
				if m.Choice == nil || *m.Choice != i {
					t.Fatal("native exact choice differs")
				}
			}
		}
		if !known && m.Choice != nil {
			t.Fatal("custom byte normalised")
		}
	}
	for _, x := range p.Setters {
		if mapFactorChoices[x[1]].Raw != x[2] {
			t.Fatal("native setter differs")
		}
	}
	for _, raw := range []int{0, 1, 51, 64, 85, 128, 129, 255} {
		data := mutateConfiguration(t, before.Data, "Sez0005", "Prt0002", strconv.Itoa(raw))
		for choice := 0; choice < 4; choice++ {
			target, e := EditMapFactor(data, choice)
			if e != nil {
				t.Fatal(e)
			}
			av, bv := documentValues(mustDoc(t, data)), documentValues(mustDoc(t, target))
			if bv["Sez0005.Prt0002"] != strconv.Itoa(p.Raw[choice]) {
				t.Fatal("staged K differs")
			}
			for k, v := range av {
				if k != "Sez0005.Prt0002" && v != bv[k] {
					t.Fatal("map factor changed sibling/metadata", k)
				}
			}
			if raw == p.Raw[choice] && !bytes.Equal(target, data) {
				t.Fatal("no-op changed original bytes")
			}
		}
	}
}
func TestMapFactorLiveEvidenceIsRequiredForWholeLoad(t *testing.T) {
	t.Parallel()
	before, source := mapAxisFixture(t)
	source[Query{188, -1, -1, false}] = []byte{129}
	before = restoreReadback(t, source)
	target, e := EditMapFactor(before.Data, 1)
	if e != nil {
		t.Fatal(e)
	}
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	if len(plan.Writes) != 1 || plan.Writes[0].Record != 188 || !bytes.Equal(plan.Writes[0].Data, []byte{85}) {
		t.Fatal("incorrect K plan", plan)
	}
	for _, q := range []Query{{188, -1, -1, false}, {3, -1, -1, true}} {
		for _, bad := range []string{"missing", "short", "stale"} {
			current := Readback{Data: before.Data, Reads: append([]ReadResult(nil), before.Reads...)}
			for i := range current.Reads {
				if current.Reads[i].Query == q {
					raw := bytes.Clone(current.Reads[i].Data)
					switch bad {
					case "missing":
						current.Reads[i].Available = false
					case "short":
						raw = raw[:len(raw)-1]
					case "stale":
						raw[0]++
					}
					current.Reads[i].Data = raw
				}
			}
			if _, e := PlanRestore(current, target); e == nil {
				t.Fatal("invalid K evidence allowed load", q, bad)
			}
		}
	}
	for _, index := range []int{-1, 4, 100} {
		if _, e := EditMapFactor(before.Data, index); e == nil {
			t.Fatal("invalid K choice accepted")
		}
	}
}
