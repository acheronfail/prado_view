package config

import (
	"bytes"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestChangeoverOverlapMatchesNative(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/changeover_overlap_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var evidence struct {
		SHA   string       `json:"exe_sha256"`
		Cases [][5]float64 `json:"cases"`
	}
	if e = json.Unmarshal(b, &evidence); e != nil || len(evidence.Cases) != 606 || evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" {
		t.Fatal("native evidence", e)
	}
	baselines := map[[2]int]Readback{}
	for _, row := range evidence.Cases {
		key := [2]int{int(row[0]), int(row[1])}
		before, ok := baselines[key]
		if !ok {
			before, _ = transitionFixture(t, key[0], key[1], 1)
			baselines[key] = before
		}
		setup, e := ReadChangeoverSetup(mustDoc(t, before.Data), before.Reads)
		if e != nil || setup.Overlap == nil {
			t.Fatal("missing overlap", e)
		}
		n := int(row[2])
		target, e := EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: setup.Speed, Delay: setup.Delay, OverlapMilliseconds: &n})
		if e != nil {
			t.Fatal(e)
		}
		old, values := documentValues(mustDoc(t, before.Data)), documentValues(mustDoc(t, target))
		if values["Accensione-Cambio.TempoSovrapposizione"] != strconv.Itoa(int(row[3])) {
			t.Fatal("native encoding mismatch", row)
		}
		for k, v := range old {
			if k != "Accensione-Cambio.TempoSovrapposizione" && k != "Generale.Ufficiale" && values[k] != v {
				t.Fatal("unrelated field changed", k)
			}
		}
		if n == setup.Overlap.Milliseconds && !bytes.Equal(before.Data, target) {
			t.Fatal("no-op changed file")
		}
		if n != setup.Overlap.Milliseconds && (n == 0 || n == 2000) {
			plan, e := PlanRestore(before, target)
			if e != nil || len(plan.Writes) != 1 || plan.Writes[0].Record != 109 {
				t.Fatal("overlap plan", e, plan.Writes)
			}
			found := false
			for _, d := range plan.Comparison.Differences {
				if d.Label == "Petrol/gas overlap" {
					found = true
				}
			}
			if !found {
				t.Fatal("missing review label")
			}
		}
	}
}
func TestChangeoverOverlapAvailabilityAndBounds(t *testing.T) {
	t.Parallel()
	before, source := transitionFixture(t, 9344, 137, 1)
	setup, e := ReadChangeoverSetup(mustDoc(t, before.Data), before.Reads)
	if e != nil {
		t.Fatal(e)
	}
	for _, n := range []int{-20, 1, 19, 2001, 2020} {
		if _, e := EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: setup.Speed, Delay: setup.Delay, OverlapMilliseconds: &n}); e == nil {
			t.Fatal("invalid overlap", n)
		}
	}
	for _, data := range [][]byte{nil, {}, {0, 0}, {255}} {
		changed := before
		changed.Reads = append([]ReadResult(nil), before.Reads...)
		for i := range changed.Reads {
			if changed.Reads[i].Query == (Query{109, -1, -1, false}) {
				changed.Reads[i].Data = data
				changed.Reads[i].Available = data != nil
			}
		}
		s, e := ReadChangeoverSetup(mustDoc(t, before.Data), changed.Reads)
		if e != nil || s.Overlap != nil || s.Temperature == nil {
			t.Fatal("independent availability", data, e)
		}
	}
	source[Query{109, -1, -1, false}] = []byte{255}
	custom := restoreReadback(t, source)
	n := 5100
	target, e := EditChangeoverSetup(custom.Data, ChangeoverEdit{Speed: setup.Speed, Delay: setup.Delay, OverlapMilliseconds: &n})
	if e != nil || !bytes.Equal(custom.Data, target) {
		t.Fatal("custom no-op", e)
	}
}
