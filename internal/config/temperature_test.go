package config

import (
	"github.com/acheronfail/prado_view/internal/temperature"
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strconv"
	"testing"
)

func temperatureFixture(t *testing.T) Readback {
	t.Helper()
	_, source := restoreFixture(t)
	source[Query{81, -1, -1, true}] = []byte{247, 5, 247, 22}
	source[Query{28, -1, -1, true}] = []byte{0, 0, 1, 0, 0}
	caps := make([]byte, 30)
	caps[6] = 2
	caps[8] = 32
	source[Query{194, -1, -1, true}] = caps
	return restoreReadback(t, source)
}
func TestGasTemperatureLimitsMatchNativeSettersAndGetters(t *testing.T) {
	t.Parallel()
	data, e := os.ReadFile("../../research/temperature_settings_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var fixture struct {
		SHA   string `json:"exe_sha256"`
		Cases []struct {
			Index     int  `json:"index"`
			Requested int  `json:"requested_c"`
			Raw       byte `json:"raw"`
			Actual    int  `json:"actual_c"`
		}
	}
	if e = json.Unmarshal(data, &fixture); e != nil {
		t.Fatal(e)
	}
	if fixture.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(fixture.Cases) != 68 {
		t.Fatal("bad native evidence")
	}
	for _, c := range fixture.Cases {
		var raw byte
		var actual int
		var e error
		if c.Requested == -40 {
			raw, actual, e = temperature.EncodeDefault(-40)
		} else {
			raw, actual, e = temperature.EncodeGasLimit(c.Requested, c.Index == 1)
		}
		if e != nil || raw != c.Raw || actual != c.Actual {
			t.Fatal("native temperature mismatch", c, raw, actual, e)
		}
	}
}
func TestTemperatureStagingToggleQuantisationAndWholeVector(t *testing.T) {
	t.Parallel()
	before := temperatureFixture(t)
	doc, _ := OpenDocument(before.Data)
	s, e := ReadTemperatureSetup(doc, before.Reads)
	if e != nil || s.Low == nil || s.High == nil || s.Low.Enabled || s.High.Celsius != 140 {
		t.Fatal(s, e)
	}
	on := true
	off := false
	low := -10
	high := 129
	for _, test := range []struct {
		edit            TemperatureEdit
		rawLow, rawHigh string
	}{{TemperatureEdit{LowEnabled: &on}, "195", "5"}, {TemperatureEdit{LowEnabled: &on, LowCelsius: &low}, "215", "5"}, {TemperatureEdit{HighCelsius: &high}, "247", "7"}} {
		data, e := EditTemperatureSetup(before.Data, test.edit)
		if e != nil {
			t.Fatal(e)
		}
		after, _ := OpenDocument(data)
		v := documentValues(after)
		if v["Diagnosi.TempDiagnosi2"] != test.rawLow || v["Diagnosi.TempDiagnosi1"] != test.rawHigh || v["Diagnosi.TempDiagnosi0"] != "247" || v["Diagnosi.TempDiagnosi3"] != "22" {
			t.Fatal("unexpected dependent values", v["Diagnosi.TempDiagnosi2"], v["Diagnosi.TempDiagnosi1"])
		}
		for k, value := range documentValues(doc) {
			if k != "Diagnosi.TempDiagnosi1" && k != "Diagnosi.TempDiagnosi2" && k != "Generale.Ufficiale" && v[k] != value {
				t.Fatal("unrelated setting changed", k)
			}
		}
		plan, e := PlanRestore(before, data)
		if e != nil || len(plan.Writes) != 1 || plan.Writes[0].Record != 81 || !bytes.Equal(plan.Writes[0].Data, []byte{247, byte(mustInt(t, test.rawHigh)), byte(mustInt(t, test.rawLow)), 22}) {
			t.Fatal("threshold vector plan", plan, e)
		}
	}
	data, e := EditTemperatureSetup(before.Data, TemperatureEdit{LowEnabled: &off})
	if e != nil || !bytes.Equal(before.Data, data) {
		t.Fatal("unchanged off mutated", e)
	}
	enabled, e := EditTemperatureSetup(before.Data, TemperatureEdit{LowEnabled: &on})
	if e != nil {
		t.Fatal(e)
	}
	disabled, e := EditTemperatureSetup(enabled, TemperatureEdit{LowEnabled: &off})
	if e != nil || !bytes.Equal(before.Data, disabled) {
		t.Fatal("toggle did not restore sentinel", e)
	}
	current := 140
	data, e = EditTemperatureSetup(before.Data, TemperatureEdit{HighCelsius: &current})
	if e != nil || !bytes.Equal(before.Data, data) {
		t.Fatal("no-op high quantized", e)
	}
	for _, edit := range []TemperatureEdit{{}, {LowEnabled: &off, LowCelsius: &low}, {HighCelsius: ptrInt(109)}, {LowEnabled: &on, LowCelsius: ptrInt(16)}} {
		if _, e := EditTemperatureSetup(before.Data, edit); e == nil {
			t.Fatal("invalid edit accepted", edit)
		}
	}
}
func ptrInt(n int) *int { return &n }
func mustInt(t *testing.T, s string) int {
	t.Helper()
	n, e := strconv.Atoi(s)
	if e != nil {
		t.Fatal(e)
	}
	return n
}
func TestTemperatureLiveCapabilitiesAndAvailability(t *testing.T) {
	t.Parallel()
	before := temperatureFixture(t)
	doc, _ := OpenDocument(before.Data)
	for _, record := range []uint16{3, 81, 134, 194} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Record == record {
				reads[i].Available = false
			}
		}
		if _, e := ReadTemperatureSetup(doc, reads); e == nil {
			t.Fatal("unavailable input accepted", record)
		}
	}
	reads := append([]ReadResult(nil), before.Reads...)
	for i := range reads {
		if reads[i].Record == 194 {
			reads[i].Data = make([]byte, 30)
			reads[i].Data[6] = 2
		}
	}
	s, e := ReadTemperatureSetup(doc, reads)
	if e != nil || s.Low == nil || s.High != nil {
		t.Fatal("high capability ignored", s, e)
	}
	for i := range reads {
		if reads[i].Record == 194 {
			reads[i].Data[6] = 0
		}
	}
	if _, e = ReadTemperatureSetup(doc, reads); e == nil {
		t.Fatal("absent capabilities became controls")
	}
	if _, e = ReadTemperatureSetup(doc, nil); e != nil {
		t.Fatal("offline file should not require serialized capabilities", e)
	}
	raw := restoreReads(before.Reads)[Query{81, -1, -1, true}].Data
	if !reflect.DeepEqual(raw, []byte{247, 5, 247, 22}) {
		t.Fatal(raw)
	}
}

