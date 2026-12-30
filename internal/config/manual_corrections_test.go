package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
)

func TestManualCorrectionsMatchNativeEvents(t *testing.T) {
	t.Parallel()
	data, e := os.ReadFile("../../research/manual_corrections_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var proof struct {
		SHA     string  `json:"exe_sha256"`
		Pattern []int   `json:"fixture_pattern"`
		Region  [][]int `json:"region_table"`
		Numeric []struct {
			Tag     int
			Before  int `json:"before_level"`
			Wanted  int
			After   int      `json:"after_level"`
			Changes [][4]int `json:"cell_changes"`
		}
		Steps []struct {
			Before  int `json:"before_level"`
			Down    bool
			After   int      `json:"after_level"`
			Changes [][4]int `json:"cell_changes"`
		}
	}
	if e = json.Unmarshal(data, &proof); e != nil || proof.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(proof.Numeric) != 1128 || len(proof.Steps) != 26 {
		t.Fatal("incomplete native proof", e)
	}
	seed := func() ManualCorrections {
		var m ManualCorrections
		for r := range m.grid {
			for c := range m.grid[r] {
				if manualRegion(r, c) != proof.Region[r][c] {
					t.Fatal("region mismatch")
				}
				m.grid[r][c] = proof.Pattern[(r*12+c)%len(proof.Pattern)]
			}
		}
		for r := range m.slots {
			for c := range m.slots[r] {
				m.slots[r][c] = -90 + r*4 + c
				if c < 2 {
					m.slots[r][c] = 0
				}
			}
		}
		return m
	}
	check := func(before, after ManualCorrections, changes [][4]int) {
		t.Helper()
		expected := before.grid
		for _, x := range changes {
			if expected[x[0]][x[1]] != x[2] {
				t.Fatal("native before mismatch")
			}
			expected[x[0]][x[1]] = x[3]
		}
		if after.grid != expected {
			t.Fatal("native map effects differ")
		}
		for r := range before.slots {
			for c := 2; c < 4; c++ {
				if before.slots[r][c] != after.slots[r][c] {
					t.Fatal("opaque slot changed")
				}
			}
		}
	}
	for _, x := range proof.Numeric {
		m := seed()
		r, c := x.Tag/2, x.Tag%2
		m.slots[r][c] = x.Before
		m.Levels[r][c] = x.Before
		before := m
		m.adjust(r, c, x.Wanted-x.Before)
		check(before, m, x.Changes)
		if m.Levels[r][c] != x.After {
			t.Fatal("native numeric level mismatch")
		}
	}
	for _, x := range proof.Steps {
		m := seed()
		for r := 0; r < 4; r++ {
			for c := 0; c < 2; c++ {
				m.slots[r][c] = x.Before
				m.Levels[r][c] = x.Before
			}
		}
		before := m
		delta := 5
		if x.Down {
			delta = -5
		}
		for r := 0; r < 4; r++ {
			for c := 0; c < 2; c++ {
				if delta < 0 && m.Levels[r][c] > -50 || delta > 0 && m.Levels[r][c] < 50 {
					m.adjust(r, c, delta)
				}
				if m.Levels[r][c] != x.After {
					t.Fatal("native arrow level mismatch")
				}
			}
		}
		check(before, m, x.Changes)
	}
}
func manualFixture(t *testing.T) (Readback, restoreFixtureSource) {
	_, s := restoreFixture(t)
	for row := 0; row < 13; row++ {
		s[Query{84, row, -1, true}] = bytes.Repeat([]byte{254}, 12)
	}
	for row := 0; row < 4; row++ {
		s[Query{149, row, -1, true}] = []byte{0, 0, 7, 249}
	}
	return restoreReadback(t, s), s
}
func TestManualCorrectionsStageSequenceAndCompleteReads(t *testing.T) {
	t.Parallel()
	before, _ := manualFixture(t)
	plus := 5
	minus := -5
	up, e := EditManualCorrections(before.Data, ManualCorrectionEdit{Step: &plus})
	if e != nil {
		t.Fatal(e)
	}
	down, e := EditManualCorrections(up, ManualCorrectionEdit{Step: &minus})
	if e != nil {
		t.Fatal(e)
	}
	m, e := ReadManualCorrections(mustDoc(t, down), nil)
	if e != nil || m.Levels != [4][2]int{} || m.grid[12][11] != 249 || m.slots[3][3] != -7 {
		t.Fatal("sequential saturation lost", m, e)
	}
	plan, e := PlanRestore(before, up)
	if e != nil || len(plan.Writes) == 0 {
		t.Fatal("load plan", e)
	}
	noop, e := EditManualCorrections(before.Data, ManualCorrectionEdit{Values: ManualCorrectionValues{"0:0": 0}})
	if e != nil || !bytes.Equal(noop, before.Data) {
		t.Fatal("no-op changed file", e)
	}
	for _, q := range []Query{{84, 12, -1, true}, {149, 3, -1, true}, {55, -1, -1, true}, {61, -1, -1, true}, {3, -1, -1, true}, {121, -1, -1, false}} {
		t.Run(fmt.Sprint(q), func(t *testing.T) {
			missing := Readback{Data: before.Data, Reads: append([]ReadResult(nil), before.Reads...)}
			for i := range missing.Reads {
				if missing.Reads[i].Query == q {
					missing.Reads[i].Available = false
				}
			}

			if _, e := ReadManualCorrections(mustDoc(t, missing.Data), missing.Reads); e == nil {
				t.Fatal("missing evidence accepted")
			}
			if p, e := PlanRestore(missing, up); e == nil {
				t.Fatal("missing evidence allowed restore", p)
			}
		})
	}
	for _, edit := range []ManualCorrectionEdit{{}, {Values: ManualCorrectionValues{"0:0": 51}}, {Values: ManualCorrectionValues{"0:2": 1}}, {Values: ManualCorrectionValues{"00:0": 1}}, {Values: ManualCorrectionValues{"0:0": 1}, Step: &plus}, {Step: new(int)}} {
		if _, e := EditManualCorrections(before.Data, edit); e == nil {
			t.Fatal("invalid edit accepted", edit)
		}
	}
	for _, raw := range []string{`{"0:0":null}`, `{"0:0":1.5}`, `{}`, `null`} {
		var v ManualCorrectionValues
		if e := json.Unmarshal([]byte(raw), &v); e == nil {
			t.Fatal("bad numeric JSON", raw)
		}
	}
	// A single region changes precisely its own K cells and signed level.
	target, e := EditManualCorrections(before.Data, ManualCorrectionEdit{Values: ManualCorrectionValues{"3:1": -5}})
	if e != nil {
		t.Fatal(e)
	}
	m, e = ReadManualCorrections(mustDoc(t, target), nil)
	if e != nil || m.grid[12][11] != 249 || m.grid[12][0] != 254 || m.Levels[3][1] != -5 {
		t.Fatal("region edit mismatch", e)
	}
	current, e := ReadManualCorrections(mustDoc(t, before.Data), before.Reads)
	if e != nil || !reflect.DeepEqual(current.Levels, [4][2]int{}) {
		t.Fatal("live reader", e)
	}
}

