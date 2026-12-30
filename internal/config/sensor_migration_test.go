package config

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestSensorRawMigrationMatchesNativeParents(t *testing.T) {
	data, err := os.ReadFile("../../research/sensor_change_matrix_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		SHA   string `json:"exe_sha256"`
		Cases []struct {
			Old     uint16 `json:"old_selector"`
			Kind    string `json:"kind"`
			Code    byte   `json:"code"`
			Changed []struct {
				Section, Key  string
				Before, After int
			} `json:"changed_fields"`
		}
	}
	if err = json.Unmarshal(data, &evidence); err != nil {
		t.Fatal(err)
	}
	if evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(evidence.Cases) != 210 {
		t.Fatal("invalid native transition evidence")
	}
	var schema nativeSchema
	if err = json.Unmarshal(nativeSchemaJSON, &schema); err != nil {
		t.Fatal(err)
	}
	for _, c := range evidence.Cases {
		t.Run(fmt.Sprintf("%d_%s_%d", c.Old, c.Kind, c.Code), func(t *testing.T) {
			values := map[string]string{}
			for _, f := range schema.Fields {
				values[f.Section+"."+f.Key] = f.Default
			}
			values["Temperatura.TipoSensoreTemperaturaGas"] = strconv.Itoa(int(c.Old))
			values["Generale.Ufficiale"] = "1"
			for _, k := range []string{"TemperaturaCambio", "TemperaturaMotoreCambio"} {
				values["Accensione-Cambio."+k] = "113"
			}
			for i, v := range []int{247, 12, 195, 155} {
				values[fmt.Sprintf("Diagnosi.TempDiagnosi%d", i)] = strconv.Itoa(v)
			}
			for _, prefix := range []string{"Rif", "RifMot"} {
				for i, v := range []int{0, 38, 50, 67, 88, 100, 113, 127, 141, 255} {
					values[fmt.Sprintf("Temperatura.%s%d", prefix, i)] = strconv.Itoa(v)
				}
			}
			for i, v := range []int{231, 224, 215, 206, 195, 182, 169, 155, 141} {
				values[fmt.Sprintf("Accensione-Cambio.Prt%05d", 180+i)] = strconv.Itoa(v)
			}
			before := map[string]string{}
			for k, v := range values {
				before[k] = v
			}
			got, e := sensorRawChanges(values, c.Kind, c.Code)
			if e != nil {
				t.Fatal(e)
			}
			if !reflect.DeepEqual(values, before) {
				t.Fatal("input configuration mutated")
			}
			same := c.Kind == "reducer" && byte(c.Old&31) == c.Code || c.Kind == "gas" && byte(c.Old>>5) == c.Code
			if same {
				if len(got) != 0 {
					t.Fatal("no-op quantized settings", got)
				}
				return
			}
			want := map[string]string{"Generale.Ufficiale": "0"}
			for _, f := range c.Changed {
				// Optional vector261 needs separate component availability/serialization.
				if f.Section == "Temperatura" && strings.HasPrefix(f.Key, "RifTempCambio") {
					continue
				}
				key := f.Section + "." + f.Key
				if values[key] != strconv.Itoa(f.Before) {
					t.Fatal("baseline differs from native", key, values[key], f.Before)
				}
				want[key] = strconv.Itoa(f.After)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("raw dependency mismatch\ngot %v\nwant%v", got, want)
			}
			for i := 0; i < 12; i++ {
				if _, ok := got[fmt.Sprintf("Iniezione.CorrSecondaBancata%d", i)]; ok {
					t.Fatal("legacy record158 axis became bank trims")
				}
			}
		})
	}
}

func TestSensorRawMigrationRejectsUnknownAndIncompleteInputs(t *testing.T) {
	for _, request := range []struct {
		selector, kind string
		code           byte
	}{{"256", "gas", 0}, {"7", "reducer", 0}, {"0", "gas", 3}, {"0", "reducer", 7}, {"0", "other", 0}, {"bad", "gas", 0}, {"0", "gas", 1}} {
		if _, err := sensorRawChanges(map[string]string{"Temperatura.TipoSensoreTemperaturaGas": request.selector}, request.kind, request.code); err == nil {
			t.Fatal("invalid/incomplete input accepted", request)
		}
	}
}
