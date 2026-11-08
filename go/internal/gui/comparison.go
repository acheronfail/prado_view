package gui

import (
	"math"
	"sort"
	"time"
)

// These are comparison filters chosen for this tool, not AEB calibration
// tolerances or mechanical pass/fail limits. Never infer mixture from gas/petrol
// pulse-width ratios: compare PETROL timings across the two operating modes.
const comparisonDuration = 5 * time.Second

type FuelPeriod struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
	Count int       `json:"count"`
	RPM   float64   `json:"rpm"`
	MAP   float64   `json:"map"`
}
type TimingDifference struct {
	ID         string  `json:"id"`
	Group      int     `json:"group"`
	Name       string  `json:"name"`
	Petrol     float64 `json:"petrol"`
	OnGas      float64 `json:"on_gas"`
	Difference float64 `json:"difference"`
	Percent    float64 `json:"percent"`
}
type FuelComparison struct {
	Session   string             `json:"session"`
	Simulated bool               `json:"simulated"`
	Reason    string             `json:"reason,omitempty"`
	Petrol    *FuelPeriod        `json:"petrol,omitempty"`
	Gas       *FuelPeriod        `json:"gas,omitempty"`
	Channels  []TimingDifference `json:"channels,omitempty"`
}
type comparisonWindow struct {
	period      FuelPeriod
	channels    []Channel
	temperature *float64
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func comparisonChannels(s Sample) []Channel {
	if s.RPM < 400 || !finite(s.MAP) || s.MAP <= 0 || (s.Mode != "gas" && s.Mode != "petrol") {
		return nil
	}
	// A known fault, selected substitution, or stale/missing diagnosis makes the
	// fuel comparison ambiguous. Preserve that evidence; do not silently use it.
	if s.Diagnosis == nil || s.Diagnosis.GasOverrideMask == nil || *s.Diagnosis.GasOverrideMask != 0 || len(s.Diagnosis.Faults) > 0 || s.Diagnosis.Time.After(s.Time.Add(time.Second)) || s.Time.Sub(s.Diagnosis.Time) > 5*time.Second {
		return nil
	}
	var channels []Channel
	for _, c := range s.Channels {
		if c.Petrol == nil && c.Gas == nil {
			continue
		}
		if c.Petrol == nil || !finite(*c.Petrol) || *c.Petrol <= 0 {
			return nil
		}
		if s.Mode == "gas" && (c.Gas == nil || !finite(*c.Gas) || *c.Gas <= 0) {
			return nil
		}
		channels = append(channels, c)
	}
	sort.Slice(channels, func(i, j int) bool { return channels[i].ID < channels[j].ID })
	return channels
}
func steadyWindow(samples []Sample) *comparisonWindow {
	if len(samples) < 6 {
		return nil
	}
	w := &comparisonWindow{period: FuelPeriod{Start: samples[0].Time, End: samples[len(samples)-1].Time, Count: len(samples)}}
	loRPM, hiRPM, loMAP, hiMAP := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	var sums, mins, maxs []float64
	tempSum, tempCount := 0.0, 0
	for i, s := range samples {
		if s.Mode != samples[0].Mode || (i > 0 && (s.Time.Sub(samples[i-1].Time) > time.Second || !s.Time.After(samples[i-1].Time))) {
			return nil
		}
		channels := comparisonChannels(s)
		if len(channels) == 0 {
			return nil
		}
		if i == 0 {
			w.channels = channels
			sums = make([]float64, len(channels))
			mins = make([]float64, len(channels))
			maxs = make([]float64, len(channels))
			for j := range mins {
				mins[j] = math.Inf(1)
				maxs[j] = math.Inf(-1)
			}
		}
		if len(channels) != len(w.channels) {
			return nil
		}
		for j, c := range channels {
			if c.ID != w.channels[j].ID {
				return nil
			}
			v := *c.Petrol
			sums[j] += v
			mins[j] = math.Min(mins[j], v)
			maxs[j] = math.Max(maxs[j], v)
		}
		rpm := float64(s.RPM)
		w.period.RPM += rpm
		w.period.MAP += s.MAP
		loRPM = math.Min(loRPM, rpm)
		hiRPM = math.Max(hiRPM, rpm)
		loMAP = math.Min(loMAP, s.MAP)
		hiMAP = math.Max(hiMAP, s.MAP)
		if s.Reducer != nil && finite(*s.Reducer) {
			tempSum += *s.Reducer
			tempCount++
		}
	}
	n := float64(len(samples))
	w.period.RPM /= n
	w.period.MAP /= n
	if hiRPM-loRPM > math.Max(50, w.period.RPM*.05) || hiMAP-loMAP > .03 {
		return nil
	}
	for j := range w.channels {
		mean := sums[j] / n
		if maxs[j]-mins[j] > mean*.1 {
			return nil
		}
		v := mean
		w.channels[j].Petrol = &v
	}
	if tempCount == len(samples) {
		v := tempSum / n
		w.temperature = &v
	}
	return w
}

// CompareFuels searches the retained, chronological chart history. A result is
// a measured difference at matched conditions, never a tuning recommendation.
func CompareFuels(samples []Sample) FuelComparison {
	var petrol, gas []comparisonWindow
	segmentStart := 0
	var considered time.Time
	for end, s := range samples {
		if end == 0 || s.Mode != samples[end-1].Mode || !s.Time.After(samples[end-1].Time) || s.Time.Sub(samples[end-1].Time) > time.Second {
			segmentStart = end
		}
		// Ignore the first two seconds of a fuel segment to avoid the transition.
		if s.Time.Sub(samples[segmentStart].Time) < comparisonDuration+2*time.Second || s.Time.Sub(considered) < time.Second {
			continue
		}
		considered = s.Time
		start := end
		for start > segmentStart && s.Time.Sub(samples[start].Time) < comparisonDuration {
			start--
		}
		if s.Time.Sub(samples[start].Time) < comparisonDuration || samples[start].Time.Sub(samples[segmentStart].Time) < 2*time.Second {
			continue
		}
		w := steadyWindow(samples[start : end+1])
		if w == nil {
			continue
		}
		if s.Mode == "petrol" {
			petrol = append(petrol, *w)
		} else {
			gas = append(gas, *w)
		}
	}
	if len(petrol) == 0 {
		return FuelComparison{Reason: "Need steady petrol readings with current diagnosis"}
	}
	if len(gas) == 0 {
		return FuelComparison{Reason: "Need steady gas readings with current diagnosis"}
	}
	// Prefer the most recent gas interval, then its closest engine-condition
	// match. Channel sets must agree exactly; never hide an unavailable channel.
	for g := len(gas) - 1; g >= 0; g-- {
		var best *comparisonWindow
		score := math.Inf(1)
		for p := range petrol {
			a, b := &petrol[p], &gas[g]
			rpmDifference := math.Abs(a.period.RPM - b.period.RPM)
			mapDifference := math.Abs(a.period.MAP - b.period.MAP)
			if rpmDifference > math.Max(50, a.period.RPM*.05) || mapDifference > .03 || len(a.channels) != len(b.channels) {
				continue
			}
			if a.temperature != nil && b.temperature != nil && math.Abs(*a.temperature-*b.temperature) > 5 {
				continue
			}
			match := true
			for i := range a.channels {
				if a.channels[i].ID != b.channels[i].ID {
					match = false
					break
				}
			}
			if !match {
				continue
			}
			v := rpmDifference/math.Max(50, a.period.RPM*.05) + mapDifference/.03
			if v <= score {
				best = a
				score = v
			}
		}
		if best == nil {
			continue
		}
		result := FuelComparison{Petrol: &best.period, Gas: &gas[g].period}
		for i, c := range best.channels {
			a, b := *c.Petrol, *gas[g].channels[i].Petrol
			result.Channels = append(result.Channels, TimingDifference{ID: c.ID, Group: c.Group, Name: c.Name, Petrol: a, OnGas: b, Difference: b - a, Percent: (b/a - 1) * 100})
		}
		return result
	}
	return FuelComparison{Reason: "No steady periods at matching RPM and load"}
}
