package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/acheronfail/prado_view/internal/temperature"
)

func TestSensorComponentMigrationMatchesNativeParentCallbacks(t *testing.T) {
	t.Parallel()
	data, e := os.ReadFile("../../research/sensor_change_matrix_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var f struct {
		SHA   string `json:"exe_sha256"`
		Cases []struct {
			Old       uint16 `json:"old_selector"`
			Kind      string
			Code      byte
			After     int `json:"component_raw_after"`
			Callbacks []struct {
				Operation string
				Index     int
				Value     float64 `json:"stored_value"`
			} `json:"component_callbacks"`
		}
	}
	if e = json.Unmarshal(data, &f); e != nil {
		t.Fatal(e)
	}
	if f.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(f.Cases) != 210 {
		t.Fatal("native evidence mismatch")
	}
	curves := temperature.LoadCurves()
	preQ, delayQ := Query{241, 11, -1, false}, Query{261, -1, -1, true}
	for _, c := range f.Cases {
		t.Run(fmt.Sprintf("%d_%s_%d", c.Old, c.Kind, c.Code), func(t *testing.T) {
			profile, e := temperature.SensorSelection(c.Old)
			if e != nil {
				t.Fatal(e)
			}
			raw, e := curves[profile.Reducer.Curve].EncodeCelsius(20)
			if e != nil {
				t.Fatal(e)
			}
			pre := []byte{raw, 0}
			delay := []byte{231, 195, 142, 89, 51, 0}
			reads := []ReadResult{{Query: preQ, Available: true, Data: pre}, {Query: delayQ, Available: true, Data: delay}}
			next := c.Old&^31 | uint16(c.Code)
			if c.Kind == "gas" {
				next = c.Old&^224 | uint16(c.Code)<<5
			}
			plan, e := sensorComponentChanges(c.Old, next, reads)
			if e != nil {
				t.Fatal(e)
			}
			if len(plan.Unavailable) != 0 {
				t.Fatal("available evidence discarded")
			}
			expected := map[Query][]byte{}
			if next != c.Old {
				if c.Kind == "reducer" {
					after := []byte{byte(c.After), 0}
					if !bytes.Equal(pre, after) {
						expected[preQ] = after
					}
				} else {
					after := make([]byte, 6)
					n := 0
					for _, callback := range c.Callbacks {
						if callback.Operation == "SetVectorData" {
							after[callback.Index] = byte(callback.Value)
							n++
						}
					}
					if n != 6 {
						t.Fatal("missing native vector callbacks")
					}
					if !bytes.Equal(delay, after) {
						expected[delayQ] = after
					}
				}
			}
			got := map[Query][]byte{}
			for _, dependency := range plan.Dependencies {
				got[dependency.Query] = dependency.After
				before := pre
				if dependency.Query == delayQ {
					before = delay
				}
				if !bytes.Equal(before, dependency.Before) {
					t.Fatal("dependency baseline mismatch")
				}
				// Planner owns its baseline bytes and must not alias a live reader buffer.
				dependency.Before[0] ^= 255
				if !bytes.Equal(reads[0].Data, []byte{raw, 0}) || !bytes.Equal(reads[1].Data, []byte{231, 195, 142, 89, 51, 0}) {
					t.Fatal("reader data aliased/mutated")
				}
			}
			if !reflect.DeepEqual(got, expected) {
				t.Fatal("component migration differs from native", got, expected)
			}
		})
	}
}

func TestSensorComponentMigrationAvailabilityAndInvalidPayloads(t *testing.T) {
	t.Parallel()
	pre, delay := Query{241, 11, -1, false}, Query{261, -1, -1, true}
	for _, reads := range [][]ReadResult{nil, {{Query: pre, Available: false}, {Query: delay, Available: false}}} {
		plan, e := sensorComponentChanges(0, 33, reads)
		if e != nil || len(plan.Dependencies) != 0 || !reflect.DeepEqual(plan.Unavailable, []Query{pre, delay}) {
			t.Fatal("unavailable defaults became dependencies", plan, e)
		}
	}
	for _, test := range []struct {
		q      Query
		target uint16
		data   []byte
	}{{pre, 1, nil}, {pre, 1, []byte{141}}, {pre, 1, []byte{141, 0, 0}}, {delay, 32, []byte{1, 2, 3, 4, 5}}, {delay, 32, make([]byte, 7)}} {
		if _, e := sensorComponentChanges(0, test.target, []ReadResult{{Query: test.q, Available: true, Data: test.data}}); e == nil {
			t.Fatal("malformed component payload accepted", test)
		}
	}
	for _, pair := range [][2]uint16{{7, 0}, {0, 7}, {256, 0}, {0, 96}} {
		if _, e := sensorComponentChanges(pair[0], pair[1], nil); e == nil {
			t.Fatal("unknown profile accepted", pair)
		}
	}
	plan, e := sensorComponentChanges(0, 0, nil)
	if e != nil || len(plan.Dependencies) != 0 || len(plan.Unavailable) != 0 {
		t.Fatal("no-op needs no component reads", plan, e)
	}
}

func TestPreInjectionMigrationNativePrecisionAndBoundsMatrix(t *testing.T) {
	t.Parallel()
	data, e := os.ReadFile("../../research/sensor_selection_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var fixture struct {
		SHA        string `json:"exe_sha256"`
		Migrations []struct {
			Old     string  `json:"old_curve"`
			New     string  `json:"new_curve"`
			Before  uint16  `json:"before_raw"`
			Celsius float64 `json:"engineering_c"`
			After   byte    `json:"after_raw"`
		} `json:"component_migrations"`
	}
	if e = json.Unmarshal(data, &fixture); e != nil {
		t.Fatal(e)
	}
	if fixture.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(fixture.Migrations) != 441 {
		t.Fatal("native component conversion evidence mismatch")
	}
	codes := map[string]uint16{"default": 0, "reducer1": 1, "reducer2_38": 2, "reducer3": 3, "reducer4": 4, "reducer5": 5, "reducer6": 6}
	schema, e := loadComponentSchema()
	if e != nil {
		t.Fatal(e)
	}
	format := schema.Formats["PreInj_temperaturaGas"]
	curves := temperature.LoadCurves()
	for _, sample := range fixture.Migrations {
		old, ok := codes[sample.Old]
		if !ok {
			t.Fatal("unknown native curve")
		}
		next, ok := codes[sample.New]
		if !ok {
			t.Fatal("unknown native target curve")
		}
		// Check the native GetDouble value before the setter's clamp separately.
		c, _, e := curves[sample.Old].CelsiusWord(sample.Before)
		if e != nil {
			t.Fatal(e)
		}
		c, e = format.roundEngineering(c)
		if e != nil || c != sample.Celsius {
			t.Fatal("native component precision mismatch", sample, c, e)
		}
		before := []byte{byte(sample.Before), byte(sample.Before >> 8)}
		plan, e := sensorComponentChanges(old, next, []ReadResult{{Query: Query{241, 11, -1, false}, Available: true, Data: before}})
		if e != nil {
			t.Fatal(e)
		}
		if old == next || sample.Before == uint16(sample.After) {
			if len(plan.Dependencies) != 0 {
				t.Fatal("no-op component migration changed", sample, plan)
			}
		} else if len(plan.Dependencies) != 1 || !bytes.Equal(plan.Dependencies[0].After, []byte{sample.After, 0}) {
			t.Fatal("component raw migration differs from complete native converter", sample, plan)
		}
	}
}
