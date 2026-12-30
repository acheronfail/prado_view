package config

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/acheronfail/prado_view/internal/temperature"
)

func sensorLiveFixture(t *testing.T, selector uint16) (Readback, restoreFixtureSource) {
	t.Helper()
	_, source := restoreFixture(t)
	source[Query{134, -1, -1, false}] = []byte{byte(selector), 0}
	for _, record := range []uint16{15, 117} {
		source[Query{record, -1, -1, false}] = []byte{113}
	}
	for _, record := range []uint16{195, 144} {
		source[Query{record, -1, -1, false}] = []byte{50}
	}
	source[Query{102, -1, -1, false}] = []byte{247}
	source[Query{81, -1, -1, true}] = []byte{247, 12, 195, 155}
	for _, record := range []uint16{42, 92} {
		source[Query{record, -1, -1, true}] = []byte{0, 38, 50, 67, 88, 100, 113, 127, 141, 255}
	}
	source[Query{47, -1, -1, true}] = []byte{231, 224, 215, 206, 195, 182, 169, 155, 141}
	source[Query{104, -1, -1, true}] = []byte{182, 155}
	source[Query{158, -1, -1, true}] = []byte{250, 251, 252, 253, 254, 255, 0, 1, 2, 3, 4, 5}
	profile, e := temperature.SensorSelection(selector)
	if e != nil {
		t.Fatal(e)
	}
	raw, e := componentTemperatureCurves[profile.Reducer.Curve].EncodeCelsius(20)
	if e != nil {
		t.Fatal(e)
	}
	source[preInjectionTemperatureQuery] = []byte{raw, 0}
	source[Query{53, -1, -1, true}][0] = 128
	return restoreReadback(t, source), source
}

func TestSensorRestorePlansAll210TransitionsWithCanonicalBankVerification(t *testing.T) {
	t.Parallel()
	for reducer := uint16(0); reducer < 7; reducer++ {
		for gas := uint16(0); gas < 3; gas++ {
			old := reducer | gas<<5
			before, source := sensorLiveFixture(t, old)
			for _, kind := range []string{"reducer", "gas"} {
				count := byte(7)
				if kind == "gas" {
					count = 3
				}
				for code := byte(0); code < count; code++ {
					t.Run(fmt.Sprintf("%d_%s_%d", old, kind, code), func(t *testing.T) {
						target, e := EditSensorSetup(before.Data, kind, code)
						if e != nil {
							t.Fatal(e)
						}
						same := kind == "reducer" && uint16(code) == reducer || kind == "gas" && uint16(code) == gas
						if same {
							if !bytes.Equal(before.Data, target) {
								t.Fatal("no-op draft changed")
							}
							if _, e := PlanRestore(before, target); e == nil {
								t.Fatal("no-op generated writes")
							}
							return
						}
						plan, e := PlanRestore(before, target)
						if e != nil {
							t.Fatal(e)
						}
						simulated := restoreFixtureSource{}
						for q, v := range source {
							simulated[q] = v
						}
						sensorIndex, bankIndex, componentIndex := -1, -1, -1
						for i, w := range plan.Writes {
							switch w.Record {
							case 134:
								sensorIndex = i
							case 158:
								if bankIndex >= 0 || !w.Vector || w.Row != -1 || len(w.Data) != 12 || !bytes.Equal(w.Data, source[w.Query]) {
									t.Fatal("legacy axis or altered bank trims", w)
								}
								bankIndex = i
							case 241:
								componentIndex = i
							}
							simulated[w.Query], e = w.ApplyToRead(simulated[w.Query])
							if e != nil {
								t.Fatal(e)
							}
						}
						if sensorIndex < 0 || bankIndex <= sensorIndex {
							t.Fatal("missing ordered canonical bank reassertion")
						}
						if kind == "gas" && componentIndex >= 0 {
							t.Fatal("gas sensor change quantized unrelated pre-injection raw value")
						}
						if componentIndex >= 0 && componentIndex < len(plan.Writes)-2 {
							t.Fatal("component not in final component phase")
						}
						after := restoreReadback(t, simulated)
						cmp, e := CompareRestoreConfigurations(after.Data, target, after.Reads)
						if e != nil {
							t.Fatal(e)
						}
						for _, d := range cmp.Differences {
							if !d.Unavailable {
								t.Fatal("complete sensor migration readback differs", d)
							}
						}
					})
				}
			}
		}
	}
}

