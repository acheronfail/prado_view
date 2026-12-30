package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func mapAxisFixture(t *testing.T) (Readback, restoreFixtureSource) {
	_, s := manualFixture(t)
	for i := 0; i < 12; i++ {
		for _, r := range []uint16{55, 61} {
			q := Query{r, -1, -1, true}
			if len(s[q]) != 24 {
				s[q] = make([]byte, 24)
			}
			n := (i + 1) * 500
			if r == 55 {
				n = 1000 + i*500
			}
			binary.LittleEndian.PutUint16(s[q][i*2:], uint16(n))
		}
	}
	return restoreReadback(t, s), s
}
func TestMapAxesNativeCodecsAndStagedEffects(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/map_axes_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var proof struct {
		SHA         string `json:"exe_sha256"`
		Conversions [][3]float64
		Cases       []struct {
			Kind      string
			RPM       []int
			Times     []float64
			AfterRPM  []int `json:"after_rpm"`
			AfterTime []int `json:"after_time"`
		}
	}
	if e = json.Unmarshal(b, &proof); e != nil || proof.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(proof.Conversions) != 3001 || len(proof.Cases) != 21 {
		t.Fatal("incomplete native axis proof", e)
	}
	for _, x := range proof.Conversions {
		if raw := mapAxisTimeWord(x[0]); raw != int(x[1]) {
			t.Fatal("native time codec differs", x, raw)
		}
	}
	before, _ := mapAxisFixture(t)
	changes := MapAxisChanges{"rpm:4": 2600, "time:3": 6.41, "time:0": 0}
	target, e := EditMapAxes(before.Data, changes)
	if e != nil {
		t.Fatal(e)
	}
	grid, e := ReadCalibrationMap(mustDoc(t, target), nil)
	if e != nil || grid.RPM[4] != 2600 || grid.PetrolRaw[3] != 2504 || grid.PetrolRaw[0] != 0 {
		t.Fatal("axes mismatch", e, grid)
	}
	av, bv := documentValues(mustDoc(t, before.Data)), documentValues(mustDoc(t, target))
	for k, v := range av {
		if v != bv[k] && !mapAxisKey(k) && k != "Generale.Ufficiale" {
			t.Fatal("axis edit changed unrelated value", k)
		}
	}
	plan, e := PlanRestore(before, target)
	if e != nil || len(plan.Writes) == 0 {
		t.Fatal("axis plan", e)
	}
	for _, w := range plan.Writes {
		if w.Record != 55 && w.Record != 61 && w.Record != 53 {
			t.Fatal("unrelated write", w.Record)
		}
	}
	for _, c := range proof.Cases {
		if c.Kind != "valid" && c.Kind != "zero-first" {
			continue
		}
		edit := MapAxisChanges{}
		for i := 0; i < 12; i++ {
			edit["rpm:"+strconv.Itoa(i)] = float64(c.RPM[i])
			edit["time:"+strconv.Itoa(i)] = c.Times[i]
		}
		data, e := EditMapAxes(before.Data, edit)
		if e != nil {
			t.Fatal(e)
		}
		g, e := ReadCalibrationMap(mustDoc(t, data), nil)
		if e != nil {
			t.Fatal(e)
		}
		for i := 0; i < 12; i++ {
			if g.RPM[i] != c.AfterRPM[i] || g.PetrolRaw[i] != c.AfterTime[i] {
				t.Fatal("native axis commit differs", i, c.Kind)
			}
		}
	}
	noop, e := EditMapAxes(before.Data, MapAxisChanges{"time:0": 2.56, "rpm:0": 500})
	if e != nil || !bytes.Equal(noop, before.Data) {
		t.Fatal("raw no-op not preserved", e)
	}
	for _, edit := range []MapAxisChanges{{}, {"rpm:0": 199}, {"rpm:0": 500.5}, {"rpm:01": 1000}, {"time:0": 30.01}, {"time:0": 2.561}, {"rpm:0": 1000}, {"time:1": 2.56}} {
		if _, e := EditMapAxes(before.Data, edit); e == nil {
			t.Fatal("invalid axis edit accepted", edit)
		}
	}
	for _, q := range []Query{{55, -1, -1, true}, {61, -1, -1, true}, {121, -1, -1, false}, {3, -1, -1, true}} {
		for _, bad := range []string{"missing", "stale", "short"} {
			current := Readback{Data: before.Data, Reads: append([]ReadResult(nil), before.Reads...)}
			for i := range current.Reads {
				if current.Reads[i].Query == q {
					raw := bytes.Clone(current.Reads[i].Data)
					switch bad {
					case "missing":
						current.Reads[i].Available = false
					case "stale":
						raw[0]++
					case "short":
						raw = raw[:len(raw)-1]
					}
					current.Reads[i].Data = raw
				}
			}
			if _, e := PlanRestore(current, target); e == nil {
				t.Fatal("bad axis evidence allowed load", q, bad)
			}
		}
	}
	for _, raw := range []string{`null`, `{}`, `{"time:0":null}`, `{"rpm:0":"500"}`} {
		var out MapAxisChanges
		if e := json.Unmarshal([]byte(raw), &out); e == nil {
			t.Fatal("invalid numeric request", raw)
		}
	}
}
