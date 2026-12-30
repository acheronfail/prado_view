package gui

import (
	"math"
	"time"

	"github.com/acheronfail/prado_view/internal/telemetry"
)

type InjectorReadings struct {
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
	Count  int       `json:"count"`
	RPM    float64   `json:"rpm"`
	MAP    float64   `json:"map"`
	Petrol float64   `json:"petrol"`
	Gas    float64   `json:"gas"`
}
type InjectorResult struct {
	Session    string            `json:"session"`
	Simulated  bool              `json:"simulated"`
	ActionTime time.Time         `json:"action_time"`
	Channel    string            `json:"channel"`
	Reason     string            `json:"reason,omitempty"`
	Before     *InjectorReadings `json:"before,omitempty"`
	During     *InjectorReadings `json:"during,omitempty"`
}

// InjectorCheckResult reports observed means, not an injector balance verdict.
// Bounds and mask evidence keep ordinary gas operation, unrelated overrides and
// a later recording from silently becoming the "during" interval.
func InjectorCheckResult(samples []Sample, actions []telemetry.ECUAction) InjectorResult {
	out := InjectorResult{Reason: "No completed injector check"}
	startIndex := -1
	for i := len(actions) - 1; i >= 0; i-- {
		if actions[i].Kind == "injector_action" && actions[i].Operation == "start" {
			startIndex = i
			break
		}
	}
	if startIndex < 0 {
		return out
	}
	start := actions[startIndex]
	out.ActionTime = start.Time
	out.Channel = start.Channel
	if start.Result != "verified" {
		out.Reason = "The injector check did not start"
		return out
	}
	slot := -1
	for i, id := range telemetry.Channels {
		if id == start.Channel {
			slot = i
			break
		}
	}
	if slot < 0 || start.Mask != 1<<uint(slot) {
		out.Reason = "Injector selection evidence is incomplete"
		return out
	}
	var end *telemetry.ECUAction
	for i := startIndex + 1; i < len(actions); i++ {
		a := &actions[i]
		if a.Kind == "injector_action" && a.Channel == start.Channel && a.Operation != "start" {
			end = a
			break
		}
	}
	if end == nil {
		out.Reason = "Restore gas to view the result"
		return out
	}
	if end.Result != "verified" || end.Time.Before(start.Time) {
		out.Reason = "Gas restoration was not verified"
		return out
	}
	var before, during []Sample
	confirmed := false
	for _, s := range samples {
		if !s.Time.Before(start.Time) && s.Time.Before(start.Time.Add(time.Second)) {
			continue
		}
		if !s.Time.Before(start.Time.Add(-2*time.Second)) && s.Time.Before(start.Time) {
			before = append(before, s)
		}
		if !s.Time.Before(start.Time.Add(time.Second)) && s.Time.Before(end.Time) {
			maskOK := s.Diagnosis != nil && s.Diagnosis.GasOverrideMask != nil && *s.Diagnosis.GasOverrideMask == start.Mask
			// Diagnosis is polled less often than timings. Wait for the first confirmed
			// selection; do not splice later good intervals around an unconfirmed gap.
			if !confirmed && !maskOK {
				continue
			}
			confirmed = true
			during = append(during, s)
		}
	}
	b := injectorMeans(before, start.Channel, 0, true)
	d := injectorMeans(during, start.Channel, start.Mask, false)
	if b == nil || d == nil {
		out.Reason = "Not enough continuous, confirmed readings"
		return out
	}
	if start.Time.Sub(b.End) > 500*time.Millisecond || end.Time.Sub(d.End) > time.Second {
		out.Reason = "Readings do not cover the injector check"
		return out
	}
	if math.Abs(b.MAP-d.MAP) > .03 {
		out.Reason = "Manifold pressure changed; repeat at steady idle"
		return out
	}
	out.Reason = ""
	out.Before = b
	out.During = d
	return out
}

func injectorMeans(samples []Sample, channel string, mask uint16, baseline bool) *InjectorReadings {
	if len(samples) < 5 || samples[len(samples)-1].Time.Sub(samples[0].Time) < time.Second {
		return nil
	}
	v := &InjectorReadings{Start: samples[0].Time, End: samples[len(samples)-1].Time, Count: len(samples)}
	minRPM, maxRPM, minMAP, maxMAP := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for i, s := range samples {
		if s.Mode != "gas" || s.RPM < 400 || !finite(s.MAP) || s.MAP <= 0 {
			return nil
		}
		if i > 0 && (!s.Time.After(samples[i-1].Time) || s.Time.Sub(samples[i-1].Time) > time.Second) {
			return nil
		}
		if s.Diagnosis == nil || s.Diagnosis.GasOverrideMask == nil || *s.Diagnosis.GasOverrideMask != mask || s.Time.Sub(s.Diagnosis.Time) > 5*time.Second || s.Diagnosis.Time.After(s.Time.Add(time.Second)) {
			return nil
		}
		for _, fault := range s.Diagnosis.Faults {
			if fault.Index == 5 {
				return nil
			}
		}
		for slot, id := range telemetry.Channels {
			if id == channel && s.Diagnosis.PetrolFaultMask != nil && *s.Diagnosis.PetrolFaultMask&(1<<uint(slot)) != 0 {
				return nil
			}
		}
		found := false
		for _, c := range s.Channels {
			if c.ID != channel {
				continue
			}
			if c.Petrol == nil || c.Gas == nil || !finite(*c.Petrol) || !finite(*c.Gas) || *c.Petrol <= 0 || *c.Gas < 0 || (baseline && *c.Gas == 0) {
				return nil
			}
			v.Petrol += *c.Petrol
			v.Gas += *c.Gas
			found = true
			break
		}
		if !found {
			return nil
		}
		rpm := float64(s.RPM)
		v.RPM += rpm
		v.MAP += s.MAP
		minRPM = math.Min(minRPM, rpm)
		maxRPM = math.Max(maxRPM, rpm)
		minMAP = math.Min(minMAP, s.MAP)
		maxMAP = math.Max(maxMAP, s.MAP)
	}
	n := float64(len(samples))
	v.RPM /= n
	v.MAP /= n
	v.Petrol /= n
	v.Gas /= n
	if maxMAP-minMAP > .03 || (baseline && maxRPM-minRPM > math.Max(50, v.RPM*.05)) {
		return nil
	}
	return v
}
