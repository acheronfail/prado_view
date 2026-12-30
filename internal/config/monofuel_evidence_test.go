package config

import (
	"encoding/json"
	"math"
	"os"
	"testing"

	"github.com/acheronfail/prado_view/internal/temperature"
)

// Cross-check the recovered handlers against the established Go codecs before
// admitting the special profile or building its editor. No new ECU write path
// or profile gate is enabled by this test.
func TestMonofuelParameterEvidenceUsesExistingCodecs(t *testing.T) {
	t.Parallel()
	raw, e := os.ReadFile("../../research/monofuel_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var proof struct {
		SHA     string `json:"exe_sha256"`
		Filters []struct {
			Record int
			Values [][3]float64
		}
		Priming struct{ Values [][3]float64 }
		Words   struct {
			Profiles []struct {
				Index  int
				Values [][3]float64
			}
		}
		Temperatures struct {
			Profiles []struct {
				Reducer, Gas, Index int
				Values              [][3]float64
			}
		}
	}
	if e = json.Unmarshal(raw, &proof); e != nil || proof.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(proof.Priming.Values) != 241 || len(proof.Words.Profiles) != 4 || len(proof.Temperatures.Profiles) != 42 || len(proof.Filters) != 3 {
		t.Fatal("native evidence", e)
	}
	for _, r := range proof.Priming.Values {
		if r[1] != math.Round(r[0]*50) || math.Abs(r[2]-r[1]/50) > 1e-12 {
			t.Fatal("priming seconds conversion", r)
		}
	}
	for _, p := range proof.Words.Profiles {
		for _, r := range p.Values {
			if p.Index < 2 {
				if r[0] != r[1] || r[1] != r[2] {
					t.Fatal("injection count conversion", p.Index, r)
				}
				continue
			}
			if extraTicks(r[0]) != uint16(r[1]) || math.Abs(float64(uint16(r[1]))*.00256-r[2]) > 1e-10 {
				t.Fatal("monofuel timer conversion", p.Index, r)
			}
		}
	}
	for _, p := range proof.Filters {
		for _, r := range p.Values {
			if p.Record == 98 {
				if extraTicks(r[0]) != uint16(r[1]) || math.Abs(r[1]*.00256-r[2]) > 1e-10 {
					t.Fatal("starting filter time", r)
				}
			} else if r[0] != r[1] || r[1] != r[2] {
				t.Fatal("starting filter identity codec", p.Record, r)
			}
		}
	}
	curves := temperature.LoadCurves()
	for _, p := range proof.Temperatures.Profiles {
		selection, e := temperature.SensorSelection(uint16(p.Reducer | p.Gas<<5))
		if e != nil {
			t.Fatal(e)
		}
		curve := curves[selection.Gas.Curve]
		for _, r := range p.Values {
			encoded, e := curve.EncodeCelsius(r[0])
			if e != nil || encoded != byte(r[1]) {
				t.Fatal("wrong monofuel curve/encoding", p.Reducer, p.Gas, p.Index, r, encoded, e)
			}
			c, _, e := curve.Celsius(encoded)
			if e != nil || math.Trunc(c) != r[2] {
				t.Fatal("monofuel temperature display", p.Reducer, p.Gas, p.Index, r, c, e)
			}
		}
	}
}