func TestManualCorrectionStepRetainsNativeOvershootAndCustomLevels(t *testing.T) {
	t.Parallel()
	before, source := manualFixture(t)
	source[Query{149, 0, -1, true}] = []byte{48, 208, 7, 249}  // +48 / −48
	source[Query{149, 1, -1, true}] = []byte{127, 128, 7, 249} // custom +127 / −128
	before = restoreReadback(t, source)
	for _, step := range []int{5, -5} {
		data, e := EditManualCorrections(before.Data, ManualCorrectionEdit{Step: &step})
		if e != nil {
			t.Fatal(e)
		}
		m, e := ReadManualCorrections(mustDoc(t, data), nil)
		if e != nil {
			t.Fatal(e)
		}
		want := [2][2]int{{53, -43}, {127, -123}}
		if step < 0 {
			want = [2][2]int{{43, -53}, {122, -128}}
		}
		if m.Levels[0] != want[0] || m.Levels[1] != want[1] {
			t.Fatal("native step guard/overshoot", step, m.Levels)
		}
	}
	for _, q := range []Query{{149, 3, -1, true}, {84, 12, -1, true}, {61, -1, -1, true}} {
		for _, malformed := range []bool{false, true} {
			candidate := Readback{Data: before.Data, Reads: append([]ReadResult(nil), before.Reads...)}
			for i := range candidate.Reads {
				if candidate.Reads[i].Query == q {
					raw := bytes.Clone(candidate.Reads[i].Data)
					if malformed {
						raw = raw[:len(raw)-1]
					} else {
						raw[0]++
					}
					candidate.Reads[i].Data = raw
				}
			}
			if _, e := ReadManualCorrections(mustDoc(t, candidate.Data), candidate.Reads); e == nil {
				t.Fatal("stale or malformed evidence admitted", q, malformed)
			}
		}
	}
}
