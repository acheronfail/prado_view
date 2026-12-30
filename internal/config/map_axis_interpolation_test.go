package config

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestMapAxisInterpolationMatchesNativeWidgetsAndCommits(t *testing.T) {
	t.Parallel()
	data, e := os.ReadFile("../../research/map_axis_interpolation_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	// Compact proof cases are [maximum, points]; decode separately to keep schema explicit.
	var rows struct{ RPM, Time [][]json.RawMessage }
	if e = json.Unmarshal(data, &rows); e != nil {
		t.Fatal(e)
	}
	var header struct {
		SHA     string `json:"exe_sha256"`
		Commits []struct {
			RPMMax  int `json:"rpm_max"`
			TimeMax int `json:"time_max"`
			RPM     []int
			Times   []float64
			Words   []int `json:"time_words"`
		}
	}
	if e = json.Unmarshal(data, &header); e != nil || header.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(rows.RPM) != 7801 || len(rows.Time) != 26 || len(header.Commits) != 72 {
		t.Fatal("incomplete interpolation proof", e)
	}
	for _, row := range rows.RPM {
		var maximum int
		var points []int
		if len(row) != 2 {
			t.Fatal("invalid proof shape")
		}
		if e = json.Unmarshal(row[0], &maximum); e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(row[1], &points); e != nil {
			t.Fatal(e)
		}
		got := interpolateRPM(maximum)
		for i, n := range points {
			if got[i] != n {
				t.Fatal("native RPM generation differs", maximum, i, got[i], n)
			}
		}
	}
	for _, row := range rows.Time {
		var maximum int
		var points []float64
		if len(row) != 2 {
			t.Fatal("invalid proof shape")
		}
		if e = json.Unmarshal(row[0], &maximum); e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(row[1], &points); e != nil {
			t.Fatal(e)
		}
		got := interpolateTime(maximum)
		for i, n := range points {
			if math.Abs(got[i]-n) > 1e-12 || mapAxisTimeWord(got[i]) != mapAxisTimeWord(n) {
				t.Fatal("native time generation differs", maximum, i, got[i], n)
			}
		}
	}
	before, _ := mapAxisFixture(t)
	for _, c := range header.Commits {
		target, e := EditMapAxes(before.Data, MapAxisChanges{"rpm_max": float64(c.RPMMax), "time_max": float64(c.TimeMax)})
		if e != nil {
			t.Fatal(e)
		}
		grid, e := ReadCalibrationMap(mustDoc(t, target), nil)
		if e != nil {
			t.Fatal(e)
		}
		for i := 0; i < 12; i++ {
			if grid.RPM[i] != c.RPM[i] || grid.PetrolRaw[i] != c.Words[i] {
				t.Fatal("native generated commit differs", i, c)
			}
		}
		av, bv := documentValues(mustDoc(t, before.Data)), documentValues(mustDoc(t, target))
		for k, v := range av {
			if v != bv[k] && !mapAxisKey(k) && k != "Generale.Ufficiale" {
				t.Fatal("generated axes changed unrelated field", k)
			}
		}
	}
}
func TestMapAxisInterpolationOverridesBoundsAndNoop(t *testing.T) {
	t.Parallel()
	before, _ := mapAxisFixture(t)
	// Generation runs first regardless of map iteration order. Explicit points then override it.
	target, e := EditMapAxes(before.Data, MapAxisChanges{"rpm_max": 6000, "time_max": 18, "rpm:0": 400, "time:0": 1.51})
	if e != nil {
		t.Fatal(e)
	}
	grid, e := ReadCalibrationMap(mustDoc(t, target), nil)
	if e != nil || grid.RPM[0] != 400 || grid.RPM[1] != 1000 || grid.PetrolRaw[0] != mapAxisTimeWord(1.51) || grid.PetrolRaw[1] != mapAxisTimeWord(3) {
		t.Fatal("manual override after generation", e)
	}
	exact, e := EditMapAxes(before.Data, MapAxisChanges{"rpm_max": 6000})
	if e != nil || !bytes.Equal(exact, before.Data) {
		t.Fatal("identical generation changed file", e)
	}
	for _, edit := range []MapAxisChanges{{"rpm_max": 199}, {"rpm_max": 8001}, {"rpm_max": 6000.5}, {"time_max": 4}, {"time_max": 31}, {"time_max": 5.5}, {"rpm_max": 200, "rpm:0": 16}, {"rpm_max": 200, "rpm:0": 17}, {"time_max": 18, "time:0": 3}} {
		// Reasserting the generated16 is a no-op and retains native assignment semantics.
		_, e := EditMapAxes(before.Data, edit)
		if edit["rpm:0"] == 16 {
			if e != nil {
				t.Fatal(e)
			}
			continue
		}
		if e == nil {
			t.Fatal("invalid interpolation accepted", edit)
		}
	}
}
