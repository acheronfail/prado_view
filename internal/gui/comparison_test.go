package gui

import (
	"github.com/acheronfail/prado_view/internal/telemetry"
	"encoding/json"
	"math"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFuelComparisonEndpoint(t *testing.T) {
	c := testController(t)
	c.history = comparisonFixture()
	c.state.Session = "comparison-test"
	c.state.Simulated = true
	s := &Server{controller: c}
	w := httptest.NewRecorder()
	s.handler("/secret/", "127.0.0.1:1234").ServeHTTP(w, httptest.NewRequest("POST", "http://127.0.0.1:1234/secret/api/compare", nil))
	var result FuelComparison
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Session != "comparison-test" || !result.Simulated || len(result.Channels) != 6 {
		t.Fatal(w.Code, w.Body.String())
	}
}

func comparisonFixture() []Sample {
	var samples []Sample
	zero := uint16(0)
	for i := 0; i < 130; i++ {
		mode, petrol := "petrol", 3.0
		if i >= 65 {
			mode = "gas"
			petrol = 3.3
		}
		at := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC).Add(time.Duration(i) * 200 * time.Millisecond)
		s := Sample{Time: at, Mode: mode, RPM: 900, MAP: .42, Diagnosis: &CheckData{Time: at, GasOverrideMask: &zero}}
		for j, id := range []string{"A", "B", "C", "E", "F", "G"} {
			p, g := petrol+float64(j)*.01, 8.0
			group := 1
			if j >= 3 {
				group = 2
			}
			s.Channels = append(s.Channels, Channel{ID: id, Group: group, Name: []string{"A", "B", "C"}[j%3], Petrol: &p, Gas: &g})
		}
		samples = append(samples, s)
	}
	return samples
}
func TestComparePetrolTimingAcrossFuels(t *testing.T) {
	samples := comparisonFixture()
	result := CompareFuels(samples)
	if result.Reason != "" || len(result.Channels) != 6 {
		t.Fatal(result)
	}
	c := result.Channels[0]
	if math.Abs(c.Petrol-3) > 1e-10 || math.Abs(c.OnGas-3.3) > 1e-10 || math.Abs(c.Difference-.3) > 1e-10 || math.Abs(c.Percent-10) > 1e-10 {
		t.Fatalf("wrong signal compared: %+v", c)
	}
	if result.Petrol.End.Sub(result.Petrol.Start) < 5*time.Second || result.Gas.RPM != 900 || math.Abs(result.Gas.MAP-.42) > 1e-10 {
		t.Fatal(result)
	}
	if *samples[0].Channels[0].Petrol != 3 {
		t.Fatal("comparison mutated recording")
	}
	if result.Channels[3].Group != 2 || result.Channels[3].Name != "A" {
		t.Fatal("lost ECU channel labels")
	}
}

func TestComparisonAllowsSequentialReadTimes(t *testing.T) {
	samples := comparisonFixture()
	for i := range samples {
		samples[i].Diagnosis.Time = samples[i].Time.Add(100 * time.Millisecond)
	}
	if r := CompareFuels(samples); r.Reason != "" {
		t.Fatal("diagnosis follows packet reads in the same serial poll", r)
	}
}
func TestCompareRejectsUnusablePeriods(t *testing.T) {
	cases := map[string]func(int, *Sample){
		"mismatched rpm": func(i int, s *Sample) {
			if i >= 65 {
				s.RPM = 2200
			}
		},
		"mismatched load": func(i int, s *Sample) {
			if i >= 65 {
				s.MAP = .8
			}
		},
		"unsteady rpm":     func(i int, s *Sample) { s.RPM = uint16(800 + (i%2)*200) },
		"unsteady load":    func(i int, s *Sample) { s.MAP = .4 + float64(i%2)*.1 },
		"unsteady timings": func(i int, s *Sample) { v := 3.0 + float64(i%2); s.Channels[0].Petrol = &v },
		"cutoff":           func(i int, s *Sample) { v := 0.0; s.Channels[0].Petrol = &v },
		"gas not injecting": func(i int, s *Sample) {
			if i >= 65 {
				v := 0.0
				s.Channels[0].Gas = &v
			}
		},
		"unavailable channel": func(i int, s *Sample) {
			if i >= 65 {
				s.Channels[0].Petrol = nil
			}
		},
		"different channel set": func(i int, s *Sample) {
			if i >= 65 {
				s.Channels = s.Channels[1:]
			}
		},
		"missing diagnosis":     func(i int, s *Sample) { s.Diagnosis = nil },
		"stale diagnosis":       func(i int, s *Sample) { s.Diagnosis.Time = s.Time.Add(-6 * time.Second) },
		"future diagnosis":      func(i int, s *Sample) { s.Diagnosis.Time = s.Time.Add(2 * time.Second) },
		"reported fault":        func(i int, s *Sample) { s.Diagnosis.Faults = []telemetry.Fault{{Index: 4}} },
		"selected override":     func(i int, s *Sample) { v := uint16(16); s.Diagnosis.GasOverrideMask = &v },
		"missing override read": func(i int, s *Sample) { s.Diagnosis.GasOverrideMask = nil },
		"nonfinite load":        func(i int, s *Sample) { s.MAP = math.NaN() },
		"polling gaps":          func(i int, s *Sample) { s.Time = s.Time.Add(time.Duration(i) * time.Second); s.Diagnosis.Time = s.Time },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			samples := comparisonFixture()
			for i := range samples {
				change(i, &samples[i])
			}
			if r := CompareFuels(samples); r.Reason == "" {
				t.Fatal("accepted unreliable comparison", r)
			}
		})
	}
	if r := CompareFuels(nil); r.Reason == "" {
		t.Fatal("accepted empty data")
	}
}
