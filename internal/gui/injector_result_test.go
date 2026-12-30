package gui

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"math"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/acheronfail/prado_view/internal/telemetry"
)

func injectorResultFixture() ([]Sample, []telemetry.ECUAction) {
	at := time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC)
	var samples []Sample
	for i := 0; i < 75; i++ {
		time := at.Add(time.Duration(i) * 200 * time.Millisecond)
		rpm, mask, gas := uint16(900), uint16(0), 5.0
		if i >= 20 && i < 65 {
			rpm, mask, gas = 850, 16, 0
		}
		petrol := 3.0
		samples = append(samples, Sample{Time: time, Mode: "gas", RPM: rpm, MAP: .4, Diagnosis: &CheckData{Time: time, GasOverrideMask: &mask}, Channels: []Channel{{ID: "E", Group: 2, Name: "A", Petrol: &petrol, Gas: &gas}}})
	}
	actions := []telemetry.ECUAction{{Kind: "injector_action", Time: at.Add(4 * time.Second), Operation: "start", Channel: "E", Mask: 16, Result: "verified"}, {Kind: "injector_action", Time: at.Add(13 * time.Second), Operation: "restore", Channel: "E", Result: "verified"}}
	return samples, actions
}
func TestInjectorResultObservedMeans(t *testing.T) {
	samples, actions := injectorResultFixture()
	r := InjectorCheckResult(samples, actions)
	if r.Reason != "" || r.Channel != "E" || r.Before.RPM != 900 || r.During.RPM != 850 || r.Before.Petrol != 3 || r.During.Gas != 0 || math.Abs(r.Before.MAP-.4) > 1e-9 {
		t.Fatal(r)
	}
	if r.Before.Count != 10 || r.During.Count != 40 {
		t.Fatal(r.Before, r.During)
	}
	if *samples[0].Channels[0].Gas != 5 || actions[0].Mask != 16 {
		t.Fatal("mutated recording")
	}
}
func TestInjectorResultRejectsAmbiguousData(t *testing.T) {
	for _, kind := range []string{"restoration", "unfinished", "rejected-start", "wrong-mask", "stale", "gap", "fuel-change", "missing-channel", "cutoff", "map-change", "baseline-unsteady", "short", "input-error"} {
		t.Run(kind, func(t *testing.T) {
			s, a := injectorResultFixture()
			switch kind {
			case "restoration":
				a[1].Result = "unverified"
			case "unfinished":
				a = a[:1]
			case "rejected-start":
				a[0].Result = "rejected"
			case "wrong-mask":
				v := uint16(1)
				s[40].Diagnosis.GasOverrideMask = &v
			case "stale":
				s[40].Diagnosis.Time = s[40].Time.Add(-6 * time.Second)
			case "gap":
				s = append(s[:35], s[45:]...)
			case "fuel-change":
				s[40].Mode = "petrol"
			case "missing-channel":
				s[40].Channels = nil
			case "cutoff":
				v := 0.0
				s[15].Channels[0].Gas = &v
			case "map-change":
				for i := 20; i < 65; i++ {
					s[i].MAP = .6
				}
			case "baseline-unsteady":
				s[15].RPM = 1200
			case "short":
				a[1].Time = a[0].Time.Add(time.Second)
			case "input-error":
				v := byte(16)
				s[40].Diagnosis.PetrolFaultMask = &v
			}
			r := InjectorCheckResult(s, a)
			if r.Reason == "" || r.Before != nil || r.During != nil {
				t.Fatal("accepted ambiguous comparison", r)
			}
		})
	}
}
func TestInjectorResultWaitsForSequentialDiagnosisAndIgnoresOtherActions(t *testing.T) {
	s, a := injectorResultFixture()
	zero := uint16(0)
	for i := 20; i < 35; i++ {
		s[i].Diagnosis.GasOverrideMask = &zero
	}
	a = append(a, telemetry.ECUAction{Kind: "diagnosis_action", Operation: "clear_faults", Result: "verified"})
	r := InjectorCheckResult(s, a)
	if r.Reason != "" || r.During.Count != 30 {
		t.Fatal(r)
	}
}
func TestInjectorResultEndpointRejectsStaleSession(t *testing.T) {
	c := testController(t)
	c.history, c.state.Actions = injectorResultFixture()
	c.state.Session = "check"
	c.state.Simulated = true
	h := (&Server{controller: c}).handler("/token/", "127.0.0.1:1234")
	for _, id := range []string{"check", "old"} {
		req := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/injector/result", strings.NewReader(`{"session":"`+id+`"}`))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if id == "old" {
			if w.Code != 409 {
				t.Fatal(w.Code)
			}
			continue
		}
		var r InjectorResult
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &r) != nil || r.Session != "check" || !r.Simulated || r.Before == nil {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}

