package config

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestPressureAxesMatchNativeGrid(t *testing.T) {
	t.Parallel()
	evidence, err := os.ReadFile("../../research/pressure_axes_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var native struct {
		SHA   string `json:"exe_sha256"`
		Cases []struct {
			Axis      []int `json:"axis_mbar"`
			Index     int   `json:"index"`
			Requested int   `json:"requested_mbar"`
			Accepted  bool  `json:"accepted"`
			Stored    int   `json:"stored_mbar"`
			Unchanged bool  `json:"coefficients_unchanged"`
		} `json:"cases"`
	}
	if err = json.Unmarshal(evidence, &native); err != nil {
		t.Fatal(err)
	}
	if native.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(native.Cases) != 1063 {
		t.Fatal("invalid native pressure-axis evidence")
	}
	fixture := pressureFixture(t)
	for _, tc := range native.Cases {
		doc, _ := OpenDocument(fixture.Data)
		for i := range doc {
			for j := range doc[i].Entries {
				e := &doc[i].Entries[j]
				if doc[i].Name == "PressioneDifferenziale" && strings.HasPrefix(e.Key, "RifPressDiff") {
					index, err := strconv.Atoi(strings.TrimPrefix(e.Key, "RifPressDiff"))
					if err != nil {
						t.Fatal(err)
					}
					e.Value = strconv.Itoa(tc.Axis[index])
				}
			}
		}
		data, _ := EncodeDocument(doc)
		target, err := EditPressureAxes(data, []PressureAxisEdit{{tc.Index, tc.Requested}})
		// PradoView also rejects zero and post-truncation neighbour collisions, while
		// preserving unchanged values without re-quantising the native current input.
		same := tc.Requested == tc.Axis[tc.Index]
		expected := same || (tc.Accepted && tc.Stored > 0 && (tc.Index == 0 || tc.Stored > tc.Axis[tc.Index-1]) && (tc.Index == 14 || tc.Stored < tc.Axis[tc.Index+1]))
		if (err == nil) != expected {
			t.Fatalf("case %+v: %v", tc, err)
		}
		if err != nil {
			continue
		}
		if same {
			if !bytes.Equal(data, target) {
				t.Fatal("no-op changed file")
			}
			continue
		}
		after, _ := OpenDocument(target)
		actual := documentValues(after)
		for k, v := range documentValues(doc) {
			if k == "PressioneDifferenziale.RifPressDiff"+strconv.Itoa(tc.Index) {
				v = strconv.Itoa(tc.Stored)
			}
			if k == "Generale.Ufficiale" {
				v = "0"
			}
			if actual[k] != v {
				t.Fatalf("field %s changed: %s != %s", k, actual[k], v)
			}
		}
		if !tc.Unchanged {
			t.Fatal("native coefficient preservation missing")
		}
	}
}

func TestPressureAxisPlansAndCombinedCorrections(t *testing.T) {
	t.Parallel()
	before := pressureFixture(t)
	doc, _ := OpenDocument(before.Data)
	setup, err := ReadPressureSetup(doc, before.Reads)
	if err != nil {
		t.Fatal(err)
	}
	for i := range setup.Axis {
		requested := setup.Axis[i] + 2
		if i < 14 && requested >= setup.Axis[i+1] {
			t.Fatal("fixture needs axis spacing")
		}
		target, err := EditPressureAxes(before.Data, []PressureAxisEdit{{i, requested}})
		if err != nil {
			t.Fatal(i, err)
		}
		plan, err := PlanRestore(before, target)
		if err != nil || len(plan.Writes) != 1 || plan.Writes[0].Record != 123 {
			t.Fatal(i, plan, err)
		}
		after, _ := OpenDocument(target)
		projected, err := ReadPressureSetup(after, nil)
		if err != nil || !reflect.DeepEqual(projected.Corrections, setup.Corrections) {
			t.Fatal("axis edit regenerated corrections", err)
		}
	}
	target, err := EditCorrectionTable(before.Data, "gas_pressure", []CorrectionEdit{{0, -2}}, []PressureAxisEdit{{0, setup.Axis[0] + 2}, {11, setup.Axis[11] + 2}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := PlanRestore(before, target)
	if err != nil || len(plan.Writes) != 2 || plan.Writes[0].Record != 123 || plan.Writes[1].Record != 124 {
		t.Fatal("combined plan", plan, err)
	}
	for _, axes := range [][]PressureAxisEdit{{{-1, 500}}, {{15, 500}}, {{0, 0}}, {{14, 65536}}, {{0, setup.Axis[1]}}, {{14, setup.Axis[13]}}, {{1, setup.Axis[0]}}, {{1, setup.Axis[2]}}, {{1, 600}, {1, 601}}} {
		if _, err := EditPressureAxes(before.Data, axes); err == nil {
			t.Fatal("invalid axis accepted", axes)
		}
	}
	if _, err := EditCorrectionTable(before.Data, "gas_temperature", nil, []PressureAxisEdit{{1, 500}}, nil); err == nil {
		t.Fatal("temperature axis accepted")
	}
}
