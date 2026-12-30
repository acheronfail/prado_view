package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestMasterDiagnosisMatchesNativeAndPreservesSiblings(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../research/master_diagnosis_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		SHA       string `json:"exe_sha256"`
		Selectors []struct {
			Enabled bool `json:"enabled"`
		} `json:"installed_selectors"`
		Cases []struct {
			Enabled bool    `json:"enabled"`
			First   bool    `json:"selector_0x80000"`
			Second  bool    `json:"selector_0x10000"`
			Flag2   int     `json:"flag2"`
			Masks   []int   `json:"detection_masks"`
			Actions [][]int `json:"actions"`
		} `json:"cases"`
	}
	if err = json.Unmarshal(data, &evidence); err != nil {
		t.Fatal(err)
	}
	if evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(evidence.Cases) != 8 || len(evidence.Selectors) != 3 {
		t.Fatal("native master evidence mismatch")
	}
	for _, s := range evidence.Selectors {
		if s.Enabled {
			t.Fatal("installed legacy product defaults changed")
		}
	}
	for _, c := range evidence.Cases {
		if c.First || c.Second {
			continue
		}
		for selector := uint16(0); selector < 7; selector++ {
			for gas := uint16(0); gas < 3; gas++ {
				_, source := sensorLiveFixture(t, selector|gas<<5)
				if c.Enabled {
					source[Query{3, -1, -1, true}] = []byte{128, 36, 129, 0}
				}
				source[Query{28, -1, -1, true}] = []byte{0xa0, 0xa1, 0xa2, 0xa3, 0xa4}
				for row := 0; row < 3; row++ {
					source[Query{31, row, -1, true}] = []byte{byte((row*5)*7 + 3), byte((row*5+1)*7 + 3), byte((row*5+2)*7 + 3), byte((row*5+3)*7 + 3), byte((row*5+4)*7 + 3)}
				}
				before := restoreReadback(t, source)
				doc, _ := OpenDocument(before.Data)
				target, err := EditDiagnosticSettings(before.Data, DiagnosticEdit{Enabled: &c.Enabled})
				if err != nil {
					t.Fatal(err)
				}
				afterDoc, _ := OpenDocument(target)
				v, old := documentValues(afterDoc), documentValues(doc)
				if v["Generale.Flag2"] != strconv.Itoa(c.Flag2) {
					t.Fatal("master bit differs from native")
				}
				for i, n := range c.Masks {
					if v[fmt.Sprintf("Diagnosi.Abilitazione%d", i)] != strconv.Itoa(n) {
						t.Fatal("native detection mask mismatch")
					}
				}
				for row := 0; row < 3; row++ {
					for col := 0; col < 5; col++ {
						if v[fmt.Sprintf("Diagnosi.Azione%d_%d", row, col)] != strconv.Itoa(c.Actions[row][col]) {
							t.Fatal("native response mask mismatch", row, col)
						}
					}
				}
				for k, want := range old {
					if k != "Generale.Flag2" && k != "Generale.Ufficiale" && !strings.HasPrefix(k, "Diagnosi.Abilitazione") && !strings.HasPrefix(k, "Diagnosi.Azione") && v[k] != want {
						t.Fatal("unrelated value changed", k)
					}
				}
				plan, err := PlanRestore(before, target)
				if err != nil {
					t.Fatal("master plan rejected", err)
				}
				for _, w := range plan.Writes {
					if w.Record != 3 && w.Record != 28 && w.Record != 31 && w.Record != 53 {
						t.Fatal("unexpected write", w.Record)
					}
					source[w.Query], err = w.ApplyToRead(source[w.Query])
					if err != nil {
						t.Fatal(err)
					}
				}
				after := restoreReadback(t, source)
				cmp, err := CompareRestoreConfigurations(after.Data, target, after.Reads)
				if err != nil || len(cmp.Differences) != 0 {
					t.Fatal("master full readback differs", err)
				}
				same, err := EditDiagnosticSettings(after.Data, DiagnosticEdit{Enabled: &c.Enabled})
				if err != nil || !bytes.Equal(same, after.Data) {
					t.Fatal("no-op reset existing masks", err)
				}
			}
		}
	}
}
func TestDiagnosisDisabledCompleteReadsAndEditors(t *testing.T) {
	t.Parallel()
	mapBase := calibrationMapFixture(t)
	pressureBase := pressureFixture(t)
	for reducer := uint16(0); reducer < 7; reducer++ {
		for gas := uint16(0); gas < 3; gas++ {
			_, source := sensorLiveFixture(t, reducer|gas<<5)
			for _, r := range mapBase.Reads {
				if r.Record == 55 || r.Record == 61 || r.Record == 84 {
					source[r.Query] = append([]byte(nil), r.Data...)
				}
			}
			for _, r := range pressureBase.Reads {
				if r.Record == 123 || r.Record == 124 {
					source[r.Query] = append([]byte(nil), r.Data...)
				}
			}
			source[Query{20, -1, -1, false}] = []byte{193}
			source[Query{52, -1, -1, false}] = []byte{5}
			before := restoreReadback(t, source)
			source[Query{3, -1, -1, true}] = []byte{128, 36, 129, 0}
			disabled := restoreReadback(t, source)
			a, _ := OpenDocument(before.Data)
			b, _ := OpenDocument(disabled.Data)
			av, bv := documentValues(a), documentValues(b)
			for k, v := range av {
				if k != "Generale.Flag2" && bv[k] != v {
					t.Fatal("disabled profile changed complete component value", k)
				}
			}
			if _, err := ReadPressureSetup(b, disabled.Reads); err != nil {
				t.Fatal(err)
			}
			if _, err := ReadSensorSetup(b, disabled.Reads); err != nil {
				t.Fatal(err)
			}
			if _, err := ReadEngineSetup(b, disabled.Reads); err != nil {
				t.Fatal(err)
			}
			grid, err := ReadCalibrationMap(b, disabled.Reads)
			if err != nil || !grid.Editable {
				t.Fatal("disabled map unavailable", err)
			}
			if _, err := ReadChangeoverSetup(b, disabled.Reads); err != nil {
				t.Fatal(err)
			}
			if len(ReadCorrectionCurves(b, disabled.Reads)) != len(ReadCorrectionCurves(a, before.Reads)) {
				t.Fatal("correction editor lost")
			}
		}
	}
	// The partial-petrol states and independent768-context gas criterion audit
	// preserve the same schema; each changed mode still needs its own restore proof.
	known := map[uint64]bool{1: true, 9: true, 129: true, 137: true, 257: true, 265: true, 385: true, 393: true, 8193: true, 8201: true, 8321: true, 8329: true, 8449: true, 8457: true, 8577: true, 8585: true}
	for n := range known {
		known[n|2] = true
	}
	for n := uint64(0); n < 65536; n++ {
		if ordinaryFlag2(n) != known[n] {
			t.Fatal("profile gate differs from recovered diagnosis/petrol states", n)
		}
	}
}
func TestMasterDiagnosisAvailabilityAndMaskFreshness(t *testing.T) {
	t.Parallel()
	before, _ := diagnosticFixture(t, 0, 0)
	doc, _ := OpenDocument(before.Data)
	for _, q := range []Query{{28, -1, -1, true}, {31, 0, -1, true}, {31, 1, -1, true}, {31, 2, -1, true}} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Query == q {
				reads[i].Data = append([]byte(nil), reads[i].Data...)
				reads[i].Data[0] ^= 1
			}
		}
		if _, err := ReadDiagnosticSetup(doc, reads); err == nil {
			t.Fatal("stale detection/response masks accepted", q)
		}
		for i := range reads {
			if reads[i].Query == q {
				reads[i].Available = false
			}
		}
		off := false
		target, err := EditDiagnosticSettings(before.Data, DiagnosticEdit{Enabled: &off})
		if err != nil {
			t.Fatal(err)
		}
		cmp, err := CompareRestoreConfigurations(before.Data, target, reads)
		if err != nil {
			t.Fatal(err)
		}
		if cmp.CanRestore {
			t.Fatal("master change allowed without complete mask evidence", q)
		}

	}
}