func TestInjectorResultReopenedRawEvidence(t *testing.T) {
	source, actions := injectorResultFixture()
	var data bytes.Buffer
	enc := json.NewEncoder(&data)
	action := 0
	for _, v := range source {
		for action < len(actions) && !actions[action].Time.After(v.Time) {
			if err := enc.Encode(actions[action]); err != nil {
				t.Fatal(err)
			}
			action++
		}
		main := make([]byte, 30)
		binary.LittleEndian.PutUint16(main, v.RPM)
		main[11] = 0x90
		binary.LittleEndian.PutUint16(main[17:], 400)
		petrol, gas := make([]byte, 16), make([]byte, 16)
		for slot := 0; slot < 8; slot++ {
			binary.LittleEndian.PutUint16(petrol[2*slot:], 65535)
			binary.LittleEndian.PutUint16(gas[2*slot:], 65535)
		}
		binary.LittleEndian.PutUint16(petrol[8:], 1172)
		g := uint16(1953)
		if *v.Channels[0].Gas == 0 {
			g = 0
		}
		binary.LittleEndian.PutUint16(gas[8:], g)
		packets := []telemetry.Packet{{Record: 1, Time: v.Time, Hex: hex.EncodeToString(main)}, {Record: 4, Time: v.Time, Hex: hex.EncodeToString(petrol)}, {Record: 5, Time: v.Time, Hex: hex.EncodeToString(gas)}}
		snapshot, err := telemetry.DecodePackets(packets, 2560, "test")
		if err != nil {
			t.Fatal(err)
		}
		mask := make([]byte, 2)
		binary.LittleEndian.PutUint16(mask, *v.Diagnosis.GasOverrideMask)
		snapshot.Diagnosis, err = telemetry.DecodeDiagnosis([]telemetry.Parameter{{Record: 29, Vector: true, Time: v.Time, Hex: "0000000000"}, {Record: 172, Time: v.Time, Hex: hex.EncodeToString(mask)}})
		if err != nil {
			t.Fatal(err)
		}
		snapshot.Main.RPM = 9999 // Cached values must not drive the reopened result.
		if err = enc.Encode(snapshot); err != nil {
			t.Fatal(err)
		}
	}
	c := testController(t)
	if err := c.Load(bytes.NewReader(data.Bytes())); err != nil {
		t.Fatal(err)
	}
	state := c.State()
	r := InjectorCheckResult(state.History, state.Actions)
	if r.Reason != "" || r.Before.RPM != 900 || r.During.RPM != 850 || r.During.Gas != 0 {
		t.Fatal(r)
	}
}

func TestDemoSupportsResultAtSteadyIdle(t *testing.T) {
	d := newDemo()
	var samples []Sample
	start := d.started
	for i := 0; i < 35; i++ {
		at := start.Add(time.Duration(i) * 200 * time.Millisecond)
		s, err := d.at(context.Background(), at)
		if err != nil {
			t.Fatal(err)
		}
		samples = append(samples, view(s))
	}
	// Native timestamps are used by the action; align the synthetic demo clock
	// around now while retaining the same steady-idle interval.
	shift := time.Now().Sub(start.Add(7 * time.Second))
	for i := range samples {
		samples[i].Time = samples[i].Time.Add(shift)
		samples[i].Diagnosis.Time = samples[i].Diagnosis.Time.Add(shift)
	}
	if err := d.StartInjectorCheck(context.Background(), "A"); err != nil {
		t.Fatal(err)
	}
	a := d.actions[0]
	for i := 1; i <= 30; i++ {
		s, err := d.at(context.Background(), a.Time.Add(time.Duration(i)*200*time.Millisecond))
		if err != nil {
			t.Fatal(err)
		}
		samples = append(samples, view(s))
	}
	d.restoreCheck("restore", a.Time.Add(6200*time.Millisecond))
	r := InjectorCheckResult(samples, d.actions)
	if r.Reason != "" || r.During.RPM >= r.Before.RPM {
		t.Fatal(r)
	}
}
