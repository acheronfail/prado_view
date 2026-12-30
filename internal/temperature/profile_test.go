package temperature

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestSensorInverseMatchesBothNativeHelpers(t *testing.T) {
	data, e := os.ReadFile("../../research/sensor_selection_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var f struct {
		SHA      string `json:"exe_sha256"`
		Profiles []struct {
			Curve   string    `json:"curve"`
			Start   float32   `json:"start_c"`
			Step    float32   `json:"step_c"`
			Raw     []int     `json:"raw"`
			Forward []float64 `json:"forward_c"`
			Words   []struct {
				Raw     uint16
				Celsius float64
			} `json:"forward_word"`
		}
	}
	if e = json.Unmarshal(data, &f); e != nil {
		t.Fatal(e)
	}
	if f.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(f.Profiles) != 9 {
		t.Fatal("native sensor evidence mismatch")
	}
	curves := LoadCurves()
	for _, p := range f.Profiles {
		c, ok := curves[p.Curve]
		if !ok || len(p.Raw) != 721 || len(p.Forward) != 256 {
			t.Fatal("invalid native profile", p.Curve)
		}
		for raw, want := range p.Forward {
			got, _, err := c.Celsius(byte(raw))
			if err != nil || math.Float64bits(got) != math.Float64bits(want) {
				t.Fatalf("%s raw%d: fractional %0.17g, native %0.17g: %v", p.Curve, raw, got, want, err)
			}
		}
		if len(p.Words) != 7 {
			t.Fatal("missing word-valued native evidence", p.Curve)
		}
		for _, sample := range p.Words {
			got, _, err := c.CelsiusWord(sample.Raw)
			if err != nil || math.Float64bits(got) != math.Float64bits(sample.Celsius) {
				t.Fatalf("%s word%d: %0.17g, native %0.17g: %v", p.Curve, sample.Raw, got, sample.Celsius, err)
			}
		}
		for i, want := range p.Raw {
			temp := p.Start + float32(i)*p.Step
			got, e := c.inverse(temp)
			if e != nil || int(got) != want {
				t.Fatalf("%s %g°C: raw%d, native%d: %v", p.Curve, temp, got, want, e)
			}
		}
	}
}
func TestNativeSensorObjectIDsAndUnknownSelectors(t *testing.T) {
	reducer := map[byte]string{1: "1k Landi", 6: "2k Atiker", 2: "2k2 Bosch", 0: "4k7 Aeb", 3: "8k5 Tartarini", 4: "10k Fujicura", 5: "10k Sensata"}
	gas := map[byte]string{1: "2k2", 0: "4k7", 2: "10k"}
	curves := LoadCurves()
	for r, rname := range reducer {
		for g, gname := range gas {
			p, e := SensorSelection(uint16(r | g<<5))
			if e != nil || p.Reducer.Name != rname || p.Gas.Name != gname {
				t.Fatal(r, g, p, e)
			}
			if len(curves[p.Reducer.Curve].ADC) < 2 || len(curves[p.Gas.Curve].ADC) < 2 {
				t.Fatal("sensor curve missing")
			}
		}
	}
	for _, s := range []uint16{7, 31, 96, 255, 256, 65535} {
		if _, e := SensorSelection(s); e == nil {
			t.Fatal("unknown sensor became default", s)
		}
	}
}
