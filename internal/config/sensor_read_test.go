package config

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/acheronfail/prado_view/internal/temperature"
)

func TestCompleteConfigurationReadAllOrdinarySensorProfiles(t *testing.T) {
	t.Parallel()
	data, e := os.ReadFile("../../research/sensor_selection_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var evidence struct {
		Migrations []struct {
			Old     string  `json:"old_curve"`
			Raw     uint16  `json:"before_raw"`
			Celsius float64 `json:"engineering_c"`
		} `json:"component_migrations"`
	}
	if e = json.Unmarshal(data, &evidence); e != nil {
		t.Fatal(e)
	}
	expected := map[string]string{}
	for _, sample := range evidence.Migrations {
		if sample.Raw == 88 {
			expected[sample.Old] = strconv.FormatFloat(sample.Celsius, 'g', 6, 64)
		}
	}
	if len(expected) != 7 {
		t.Fatal("missing native selected-curve component evidence")
	}
	_, source := restoreFixture(t)
	preQ := Query{241, 11, -1, false}
	source[preQ] = []byte{88, 0}
	source[Query{158, -1, -1, true}] = []byte{250, 251, 252, 253, 254, 255, 0, 1, 2, 3, 4, 5}
	for reducer := uint16(0); reducer < 7; reducer++ {
		for gas := uint16(0); gas < 3; gas++ {
			selector := reducer | gas<<5
			t.Run(fmt.Sprint(selector), func(t *testing.T) {
				source[Query{134, -1, -1, false}] = []byte{byte(selector), 0}
				calls := 0
				reader := NewReader(sourceFunc(func(record uint16, row, column int, vector bool) ([]byte, error) {
					if record == 134 {
						calls++
					}
					return source.ReadParameter(record, row, column, vector)
				}), 0)
				doc, e := ReadDocument(context.Background(), reader, "0038340b", "synthetic.ml8")
				if e != nil {
					t.Fatal(e)
				}
				values := documentValues(doc)
				if values["Temperatura.TipoSensoreTemperaturaGas"] != strconv.Itoa(int(selector)) {
					t.Fatal("selector lost")
				}
				profile, e := temperature.SensorSelection(selector)
				if e != nil {
					t.Fatal(e)
				}
				if got := values["PRERISCALDAMENTO_ADVANCED.TemperaturaGas11"]; got != expected[profile.Reducer.Curve] {
					t.Fatal("full export used wrong temperature curve", selector, got, expected[profile.Reducer.Curve])
				}
				for i := 0; i < 12; i++ {
					key := fmt.Sprintf("Iniezione.CorrSecondaBancata%d", i)
					if values[key] != strconv.Itoa(i-6) {
						t.Fatal("signed bank correction changed", key, values[key])
					}
				}
				if calls != 1 {
					t.Fatal("selector not shared by native/component export", calls)
				}
				sensors, e := ReadSensorSetup(doc, reader.Results())
				if e != nil || sensors.Reducer != profile.Reducer.Name || sensors.Gas != profile.Gas.Name {
					t.Fatal("configured names disagree with exported profile", sensors, e)
				}
			})
		}
	}
}

func TestCompleteReadRejectsUnknownSensorProfilesBeforeExport(t *testing.T) {
	t.Parallel()
	_, source := restoreFixture(t)
	for _, raw := range [][]byte{{7, 0}, {31, 0}, {96, 0}, {0, 1}, {255, 255}, {0, 0, 0}, {}} {
		source[Query{134, -1, -1, false}] = raw
		if doc, e := ReadDocument(context.Background(), NewReader(source, 0), "0038340b", "synthetic.ml8"); e == nil || doc != nil {
			t.Fatal("unknown/malformed selector produced a complete backup", raw, e)
		}
	}
	delete(source, Query{134, -1, -1, false})
	if doc, e := ReadDocument(context.Background(), NewReader(source, 0), "0038340b", "synthetic.ml8"); e == nil || doc != nil {
		t.Fatal("unavailable selector exported", e)
	}
}
