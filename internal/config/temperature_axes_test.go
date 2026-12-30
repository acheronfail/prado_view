package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"
)

func TestTemperatureAxisNativeSettersAndGridGuards(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../research/temperature_axes_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var native struct {
		SHA      string `json:"exe_sha256"`
		Profiles []struct {
			Selector    uint16
			Kind        string
			Headings    []int `json:"headings_hot_to_cold"`
			Conversions [][3]int
			Grid        [][]json.RawMessage
			Over        bool `json:"over_locked"`
		}
	}
	if err = json.Unmarshal(data, &native); err != nil {
		t.Fatal(err)
	}
	if native.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(native.Profiles) != 42 {
		t.Fatal("invalid native temperature-axis evidence")
	}
	conversions, grids := 0, 0
	for _, profile := range native.Profiles {
		reducer, gas, err := selectedTemperatureCurves(map[string]string{"Temperatura.TipoSensoreTemperaturaGas": strconv.Itoa(int(profile.Selector))})
		if err != nil {
			t.Fatal(err)
		}
		selected := reducer
		if profile.Kind == "reducer_temperature" {
			selected = gas
		}
		options, err := temperatureAxisValues(selected)
		if err != nil {
			t.Fatal(err)
		}
		conversion := map[int][2]int{}
		for _, sample := range profile.Conversions {
			raw, err := selected.EncodeCelsius(float64(sample[0]))
			if err != nil || int(raw) != sample[1] {
				t.Fatal(profile.Selector, profile.Kind, sample, raw, err)
			}
			heading, err := selected.CorrectionCelsius(raw)
			if err != nil || heading != sample[2] {
				t.Fatal("native setter readback", sample, heading, err)
			}
			conversion[sample[0]] = [2]int{sample[1], sample[2]}
			conversions++
		}
		for _, option := range options {
			if conversion[option.Value][1] != option.Stored {
				t.Fatal("preview differs from native setter", option)
			}
		}
		curve := CorrectionCurve{Kind: profile.Kind, AxisValues: options}
		for i := 8; i >= 1; i-- {
			v := float64(profile.Headings[i-1])
			curve.Points = append(curve.Points, CorrectionPoint{Index: i, X: &v})
		}
		curve.Points = append(curve.Points, CorrectionPoint{Index: 0})
		for _, sample := range profile.Grid {
			var index, requested, raw, stored int
			var accepted bool
			for i, dest := range []any{&index, &requested, &accepted, &raw, &stored} {
				if err := json.Unmarshal(sample[i], dest); err != nil {
					t.Fatal(err)
				}
			}
			got, err := temperatureAxisChoice(curve, TemperatureAxisEdit{index, requested})
			same := requested == profile.Headings[index-1]
			inRange := requested >= options[0].Value && requested <= options[len(options)-1].Value
			fits := func(n int) bool {
				return (index == 1 || n < profile.Headings[index-2]) && (index == 8 || n > profile.Headings[index])
			}
			expected := same || (accepted && inRange && fits(stored))
			if (err == nil) != expected {
				t.Fatal("grid mismatch", profile.Selector, profile.Kind, index, requested, accepted, stored, err)
			}
			if expected && !same && got.Stored != stored {
				t.Fatal("stored heading mismatch", got, stored)
			}
			grids++
		}
		if !profile.Over {
			t.Fatal("missing native Over lock")
		}
		for _, index := range []int{-1, 0, 9, 10} {
			if _, err := temperatureAxisChoice(curve, TemperatureAxisEdit{index, 20}); err == nil {
				t.Fatal("sentinel/Over edit accepted")
			}
		}
	}
	if conversions != 11802 || grids != 5356 {
		t.Fatal("native coverage changed", conversions, grids)
	}
}

