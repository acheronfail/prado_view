package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strconv"
	"testing"
)

func railPressureFixture(t *testing.T) (Readback, restoreFixtureSource) {
	t.Helper()
	before := calibrationMapFixture(t)
	source := restoreFixtureSource{}
	for _, r := range before.Reads {
		if r.Available {
			source[r.Query] = bytes.Clone(r.Data)
		}
	}
	source[Query{3, -1, -1, true}] = []byte{128, 4, 137, 0}
	source[Query{120, -1, -1, true}] = []byte{100, 0, 244, 1, 100, 0, 244, 1, 35, 0, 58, 3}
	data := make([]byte, 24)
	for i := 0; i < 12; i++ {
		binary.LittleEndian.PutUint16(data[2*i:], uint16(400+i*30))
	}
	source[Query{189, -1, -1, true}] = data
	return restoreReadback(t, source), source
}
func TestRailPressureNativeScaleAndTimingHeadings(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../research/rail_pressure_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var native struct {
		SHA      string `json:"exe_sha256"`
		Record   uint16
		Cases    [][5]int
		Headings [][3]float64
	}
	if err = json.Unmarshal(data, &native); err != nil {
		t.Fatal(err)
	}
	if native.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || native.Record != 189 || len(native.Cases) != 13137 || len(native.Headings) != 12 {
		t.Fatal("invalid native rail-pressure evidence")
	}
	for _, sample := range native.Cases {
		raw, err := correctionStoredValue("rail_pressure", float64(sample[3])/1000)
		if sample[3] < 0 || sample[3] > 12000 {
			if err == nil {
				t.Fatal("out-of-range threshold accepted")
			}
			continue
		}
		if err != nil || raw != sample[4] {
			t.Fatal("native rail-pressure truncation differs", sample, raw, err)
		}
	}
	for _, heading := range native.Headings {
		x := heading[1] * 2560 / 1e6
		if math.Abs(x-heading[2]) > 1e-12 {
			t.Fatal("native petrol timing scale differs", heading, x)
		}
	}
}
func TestRailPressureDraftPlanReadbackAndNoOp(t *testing.T) {
	t.Parallel()
	before, source := railPressureFixture(t)
	doc, _ := OpenDocument(before.Data)
	curve, err := readRailPressure(doc, before.Reads)
	if err != nil || curve.Unit != "ms" || curve.ValueUnit != "bar" || len(curve.Points) != 12 {
		t.Fatal("rail pressure units/points", curve, err)
	}
	for _, index := range []int{0, 4, 11} {
		for _, value := range []float64{0, 1.001, 12} {
			target, err := EditCorrections(before.Data, "rail_pressure", []CorrectionEdit{{index, value}})
			if err != nil {
				t.Fatal(err)
			}
			candidate, _ := OpenDocument(target)
			values := documentValues(candidate)
			raw, _ := correctionStoredValue("rail_pressure", value)
			if values["Accensione-Cambio.Prt0019"+strconv.Itoa(index)] != strconv.Itoa(raw) {
				t.Fatal("wrong threshold field")
			}
			for k, v := range documentValues(doc) {
				if k != "Accensione-Cambio.Prt0019"+strconv.Itoa(index) && k != "Generale.Ufficiale" && values[k] != v {
					t.Fatal("unselected rail setting changed", k)
				}
			}
			plan, err := PlanRestore(before, target)
			if err != nil || len(plan.Writes) != 1 || plan.Writes[0].Record != 189 {
				t.Fatal("rail threshold plan", plan, err)
			}
			simulated := restoreFixtureSource{}
			for q, v := range source {
				simulated[q] = v
			}
			w := plan.Writes[0]
			simulated[w.Query], err = w.ApplyToRead(simulated[w.Query])
			if err != nil {
				t.Fatal(err)
			}
			after := restoreReadback(t, simulated)
			comparison, err := CompareRestoreConfigurations(after.Data, target, after.Reads)
			if err != nil || len(comparison.Differences) != 0 {
				t.Fatal("threshold readback", err)
			}
		}
	}
	// Existing1001 millibar must survive an unchanged1.001-bar input even though
	// the native inverse conversion would otherwise truncate it to1000.
	binary.LittleEndian.PutUint16(source[Query{189, -1, -1, true}][0:], 1001)
	custom := restoreReadback(t, source)
	same, err := EditCorrections(custom.Data, "rail_pressure", []CorrectionEdit{{0, 1.001}})
	if err != nil || !bytes.Equal(same, custom.Data) {
		t.Fatal("no-op re-quantised existing threshold", err)
	}
	for _, edits := range [][]CorrectionEdit{{{0, -.001}}, {{0, 12.001}}, {{12, 1}}, {{0, 1}, {0, 2}}, {{0, math.NaN()}}} {
		if _, err := EditCorrections(before.Data, "rail_pressure", edits); err == nil {
			t.Fatal("invalid threshold edit accepted", edits)
		}
	}
}
func TestRailPressureAvailabilityModeAndStaleEvidence(t *testing.T) {
	t.Parallel()
	before, source := railPressureFixture(t)
	doc, _ := OpenDocument(before.Data)
	for _, record := range []uint16{3, 120, 121, 55, 189} {
		for _, mutation := range []string{"missing", "short", "changed"} {
			reads := append([]ReadResult(nil), before.Reads...)
			for i := range reads {
				if reads[i].Record == record {
					reads[i].Data = bytes.Clone(reads[i].Data)
					switch mutation {
					case "missing":
						reads[i].Available = false
					case "short":
						reads[i].Data = reads[i].Data[:len(reads[i].Data)-1]
					case "changed":
						reads[i].Data[0] ^= 1
					}
				}
			}
			if _, err := readRailPressure(doc, reads); err == nil {
				t.Fatal("stale rail table accepted", record, mutation)
			}
		}
	}
	source[Query{3, -1, -1, true}] = []byte{128, 36, 137, 0}
	fitted := restoreReadback(t, source)
	fittedDoc, _ := OpenDocument(fitted.Data)
	if _, err := readRailPressure(fittedDoc, fitted.Reads); err == nil {
		t.Fatal("rail threshold editor exposed with MAP fitted")
	}
	// Table visibility must not alter the established map or pressure settings.
	if !reflect.DeepEqual(documentValues(doc)["RiferimentiTempiK.RifTempiK0"], documentValues(fittedDoc)["RiferimentiTempiK.RifTempiK0"]) {
		t.Fatal("mode changed petrol timing heading")
	}
}