func TestTemperatureHighVisibilityAndProfiles(t *testing.T) {
	t.Parallel()
	before := temperatureFixture(t)
	for _, change := range [][3]string{{"Diagnosi", "Abilitazione2", "0"}, {"Generale", "Flag1", "9360"}, {"Temperatura", "TipoSensoreTemperaturaGas", "255"}} {
		doc, _ := OpenDocument(before.Data)
		for i := range doc {
			for j := range doc[i].Entries {
				if doc[i].Name == change[0] && doc[i].Entries[j].Key == change[1] {
					doc[i].Entries[j].Value = change[2]
				}
			}
		}
		data, _ := EncodeDocument(doc)
		if change[0] == "Diagnosi" {
			s, e := ReadTemperatureSetup(doc, before.Reads)
			if e != nil || s.High != nil || s.Low == nil {
				t.Fatal("disabled diagnosis exposed", s, e)
			}
			if _, e := EditTemperatureSetup(data, TemperatureEdit{HighCelsius: ptrInt(120)}); e == nil {
				t.Fatal("disabled high diagnosis edited")
			}
		} else if _, e := EditTemperatureSetup(data, TemperatureEdit{LowEnabled: ptrBool(true)}); e == nil {
			t.Fatal("unsupported temperature profile edited", change)
		}
	}
}
func ptrBool(b bool) *bool { return &b }