func TestSensorRestoreReviewsHiddenRawDependencyAndRequiresCompleteEvidence(t *testing.T) {
	t.Parallel()
	before, _ := sensorLiveFixture(t, 0)
	target, e := EditSensorSetup(before.Data, "reducer", 2)
	if e != nil {
		t.Fatal(e)
	}
	cmp, e := CompareRestoreConfigurations(before.Data, target, before.Reads)
	if e != nil || !cmp.CanRestore {
		t.Fatal(cmp, e)
	}
	hidden := false
	for _, d := range cmp.Differences {
		if d.Section+"."+d.Key == preInjectionTemperatureKey && d.Detail != "" && d.Before == d.After && d.Dependent {
			hidden = true
		}
	}
	if !hidden {
		t.Fatal("unchanged engineering text hid the required raw component write")
	}
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for _, w := range plan.Writes {
		if w.Record == 241 {
			found = true
			if !bytes.Equal(w.Before, []byte{141, 0}) || !bytes.Equal(w.Data, []byte{88, 0}) {
				t.Fatal("wrong hidden raw dependency", w)
			}
		}
	}
	if !found {
		t.Fatal("component dependency omitted")
	}
	_, quantizationSource := sensorLiveFixture(t, 0)
	quantizationSource[Query{81, -1, -1, true}][2] = 247
	quantizationBefore := restoreReadback(t, quantizationSource)
	quantized, e := EditSensorSetup(quantizationBefore.Data, "reducer", 1)
	if e != nil {
		t.Fatal(e)
	}
	quantizationReview, e := CompareRestoreConfigurations(quantizationBefore.Data, quantized, quantizationBefore.Reads)
	if e != nil {
		t.Fatal(e)
	}
	quantizationVisible := false
	for _, d := range quantizationReview.Differences {
		if d.Section == "Diagnosi" && d.Key == "TempDiagnosi2" {
			quantizationVisible = d.Before == "-40 °C" && d.After == "-38 °C" && !d.Dependent
			if !quantizationVisible {
				t.Logf("quantization row: %+v", d)
			}
		}
	}
	if !quantizationVisible {
		t.Fatal("actual temperature change collapsed as a preserved dependency")
	}
	for _, kind := range []string{"selector-byte", "bank-short", "bank-unavailable", "component-missing", "component-short", "extended-axis"} {
		changed := Readback{Data: before.Data, Reads: append([]ReadResult(nil), before.Reads...)}
		for i := range changed.Reads {
			r := &changed.Reads[i]
			if r.Query == (Query{134, -1, -1, false}) && kind == "selector-byte" {
				r.Data = []byte{0}
			}
			if r.Query == (Query{158, -1, -1, true}) {
				if kind == "bank-short" {
					r.Data = make([]byte, 9)
				}
				if kind == "bank-unavailable" {
					r.Available = false
				}
			}
			if r.Query == preInjectionTemperatureQuery {
				if kind == "component-short" {
					r.Data = []byte{141}
				}
				if kind == "component-missing" {
					r.Query.Row = 99
				}
			}
			if r.Query == (Query{261, -1, -1, true}) && kind == "extended-axis" {
				r.Available = true
				r.Data = make([]byte, 6)
			}
		}
		if _, e := PlanRestore(changed, target); e == nil {
			t.Fatal("incomplete sensor evidence accepted", kind)
		}
	}
}
