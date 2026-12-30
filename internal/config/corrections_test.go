package config

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func correctionFixture(t *testing.T) Readback {
	t.Helper()
	before := pressureFixture(t)
	_, source := restoreFixture(t)
	for _, r := range before.Reads {
		if r.Available {
			source[r.Query] = r.Data
		}
	}
	for _, r := range []uint16{42, 92} {
		source[Query{r, -1, -1, true}] = []byte{0, 38, 50, 67, 88, 100, 113, 127, 141, 255}
	}
	for _, r := range []uint16{43, 93} {
		source[Query{r, -1, -1, true}] = []byte{100, 99, 99, 100, 101, 103, 105, 108, 112}
	}
	return restoreReadback(t, source)
}
func TestCorrectionScalesAndAxesMatchNativeHelpers(t *testing.T) {
	t.Parallel()
	data, e := os.ReadFile("../../research/correction_tables_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var f struct {
		SHA         string `json:"exe_sha256"`
		Temperature []struct {
			Kind    string  `json:"kind"`
			Percent float64 `json:"requested_percent"`
			Raw     int     `json:"raw"`
		} `json:"temperature_coefficients"`
		Pressure []struct {
			Percent float64 `json:"percent"`
			Raw     int     `json:"raw"`
		} `json:"pressure_coefficients"`
		Axes []struct {
			Raw     byte `json:"raw"`
			Display int  `json:"display_c"`
		} `json:"temperature_axes"`
	}
	if e = json.Unmarshal(data, &f); e != nil {
		t.Fatal(e)
	}
	if f.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(f.Temperature) != 54 || len(f.Pressure) != 9 || len(f.Axes) != 512 {
		t.Fatal("invalid native correction evidence")
	}
	for _, c := range f.Temperature {
		raw, e := correctionStoredValue(c.Kind, c.Percent)
		if c.Percent > 100 {
			if e == nil {
				t.Fatal("out-of-range value accepted")
			}
			continue
		}
		if e != nil || raw != c.Raw {
			t.Fatal(c, raw, e)
		}
	}
	for _, c := range f.Pressure {
		raw, e := correctionStoredValue("gas_pressure", c.Percent)
		if math.Abs(c.Percent) > 99.9 {
			if e == nil {
				t.Fatal("out-of-range pressure accepted")
			}
			continue
		}
		if e != nil || raw != c.Raw {
			t.Fatal(c, raw, e)
		}
	}
	for _, c := range f.Axes {
		got, e := temperatureCorrectionAxis(c.Raw)
		if e != nil || got != c.Display {
			t.Fatal("native axis mismatch", c, got, e)
		}
	}
}
func TestCorrectionDraftPreservesAxesAndPlansOnlyEditedVector(t *testing.T) {
	t.Parallel()
	before := correctionFixture(t)
	doc, _ := OpenDocument(before.Data)
	curves := ReadCorrectionCurves(doc, before.Reads)
	if len(curves) != 3 {
		t.Fatal(curves)
	}
	for _, c := range curves {
		idx, value, record := 3, 0.0, uint16(124)
		if c.Kind != "gas_pressure" {
			idx = 0
			value = -3
			record = 93
			if c.Kind == "reducer_temperature" {
				record = 43
			}
			if len(c.Points) != 9 || c.Points[0].Index != 8 || c.Points[8].Index != 0 || c.Points[8].X != nil || !strings.HasPrefix(c.Points[8].Label, "Over ") {
				t.Fatal("native Over ordering lost", c)
			}
		}
		target, e := EditCorrections(before.Data, c.Kind, []CorrectionEdit{{idx, value}})
		if e != nil {
			t.Fatal(e)
		}
		after, _ := OpenDocument(target)
		v := documentValues(after)
		prefix := "PressioneDifferenziale.CoeffPressDiff"
		if c.Kind == "gas_temperature" {
			prefix = "Temperatura.CoeffMot"
		}
		if c.Kind == "reducer_temperature" {
			prefix = "Temperatura.Coeff"
		}
		for k, old := range documentValues(doc) {
			if k != prefix+strconv.Itoa(idx) && k != "Generale.Ufficiale" && v[k] != old {
				t.Fatal("unselected field changed", k)
			}
		}
		plan, e := PlanRestore(before, target)
		if e != nil || len(plan.Writes) != 1 || plan.Writes[0].Record != record {
			t.Fatal("incorrect correction restore plan", plan, e)
		}
		same, e := EditCorrections(before.Data, c.Kind, nil)
		if e != nil || !bytes.Equal(same, before.Data) {
			t.Fatal("no-op mutation", e)
		}
		for _, edits := range [][]CorrectionEdit{{{999, 1}}, {{idx, 1}, {idx, 2}}, {{idx, math.NaN()}}, {{idx, math.Inf(1)}}, {{idx, 101.1}}} {
			if _, e := EditCorrections(before.Data, c.Kind, edits); e == nil {
				t.Fatal("invalid edit accepted", edits)
			}
		}
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Record == record {
				reads[i].Available = false
			}
		}
		for _, available := range ReadCorrectionCurves(doc, reads) {
			if available.Kind == c.Kind {
				t.Fatal("unavailable correction projected", c.Kind)
			}
		}
	}
	if _, e := EditCorrections(before.Data, "unknown", nil); e == nil {
		t.Fatal("unknown correction accepted")
	}
}
func TestCorrectionReadDoesNotFabricateTemperatureAxes(t *testing.T) {
	t.Parallel()
	before := correctionFixture(t)
	doc, _ := OpenDocument(before.Data)
	for i := range doc {
		for j := range doc[i].Entries {
			if doc[i].Name == "Temperatura" && strings.HasPrefix(doc[i].Entries[j].Key, "RifMot") {
				doc[i].Entries[j].Value = "0"
			}
		}
	}
	for _, c := range ReadCorrectionCurves(doc, nil) {
		if c.Kind == "gas_temperature" {
			t.Fatal("invalid temperature axis exposed")
		}
	}
	// Editing coefficients must not alter the two sentinel bytes or infer an Over
	// knot at0°C, even though the first serialized axis byte is zero.
	original, _ := OpenDocument(before.Data)
	curves := ReadCorrectionCurves(original, nil)
	if !reflect.DeepEqual(curves[1].Points[8].X, (*float64)(nil)) {
		t.Fatal("Over plotted as an ordinary axis knot")
	}
}
