package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"
)

func TestSelectedTemperatureOptionsMatch1428NativeSetterGetterCases(t *testing.T) {
	t.Parallel()
	data, e := os.ReadFile("../../research/temperature_sensor_settings_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var fixture struct {
		SHA   string `json:"exe_sha256"`
		Cases []struct {
			Selector  uint16
			Index     int
			Requested int `json:"requested_c"`
			Raw       byte
			Actual    int `json:"actual_c"`
		}
	}
	if e = json.Unmarshal(data, &fixture); e != nil {
		t.Fatal(e)
	}
	if fixture.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(fixture.Cases) != 1428 {
		t.Fatal("native selected-curve evidence mismatch")
	}
	setups := map[uint16]TemperatureSetup{}
	for _, c := range fixture.Cases {
		setup, ok := setups[c.Selector]
		if !ok {
			before, source := selectedTemperatureFixture(t, c.Selector)
			doc, _ := OpenDocument(before.Data)
			setup, e = ReadTemperatureSetup(doc, before.Reads)
			if e != nil || setup.Low == nil || setup.High == nil {
				t.Fatal(c.Selector, e)
			}
			setups[c.Selector] = setup
			// Keep this source explicit: capability194 is separate from the saved file.
			if len(source[Query{194, -1, -1, true}]) != 30 {
				t.Fatal("missing synthetic capability evidence")
			}
		}
		lowCurve, _, e := selectedTemperatureCurves(map[string]string{"Temperatura.TipoSensoreTemperaturaGas": strconv.Itoa(int(c.Selector))})
		if e != nil {
			t.Fatal(e)
		}
		if c.Requested == -40 {
			raw, e := lowCurve.EncodeCelsius(-40)
			if e != nil || raw != c.Raw || setup.Low.CanDisable != (c.Actual <= -40) {
				t.Fatal("off representability differs from native", c, setup.Low, e)
			}
			continue
		}
		options := setup.Low.Options
		if c.Index == 1 {
			options = setup.High.Options
		}
		found := false
		for _, option := range options {
			if option.Celsius == c.Requested {
				found = true
				if option.Raw != c.Raw || option.Actual != c.Actual {
					t.Fatal("wrong selected-curve option", c, option)
				}
			}
		}
		if !found {
			t.Fatal("native control input absent", c)
		}
	}
	if len(setups) != 21 {
		t.Fatal("missing selected-curve profile")
	}
}

func selectedTemperatureFixture(t *testing.T, selector uint16) (Readback, restoreFixtureSource) {
	t.Helper()
	_, source := sensorLiveFixture(t, selector)
	source[Query{81, -1, -1, true}] = []byte{31, 255, 0, 63}
	source[Query{28, -1, -1, true}] = []byte{0, 0, 1, 0, 0}
	caps := make([]byte, 30)
	caps[6] = 2
	caps[8] = 32
	source[Query{194, -1, -1, true}] = caps
	return restoreReadback(t, source), source
}

func TestSelectedTemperatureDraftReadbackSentinelAndSiblingPreservation(t *testing.T) {
	t.Parallel()
	for reducer := uint16(0); reducer < 7; reducer++ {
		for gas := uint16(0); gas < 3; gas++ {
			selector := reducer | gas<<5
			t.Run(fmt.Sprint(selector), func(t *testing.T) {
				before, source := selectedTemperatureFixture(t, selector)
				target, e := EditTemperatureSetup(before.Data, TemperatureEdit{LowEnabled: ptrBool(true), LowCelsius: ptrInt(-10), HighCelsius: ptrInt(129)})
				if e != nil {
					t.Fatal(e)
				}
				plan, e := PlanRestore(before, target)
				if e != nil {
					t.Fatal(e)
				}
				if len(plan.Writes) != 2 || plan.Writes[0].Record != 81 || plan.Writes[1].Record != 53 {
					t.Fatal("unexpected threshold plan", plan.Writes)
				}
				raw := plan.Writes[0].Data
				if len(raw) != 4 || raw[0] != 31 || raw[3] != 63 {
					t.Fatal("sibling diagnosis thresholds changed", raw)
				}
				for _, w := range plan.Writes {
					source[w.Query], e = w.ApplyToRead(source[w.Query])
					if e != nil {
						t.Fatal(e)
					}
				}
				after := restoreReadback(t, source)
				cmp, e := CompareRestoreConfigurations(after.Data, target, after.Reads)
				if e != nil || len(cmp.Differences) != 0 {
					t.Fatal("threshold readback differs", cmp, e)
				}
				doc, _ := OpenDocument(target)
				limits, e := ReadTemperatureSetup(doc, nil)
				if e != nil {
					t.Fatal(e)
				}
				off, e := EditTemperatureSetup(target, TemperatureEdit{LowEnabled: ptrBool(false)})
				if reducer == 1 {
					if e == nil || limits.Low.CanDisable {
						t.Fatal("unrepresentable off reported as success")
					}
				} else {
					if e != nil || !limits.Low.CanDisable {
						t.Fatal("representable off rejected", e)
					}
					d, _ := OpenDocument(off)
					disabled, e := ReadTemperatureSetup(d, nil)
					if e != nil || disabled.Low.Enabled {
						t.Fatal("off did not remain off", disabled, e)
					}
					unchanged, e := EditTemperatureSetup(off, TemperatureEdit{LowEnabled: ptrBool(false)})
					if e != nil || !bytes.Equal(unchanged, off) {
						t.Fatal("already-off request changed raw bytes", e)
					}
				}
				stale := append([]ReadResult(nil), after.Reads...)
				for i := range stale {
					if stale[i].Query == (Query{81, -1, -1, true}) {
						stale[i].Data = append([]byte(nil), stale[i].Data...)
						stale[i].Data[0]++
					}
				}
				d, _ := OpenDocument(after.Data)
				if _, e := ReadTemperatureSetup(d, stale); e == nil {
					t.Fatal("stale threshold vector presented as current")
				}
			})
		}
	}
}
