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

func sensorDraftFixture(t *testing.T, selector uint16) []byte {
	t.Helper()
	before, _ := restoreFixture(t)
	doc, e := OpenDocument(before.Data)
	if e != nil {
		t.Fatal(e)
	}
	var schema nativeSchema
	if e = json.Unmarshal(nativeSchemaJSON, &schema); e != nil {
		t.Fatal(e)
	}
	values := map[string]string{}
	for _, f := range schema.Fields {
		values[f.Section+"."+f.Key] = f.Default
	}
	components, e := loadComponentSchema()
	if e != nil {
		t.Fatal(e)
	}
	for _, p := range components.Profiles {
		if p.Module == 0 {
			for _, f := range p.Fields {
				values[f.Section+"."+f.Key] = f.Default
			}
		}
	}
	values["Generale.Centralina"] = "MODELLO_2568D"
	values["Generale.Flag1"] = "9344"
	values["Generale.Flag2"] = "137"
	values["Generale.Ufficiale"] = "1"
	values["Temperatura.TipoSensoreTemperaturaGas"] = strconv.Itoa(int(selector))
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
	for i := 0; i < 12; i++ {
		values[fmt.Sprintf("Iniezione.CorrSecondaBancata%d", i)] = strconv.Itoa(i - 6)
	}
	for i := range doc {
		for j := range doc[i].Entries {
			entry := &doc[i].Entries[j]
			if v, ok := values[doc[i].Name+"."+entry.Key]; ok {
				entry.Value = v
			}
		}
	}
	encoded, e := EncodeDocument(doc)
	if e != nil {
		t.Fatal(e)
	}
	return encoded
}

func TestCompleteSensorDraftMatchesNativeMatrixAndPreservesBankTrims(t *testing.T) {
	data, e := os.ReadFile("../../research/sensor_change_matrix_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var evidence struct {
		SHA   string `json:"exe_sha256"`
		Cases []struct {
			Old     uint16 `json:"old_selector"`
			Kind    string
			Code    byte
			Changed []struct {
				Section, Key string
				After        int
			} `json:"changed_fields"`
		}
	}
	if e = json.Unmarshal(data, &evidence); e != nil {
		t.Fatal(e)
	}
	if evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(evidence.Cases) != 210 {
		t.Fatal("missing native transitions")
	}
	baselines := map[uint16][]byte{}
	for _, c := range evidence.Cases {
		t.Run(fmt.Sprintf("%d_%s_%d", c.Old, c.Kind, c.Code), func(t *testing.T) {
			before, ok := baselines[c.Old]
			if !ok {
				before = sensorDraftFixture(t, c.Old)
				baselines[c.Old] = before
			}
			after, e := EditSensorSetup(before, c.Kind, c.Code)
			if e != nil {
				t.Fatal(e)
			}
			same := c.Kind == "reducer" && byte(c.Old&31) == c.Code || c.Kind == "gas" && byte(c.Old>>5) == c.Code
			if same {
				if !bytes.Equal(before, after) {
					t.Fatal("same-selector draft changed file bytes")
				}
				return
			}
			a, _ := OpenDocument(before)
			b, _ := OpenDocument(after)
			av, bv := documentValues(a), documentValues(b)
			got := map[string]string{}
			for k, v := range bv {
				if av[k] != v {
					got[k] = v
				}
			}
			want := map[string]string{"Generale.Ufficiale": "0"}
			for _, f := range c.Changed {
				want[f.Section+"."+f.Key] = strconv.Itoa(f.After)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatal("complete draft differs from native", got, want)
			}
			for i := 0; i < 12; i++ {
				key := fmt.Sprintf("Iniezione.CorrSecondaBancata%d", i)
				if av[key] != bv[key] {
					t.Fatal("bank trim changed", key)
				}
			}
			if _, e := ReadSensorSetup(b, nil); e != nil {
				t.Fatal("draft profile invalid", e)
			}
			cmp, e := CompareRestoreConfigurations(before, after, nil)
			if e != nil {
				t.Fatal(e)
			}
			if !cmp.CanRestore || cmp.Blocked != 0 {
				t.Fatal("canonical draft cannot be reviewed", cmp)
			}
		})
	}
}

func TestCompleteSensorDraftRejectsInvalidDependencies(t *testing.T) {
	base := sensorDraftFixture(t, 0)
	for _, edit := range [][3]string{{"Generale", "Flag1", "0"}, {"Generale", "Flag2", "0"}, {"Generale", "Centralina", "other"}, {"Temperatura", "TipoSensoreTemperaturaGas", "7"}, {"Iniezione", "CorrSecondaBancata11", "128"}, {"Accensione-Cambio", "TemperaturaMotoreCambio", "256"}, {"PRERISCALDAMENTO_ADVANCED", "TemperaturaGas11", "NaN"}} {
		changed := mutateConfiguration(t, base, edit[0], edit[1], edit[2])
		if _, e := EditSensorSetup(changed, "reducer", 2); e == nil {
			t.Fatal("invalid migration accepted", edit)
		}
	}
	if _, e := EditSensorSetup(mutateConfiguration(t, base, "Temperatura", "RifTempCambio5", "256"), "gas", 1); e == nil {
		t.Fatal("malformed optional axis accepted")
	}
	for _, request := range []struct {
		kind string
		code byte
	}{{"gas", 3}, {"reducer", 7}, {"other", 0}} {
		if _, e := EditSensorSetup(base, request.kind, request.code); e == nil {
			t.Fatal("unknown selector request accepted")
		}
	}
}