func TestTemperatureAxisPlansPreserveSiblingsAcrossAllProfiles(t *testing.T) {
	t.Parallel()
	for r := uint16(0); r < 7; r++ {
		for g := uint16(0); g < 3; g++ {
			selector := r | g<<5
			t.Run(fmt.Sprint(selector), func(t *testing.T) {
				before, source := sensorLiveFixture(t, selector)
				doc, _ := OpenDocument(before.Data)
				for _, kind := range []string{"gas_temperature", "reducer_temperature"} {
					curve, err := readTemperatureCorrection(doc, before.Reads, kind)
					if err != nil {
						t.Fatal(err)
					}
					axes := []TemperatureAxisEdit{}
					// Exercise a cold endpoint, an interior point and the hot endpoint together.
					for _, index := range []int{8, 4, 1} {
						var chosen *TemperatureAxisValue
						for j := range curve.AxisValues {
							value := curve.AxisValues[j]
							option, err := temperatureAxisChoice(curve, TemperatureAxisEdit{index, value.Value})
							if err == nil && option.Stored != int(*curve.Points[8-index].X) {
								chosen = &value
								break
							}
						}
						if chosen == nil {
							t.Fatal("no editable numeric point", kind, index)
						}
						axes = append(axes, TemperatureAxisEdit{index, chosen.Value})
					}
					target, err := EditTemperatureAxes(before.Data, kind, axes)
					if err != nil {
						t.Fatal(kind, err)
					}
					record, prefix := uint16(92), "Temperatura.RifMot"
					if kind == "reducer_temperature" {
						record, prefix = 42, "Temperatura.Rif"
					}
					after, _ := OpenDocument(target)
					values := documentValues(after)
					for k, old := range documentValues(doc) {
						selected := false
						for _, axis := range axes {
							if k == prefix+strconv.Itoa(axis.Index) {
								selected = true
							}
						}
						if !selected && k != "Generale.Ufficiale" && values[k] != old {
							t.Fatal("axis edit changed unselected field", k)
						}
					}
					plan, err := PlanRestore(before, target)
					if err != nil || len(plan.Writes) != 2 || plan.Writes[0].Record != record || plan.Writes[1].Record != 53 {
						t.Fatal("axis restore plan", kind, plan, err)
					}
					simulated := restoreFixtureSource{}
					for q, v := range source {
						simulated[q] = v
					}
					for _, write := range plan.Writes {
						simulated[write.Query], err = write.ApplyToRead(simulated[write.Query])
						if err != nil {
							t.Fatal(err)
						}
					}
					readback := restoreReadback(t, simulated)
					comparison, err := CompareRestoreConfigurations(readback.Data, target, readback.Reads)
					if err != nil || len(comparison.Differences) != 0 {
						t.Fatal("axis readback differs", err)
					}
					same, err := EditTemperatureAxes(before.Data, kind, []TemperatureAxisEdit{{4, int(*curve.Points[4].X)}})
					if err != nil || !bytes.Equal(before.Data, same) {
						t.Fatal("no-op quantised existing axis", err)
					}
					combined, err := EditCorrectionTable(before.Data, kind, []CorrectionEdit{{0, -2}}, nil, axes)
					if err != nil {
						t.Fatal(err)
					}
					combinedDoc, _ := OpenDocument(combined)
					updated, err := readTemperatureCorrection(combinedDoc, nil, kind)
					if err != nil || updated.Points[8].Value != -2 {
						t.Fatal("combined Over coefficient lost", err)
					}
					if reflect.DeepEqual(curve.Points, updated.Points) {
						t.Fatal("axis edit did not apply")
					}
				}
			})
		}
	}
}

func TestTemperatureAxisRejectsCrossingDraftAndPreservesZero(t *testing.T) {
	t.Parallel()
	before := correctionFixture(t)
	for _, edits := range [][]TemperatureAxisEdit{
		{{4, 36}, {5, 38}}, // Individually valid against original neighbours, crossing together.
		{{4, 41}, {4, 42}}, {{0, 20}}, {{9, 20}}, {{-1, 20}}, {{4, 10000}},
	} {
		if _, err := EditTemperatureAxes(before.Data, "gas_temperature", edits); err == nil {
			t.Fatal("invalid complete axis draft accepted", edits)
		}
	}
	target, err := EditTemperatureAxes(before.Data, "gas_temperature", []TemperatureAxisEdit{{8, 0}})
	if err != nil {
		t.Fatal("zero-degree heading rejected", err)
	}
	after, _ := OpenDocument(target)
	curve, err := readTemperatureCorrection(after, nil, "gas_temperature")
	if err != nil || curve.Points[0].X == nil || *curve.Points[0].X != 0 {
		t.Fatal("zero-degree heading lost", curve, err)
	}
	// Unchanged whole-degree inputs must preserve the manufacturer's original
	// raw file and its flag, without inverse/forward re-quantisation.
	doc, _ := OpenDocument(before.Data)
	for i := range doc {
		for j := range doc[i].Entries {
			if doc[i].Name == "Generale" && doc[i].Entries[j].Key == "Ufficiale" {
				doc[i].Entries[j].Value = "1"
			}
		}
	}
	original, _ := EncodeDocument(doc)
	current, err := readTemperatureCorrection(doc, nil, "gas_temperature")
	if err != nil {
		t.Fatal(err)
	}
	same := []TemperatureAxisEdit{}
	for _, p := range current.Points {
		if p.X != nil {
			same = append(same, TemperatureAxisEdit{p.Index, int(*p.X)})
		}
	}
	unchanged, err := EditTemperatureAxes(original, "gas_temperature", same)
	if err != nil || !bytes.Equal(unchanged, original) {
		t.Fatal("no-op changed original file", err)
	}
}
