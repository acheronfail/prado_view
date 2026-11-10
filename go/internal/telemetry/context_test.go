package telemetry

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
)

func TestLowGasPressureRequiresRecordedDifferentialAxis(t *testing.T) {
	profile := capturedContext()
	if got := profile.LowGasPressureBar(); got != nil {
		t.Fatal("older context supplied a pressure limit")
	}
	axis := make([]byte, 30)
	for i := 0; i < 15; i++ {
		binary.LittleEndian.PutUint16(axis[2*i:], uint16(739+i*51))
	}
	profile.Parameters = append(profile.Parameters, Parameter{Record: PressureAxisRecord, Vector: true, Hex: hex.EncodeToString(axis)})
	if got := profile.LowGasPressureBar(); got == nil || *got != .739 {
		t.Fatalf("wrong pressure limit: %v", got)
	}
	for i, p := range profile.Parameters {
		if p.Record == 3 {
			profile.Parameters[i].Hex = "80048900"
		}
	}
	if got := profile.LowGasPressureBar(); got != nil {
		t.Fatal("absolute pressure mode supplied a differential limit")
	}
}

func TestAllADCValuesMatchOriginalNativeRoutines(t *testing.T) {
	b, err := os.ReadFile("testdata/native_sensors.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		Source  string                        `json:"exe_sha256"`
		Results map[string]map[string][]int64 `json:"results"`
	}
	if err := json.Unmarshal(b, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.Source != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(reference.Results) != len(curves) {
		t.Fatal("invalid native fixture")
	}
	comparisons := 0
	for name, byKind := range reference.Results {
		curve, ok := curves[name]
		if !ok || len(byKind) != 2 {
			t.Fatalf("unexpected curve %s", name)
		}
		for kind, values := range byKind {
			if len(values) != 256 {
				t.Fatalf("%s/%s is incomplete", name, kind)
			}
			for raw, want := range values {
				got, _, err := curve.Convert(byte(raw))
				if err != nil {
					t.Fatal(err)
				}
				if got != float64(want) {
					t.Fatalf("%s/%s ADC %d: Go %v native %d", name, kind, raw, got, want)
				}
				comparisons++
			}
		}
	}
	if comparisons != 5120 {
		t.Fatalf("only %d native comparisons", comparisons)
	}
}

func TestBatteryAndMAPMatchNativeCallbacks(t *testing.T) {
	b, err := os.ReadFile("testdata/native_sensors.json")
	if err != nil {
		t.Fatal(err)
	}
	var ref struct {
		Battery map[string][]float64 `json:"battery"`
		MAP     []struct {
			Flags  int       `json:"flags"`
			Offset int       `json:"offset"`
			Slope  int       `json:"slope"`
			Values []float64 `json:"values"`
		} `json:"map"`
	}
	if err := json.Unmarshal(b, &ref); err != nil {
		t.Fatal(err)
	}
	comparisons := 0
	for kind, values := range ref.Battery {
		if len(values) != 256 {
			t.Fatal("incomplete native battery fixture")
		}
		c := Context{Identification: "00" + kind + "340b", Parameters: []Parameter{{Record: 194, Vector: true, Hex: hex.EncodeToString(make([]byte, 30))}}}
		for raw, want := range values {
			m := Main{BatteryRaw: byte(raw)}
			if err := c.Apply(&m); err != nil {
				t.Fatal(err)
			}
			if m.BatteryV == nil || math.Abs(*m.BatteryV-want) > 1e-12 {
				t.Fatalf("battery type %s ADC %d: %+v want %v", kind, raw, m, want)
			}
			comparisons++
		}
	}
	for _, test := range ref.MAP {
		if len(test.Values) != 256 {
			t.Fatal("incomplete native MAP fixture")
		}
		params := make([]byte, 12)
		binary.LittleEndian.PutUint16(params[4:], uint16(test.Offset))
		binary.LittleEndian.PutUint16(params[6:], uint16(test.Slope))
		flags := make([]byte, 4)
		binary.LittleEndian.PutUint16(flags, uint16(test.Flags))
		c := Context{Identification: "0038340b", Parameters: []Parameter{{Record: 3, Vector: true, Hex: hex.EncodeToString(flags)}, {Record: 120, Vector: true, Hex: hex.EncodeToString(params)}}}
		for raw, want := range test.Values {
			m := Main{MAPRaw: byte(raw)}
			if err := c.Apply(&m); err != nil {
				t.Fatal(err)
			}
			if m.CalibratedMAPBar == nil || math.Abs(*m.CalibratedMAPBar-want) > 1e-12 {
				t.Fatalf("MAP %s: %+v want %v", fmt.Sprint(test.Flags, test.Offset, test.Slope, raw), m, want)
			}
			comparisons++
		}
	}
	if comparisons != 2048 {
		t.Fatalf("only %d native battery/MAP comparisons", comparisons)
	}
}

func capturedContext() Context {
	return Context{Identification: "0038340b", Parameters: []Parameter{
		{Record: 3, Vector: true, Hex: "80248900"},
		{Record: 120, Vector: true, Hex: "6400f4016400f40123003a03"},
		{Record: 134, Hex: "00"},
		{Record: 138, Vector: true, Hex: "125c05ec1e"},
		{Record: 139, Vector: true, Hex: "e7e0d8cec3b7aa9c8e807265594e443b332c26211d191613100e0c0b0a08"},
		{Record: 194, Vector: true, Hex: "7fff07ffc103ff7d3f426000000000000000000000000000000000000000"},
	}}
}

func TestCapturedContextSelectsActiveCurvesAndScale(t *testing.T) {
	c := capturedContext()
	m := Main{ReducerTemperatureRaw: 127, GasTemperatureRaw: 215, BatteryRaw: 204, MAPRaw: 102}
	if err := c.Apply(&m); err != nil {
		t.Fatal(err)
	}
	if m.ReducerTemperatureC == nil || *m.ReducerTemperatureC != 25 || *m.GasTemperatureC != -10 || *m.BatteryV != 12 || *m.CalibratedMAPBar != 1.1 {
		t.Fatalf("converted %+v", m)
	}
	// The saved custom table exists but capability bit 2 was clear. Enabling
	// it changes the active gas curve; presence of table data alone must not.
	c.Parameters[0].Hex = "80248d00"
	if err := c.Apply(&m); err != nil {
		t.Fatal(err)
	}
	if *m.GasTemperatureC != -9 {
		t.Fatalf("custom gas curve %v", *m.GasTemperatureC)
	}
}

func TestTemperatureExtrapolationAndIncompleteContext(t *testing.T) {
	c := capturedContext()
	m := Main{}
	if err := c.Apply(&m); err != nil {
		t.Fatal(err)
	}
	if !m.ReducerTemperatureExtrapolated || !m.GasTemperatureExtrapolated || *m.GasTemperatureC != 177 {
		t.Fatalf("extrapolation %+v", m)
	}
	c.Parameters[5].Hex = "7fff07ffc103ff7d3f426000010000000000000000000000000000000000"
	m = Main{}
	if err := c.Apply(&m); err != nil {
		t.Fatal(err)
	}
	if m.BatteryV != nil || len(m.ConversionNotes) == 0 {
		t.Fatal("guessed custom battery scale")
	}
	c.Parameters[0].Hex = "80248d00"
	c.Parameters = c.Parameters[:3]
	m = Main{}
	if err := c.Apply(&m); err != nil {
		t.Fatal(err)
	}
	if m.GasTemperatureC != nil || len(m.ConversionNotes) == 0 {
		t.Fatal("guessed missing custom curve")
	}
}

func TestUnknownSensorDoesNotDefaultOrEraseKnownOtherSensor(t *testing.T) {
	for _, test := range []struct {
		selector     string
		reducer, gas bool
	}{{"60", true, false}, {"07", false, true}, {"67", false, false}} {
		c := Context{Identification: "0038340b", Parameters: []Parameter{{Record: 3, Vector: true, Hex: "80248900"}, {Record: 134, Hex: test.selector}}}
		m := Main{ReducerTemperatureRaw: 127, GasTemperatureRaw: 127}
		if e := c.Apply(&m); e != nil {
			t.Fatal(e)
		}
		if (m.ReducerTemperatureC != nil) != test.reducer || (m.GasTemperatureC != nil) != test.gas || len(m.ConversionNotes) == 0 {
			t.Fatal("unknown curve became a plausible measurement", test, m)
		}
	}
}
