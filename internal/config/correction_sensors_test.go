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

func TestSelectedCorrectionAxesMatch10752NativeHeaders(t *testing.T) {
	t.Parallel()
	data, e := os.ReadFile("../../research/correction_sensor_axes_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var fixture struct {
		SHA  string `json:"exe_sha256"`
		Axes []struct {
			Selector uint16
			Kind     string
			Raw      byte
			Display  int `json:"display_c"`
		} `json:"temperature_axes"`
	}
	if e = json.Unmarshal(data, &fixture); e != nil {
		t.Fatal(e)
	}
	if fixture.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(fixture.Axes) != 10752 {
		t.Fatal("native selected-curve axis evidence mismatch")
	}
	for _, sample := range fixture.Axes {
		reducer, gas, e := selectedTemperatureCurves(map[string]string{"Temperatura.TipoSensoreTemperaturaGas": strconv.Itoa(int(sample.Selector))})
		if e != nil {
			t.Fatal(e)
		}
		curve := reducer
		if sample.Kind == "reducer_temperature" {
			curve = gas
		} else if sample.Kind != "gas_temperature" {
			t.Fatal("unknown native axis")
		}
		got, e := curve.CorrectionCelsius(sample.Raw)
		if e != nil || got != sample.Display {
			t.Fatal("selected-curve heading differs from native", sample, got, e)
		}
	}
}

func TestCorrectionReadEditAndRoundTripAllOrdinarySensorProfiles(t *testing.T) {
	t.Parallel()
	for reducer := uint16(0); reducer < 7; reducer++ {
		for gas := uint16(0); gas < 3; gas++ {
			selector := reducer | gas<<5
			t.Run(fmt.Sprint(selector), func(t *testing.T) {
				_, source := sensorLiveFixture(t, selector)
				for _, record := range []uint16{43, 93} {
					source[Query{record, -1, -1, true}] = []byte{100, 99, 99, 100, 101, 103, 105, 108, 112}
				}
				before := restoreReadback(t, source)
				doc, _ := OpenDocument(before.Data)
				curves := ReadCorrectionCurves(doc, before.Reads)
				for _, kind := range []string{"gas_temperature", "reducer_temperature"} {
					var selected *CorrectionCurve
					for i := range curves {
						if curves[i].Kind == kind {
							selected = &curves[i]
						}
					}
					if selected == nil || len(selected.Points) != 9 || selected.Points[8].Index != 0 || selected.Points[8].X != nil {
						t.Fatal("temperature correction disappeared or lost Over", kind, curves)
					}
					target, e := EditCorrections(before.Data, kind, []CorrectionEdit{{Index: 4, Value: -3}})
					if e != nil {
						t.Fatal(e)
					}
					plan, e := PlanRestore(before, target)
					if e != nil {
						t.Fatal(e)
					}
					record := uint16(93)
					axisRecord := uint16(92)
					if kind == "reducer_temperature" {
						record = 43
						axisRecord = 42
					}
					if len(plan.Writes) != 2 || plan.Writes[0].Record != record || plan.Writes[1].Record != 53 {
						t.Fatal("wrong selected-curve coefficient plan", plan.Writes)
					}
					written := plan.Writes[0].Data
					if len(written) != 9 || written[4] != 97 {
						t.Fatal("coefficient scale changed", written)
					}
					for i, b := range written {
						if i != 4 && b != source[plan.Writes[0].Query][i] {
							t.Fatal("coefficient sibling changed")
						}
					}
					simulated := restoreFixtureSource{}
					for q, v := range source {
						simulated[q] = v
					}
					for _, w := range plan.Writes {
						simulated[w.Query], e = w.ApplyToRead(simulated[w.Query])
						if e != nil {
							t.Fatal(e)
						}
					}
					after := restoreReadback(t, simulated)
					afterDoc, _ := OpenDocument(after.Data)
					updated, e := readTemperatureCorrection(afterDoc, after.Reads, kind)
					if e != nil {
						t.Fatal(e)
					}
					for i, p := range selected.Points {
						if p.Label != updated.Points[i].Label || !reflect.DeepEqual(p.X, updated.Points[i].X) {
							t.Fatal("coefficient edit changed temperature headings")
						}
					}
					cmp, e := CompareRestoreConfigurations(after.Data, target, after.Reads)
					if e != nil || len(cmp.Differences) != 0 {
						t.Fatal("complete coefficient readback mismatch", cmp, e)
					}
					unchanged, e := EditCorrections(before.Data, kind, nil)
					if e != nil || !bytes.Equal(unchanged, before.Data) {
						t.Fatal("no-op quantized a selected-curve table")
					}
					for _, q := range []Query{{record, -1, -1, true}, {axisRecord, -1, -1, true}} {
						stale := append([]ReadResult(nil), before.Reads...)
						for i := range stale {
							if stale[i].Query == q {
								stale[i].Data = append([]byte(nil), stale[i].Data...)
								stale[i].Data[1]++
							}
						}
						if _, e := readTemperatureCorrection(doc, stale, kind); e == nil {
							t.Fatal("stale correction evidence accepted", kind, q)
						}
					}
				}
			})
		}
	}
}
