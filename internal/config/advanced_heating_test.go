package config

import (
	"github.com/acheronfail/prado_view/internal/protocol"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"strconv"
	"testing"
)

func advancedHeatingFixture(t *testing.T) (Readback, restoreFixtureSource) {
	_, s := heatingFixture(t)
	s[Query{194, -1, -1, true}][10] |= 2
	s[Query{74, -1, -1, true}] = []byte{232, 3, 244, 1}
	for _, p := range []struct {
		i int
		v uint16
	}{{0, 1000}, {1, 7000}, {3, 5000}, {4, 1000}, {11, 141}} {
		b := make([]byte, 2)
		binary.LittleEndian.PutUint16(b, p.v)
		s[Query{241, p.i, -1, false}] = b
	}
	return restoreReadback(t, s), s
}
func TestAdvancedHeatingCodecsAndLimitsMatchNative(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/advanced_heating_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var proof struct {
		Bounds      [][]float64
		Conversions []struct {
			Name   string
			Lo, Hi float64
			Values [][3]float64
		}
	}
	if e = json.Unmarshal(b, &proof); e != nil || len(proof.Bounds) != 378 || len(proof.Conversions) != 5 {
		t.Fatal("native proof", e)
	}
	for _, c := range proof.Bounds {
		if int(c[3])&0x60 != 0 && c[4] == 0 && advancedHeatingPeakMaximum(uint16(c[0]), uint16(c[1])) != min(65535, int(c[6])) {
			t.Fatal("native peak maximum mismatch", c)
		}
	}
	before, _ := advancedHeatingFixture(t)
	v := documentValues(mustDoc(t, before.Data))
	// Every value offered by the advanced temperature input must round-trip
	// through all seven reducer curves; gas selection must not change its codec.
	for reducer := 0; reducer < 7; reducer++ {
		for gas := 0; gas < 3; gas++ {
			v["Temperatura.TipoSensoreTemperaturaGas"] = strconv.Itoa(reducer | gas<<5)
			f := advancedHeatingFields[4]
			for n := 0; n <= 40; n += 2 {
				raw, e := advancedHeatingRaw(f, float64(n), v)
				if e != nil {
					t.Fatal(e)
				}
				actual, e := advancedHeatingValue(f, raw, v)
				if e != nil {
					t.Fatal(e)
				}
				stored, _ := strconv.ParseFloat(actual, 64)
				canonical, e := advancedHeatingRaw(f, stored, v)
				if e != nil || canonical != raw {
					t.Fatal("temperature choice does not round-trip", reducer, gas, n, raw, actual, e)
				}
			}
		}
	}
	v["Temperatura.TipoSensoreTemperaturaGas"] = "0"
	count := 0
	for _, p := range proof.Conversions {
		for _, f := range advancedHeatingFields {
			if p.Name != f.Component {
				continue
			}
			for _, row := range p.Values {
				if row[0] < p.Lo || row[0] > p.Hi {
					continue
				}
				count++
				raw, e := advancedHeatingRaw(f, row[0], v)
				if e != nil || raw != uint16(row[1]) {
					t.Fatal("native encode mismatch", p.Name, row, raw, e)
				}
				actual, e := advancedHeatingValue(f, raw, v)
				n, _ := strconv.ParseFloat(actual, 64)
				if e != nil || math.Abs(n-row[2]) > 1e-9 {
					t.Fatal("native readback mismatch", p.Name, row, n, e)
				}
			}
		}
	}
	if count != 5801 {
		t.Fatal("conversion coverage", count)
	}
}
func TestAdvancedHeatingReviewRestoreCapabilitiesAndSelectedCurves(t *testing.T) {
	t.Parallel()
	before, source := advancedHeatingFixture(t)
	edit := HeatingEdit{Advanced: map[string]float64{"peak_microseconds": 1200, "hold_milliseconds": 8.1, "petrol_minimum_milliseconds": 6.1, "pressure_maximum_bar": 1.2, "gas_temperature_celsius": 24}}
	target, e := EditHeatingSettings(before.Data, edit)
	if e != nil {
		t.Fatal(e)
	}
	cmp, e := CompareHeatingConfigurations(before.Data, target, before.Reads, edit)
	if e != nil || !cmp.CanRestore {
		t.Fatal("advanced review", e, cmp)
	}
	for _, d := range cmp.Differences {
		if d.Key != "Ufficiale" && d.Label == "" {
			t.Fatal("unnamed review", d)
		}
	}
	plan, e := PlanHeatingRestore(before, target, edit)
	if e != nil {
		t.Fatal(e)
	}
	var rows []int
	for _, w := range plan.Writes {
		if w.Record == 241 {
			rows = append(rows, w.Row)
		}
		source[w.Query], e = w.ApplyToRead(source[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	if len(rows) != 5 {
		t.Fatal("missing advanced words", rows)
	}
	after := restoreReadback(t, source)
	cmp, e = CompareRestoreConfigurations(after.Data, target, after.Reads)
	if e != nil || len(cmp.Differences) != 0 {
		t.Fatal("full roundtrip", e, cmp)
	}
	back, e := PlanRestore(after, before.Data)
	if e != nil {
		t.Fatal(e)
	}
	for _, w := range back.Writes {
		source[w.Query], e = w.ApplyToRead(source[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	restored := restoreReadback(t, source)
	cmp, _ = CompareConfigurations(restored.Data, before.Data)
	if len(cmp.Differences) != 0 {
		t.Fatal("original backup", cmp)
	}
	for _, q := range []Query{{194, -1, -1, true}, {74, -1, -1, true}, {121, -1, -1, false}, {241, 1, -1, false}, {241, 11, -1, false}} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Query == q {
				reads[i].Available = false
			}
		}
		if _, e := CompareHeatingConfigurations(before.Data, target, reads, edit); e == nil {
			t.Fatal("missing live prerequisite accepted", q)
		}
	}
	same, e := EditHeatingSettings(before.Data, HeatingEdit{Advanced: map[string]float64{"gas_temperature_celsius": 20}})
	if e != nil || !bytes.Equal(same, before.Data) {
		t.Fatal("rounded no-op changed bytes", e)
	}
	for _, bad := range []map[string]float64{{"unknown": 1}, {"peak_microseconds": 2561}, {"peak_microseconds": .5}, {"pressure_maximum_bar": 1.7}, {"petrol_minimum_milliseconds": 1.9}, {"hold_milliseconds": 20.1}, {"gas_temperature_celsius": 1}} {
		if _, e := EditHeatingSettings(before.Data, HeatingEdit{Advanced: bad}); e == nil {
			t.Fatal("invalid advanced edit", bad)
		}
	}
	legacy := 1
	if _, e := EditHeatingSettings(before.Data, HeatingEdit{Advanced: edit.Advanced, Peak: &legacy}); e == nil {
		t.Fatal("mixed family accepted")
	}
	for reducer := 0; reducer < 7; reducer++ {
		for gas := 0; gas < 3; gas++ {
			source[Query{134, -1, -1, false}] = []byte{byte(reducer | gas<<5), 0}
			source[preInjectionTemperatureQuery] = []byte{141, 0}
			current := restoreReadback(t, source)
			for _, wanted := range []float64{0, 24, 40} {
				desired := HeatingEdit{Advanced: map[string]float64{"gas_temperature_celsius": wanted}}
				out, e := EditHeatingSettings(current.Data, desired)
				if e != nil {
					t.Fatal(reducer, gas, wanted, e)
				}
				cmp, e := CompareHeatingConfigurations(current.Data, out, current.Reads, desired)
				if e != nil {
					t.Fatal(reducer, gas, e)
				}
				if len(cmp.Differences) > 0 {
					if _, e := PlanHeatingRestore(current, out, desired); e != nil {
						t.Fatal(e)
					}
				}
			}
		}
	}
}

func TestAdvancedHeatingIndexedWriteEvidence(t *testing.T) {
	t.Parallel()
	raw, e := os.ReadFile("../../research/advanced_heating_write_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var proof struct{ Cases [][]json.RawMessage }
	if e = json.Unmarshal(raw, &proof); e != nil || len(proof.Cases) != 160 {
		t.Fatal("native commit evidence", e)
	}
	rows := map[int]bool{}
	for _, c := range proof.Cases {
		var writes [][3]uint16
		if e = json.Unmarshal(c[8], &writes); e != nil {
			t.Fatal(e)
		}
		for _, w := range writes {
			if w[0] != 0x2f1 {
				t.Fatal("unexpected native word descriptor", w)
			}
			data := make([]byte, 2)
			binary.LittleEndian.PutUint16(data, w[2])
			write := protocol.ConfigurationWrite{Record: 241, Row: int(w[1]), Column: -1, Data: data}
			if e := ValidateRestoreWrite(write); e != nil {
				t.Fatal(e)
			}
			body, e := protocol.ConfigurationWriteBody(write)
			if e != nil || !bytes.Equal(body, []byte{0x13, 241, byte(w[1]), byte(w[2]), byte(w[2] >> 8)}) {
				t.Fatal("indexed word frame", e, body)
			}
			rows[int(w[1])] = true
		}
	}
	if len(rows) != 5 {
		t.Fatal("incomplete native write rows", rows)
	}
	for _, row := range []int{2, 5, 10, 12, 255} {
		if e := ValidateRestoreWrite(protocol.ConfigurationWrite{Record: 241, Row: row, Column: -1, Data: []byte{0, 0}}); e == nil {
			t.Fatal("unreviewed heating word accepted", row)
		}
	}
}
