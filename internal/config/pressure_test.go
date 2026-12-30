package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func pressureFixture(t *testing.T) Readback {
	t.Helper()
	_, source := restoreFixture(t)
	for record, values := range map[uint16][]int{123: {500, 550, 590, 630, 670, 710, 750, 790, 830, 870, 910, 950, 1000, 1050, 1100}, 124: {3420, 2970, 2640, 2310, 1980, 1680, 1380, 1080, 810, 510, 240, 0, -300, -630, -930}} {
		data := make([]byte, 30)
		for i, v := range values {
			binary.LittleEndian.PutUint16(data[2*i:], uint16(v))
		}
		source[Query{record, -1, -1, true}] = data
	}
	return restoreReadback(t, source)
}
func TestPressureCurveMatchesIsolatedNativeExecution(t *testing.T) {
	t.Parallel()
	data, e := os.ReadFile("../../research/pressure_settings_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var fixture struct {
		SHA   string `json:"exe_sha256"`
		Cases []struct {
			Low         float64 `json:"low_bar"`
			Working     float64 `json:"working_bar"`
			Axis        []int   `json:"axis_mbar"`
			Corrections []int   `json:"corrections_raw"`
		}
	}
	if e = json.Unmarshal(data, &fixture); e != nil {
		t.Fatal(e)
	}
	if fixture.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(fixture.Cases) != 18 {
		t.Fatal("native evidence mismatch")
	}
	for _, c := range fixture.Cases {
		axis, corrections := nativePressureCurve(int(c.Low*1000+.5), int(c.Working*1000+.5))
		if !reflect.DeepEqual(axis, c.Axis) || !reflect.DeepEqual(corrections, c.Corrections) {
			t.Fatalf("native mismatch low=%g nominal=%g\naxis %v != %v\ncorrections %v != %v", c.Low, c.Working, axis, c.Axis, corrections, c.Corrections)
		}
	}
}
func TestPressureDraftPreservesOtherSettingsAndPlansBothVectors(t *testing.T) {
	t.Parallel()
	before := pressureFixture(t)
	doc, _ := OpenDocument(before.Data)
	s, e := ReadPressureSetup(doc, before.Reads)
	if e != nil {
		t.Fatal(e)
	}
	if s.Low != 500 || s.Working != 950 {
		t.Fatal(s)
	}
	unchanged, e := EditPressureSetup(before.Data, 500)
	if e != nil || !bytes.Equal(unchanged, before.Data) {
		t.Fatal("no-op reset custom curve", e)
	}
	target, e := EditPressureSetup(before.Data, 600)
	if e != nil {
		t.Fatal(e)
	}
	after, _ := OpenDocument(target)
	a := documentValues(after)
	for key, value := range documentValues(doc) {
		if !strings.HasPrefix(key, "PressioneDifferenziale.") && key != "Generale.Ufficiale" && a[key] != value {
			t.Fatal("unrelated field changed", key)
		}
	}
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	seen := map[uint16]bool{}
	for _, w := range plan.Writes {
		if w.Record != 123 && w.Record != 124 {
			t.Fatal("unexpected write", w.Record)
		}
		seen[w.Record] = true
	}
	if !seen[123] || !seen[124] {
		t.Fatal("missing curve dependency", seen)
	}
	for _, low := range []int{-1, 399, 401, 955, 2005} {
		if _, e := EditPressureSetup(before.Data, low); e == nil {
			t.Fatal("invalid threshold accepted", low)
		}
	}
	// Availability must be based on actual returned vectors, not file defaults.
	for _, record := range []uint16{3, 123, 124} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Record == record {
				reads[i].Available = false
			}
		}
		if _, e := ReadPressureSetup(doc, reads); e == nil {
			t.Fatal("unavailable record accepted", record)
		}
	}
	for _, change := range [][3]string{{"Generale", "Flag1", "9360"}, {"PressioneDifferenziale", "CoeffPressDiffByte", "1"}, {"PressioneDifferenziale", "RifPressDiff4", "500"}} {
		invalid, _ := OpenDocument(before.Data)
		for i := range invalid {
			for j := range invalid[i].Entries {
				if invalid[i].Name == change[0] && invalid[i].Entries[j].Key == change[1] {
					invalid[i].Entries[j].Value = change[2]
				}
			}
		}
		data, _ := EncodeDocument(invalid)
		if _, e := EditPressureSetup(data, 600); e == nil {
			t.Fatal("invalid profile/axis accepted", change)
		}
	}
}

func TestWorkingPressureMatchesNativeGridEvidence(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../research/working_pressure_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		SHA   string `json:"exe_sha256"`
		Cases []struct {
			Axis      []int `json:"axis_mbar"`
			Requested int   `json:"requested_mbar"`
			Accepted  bool  `json:"accepted"`
			Stored    int   `json:"stored_mbar"`
			Preserved bool  `json:"coefficients_unchanged"`
		} `json:"cases"`
	}
	if err = json.Unmarshal(data, &evidence); err != nil {
		t.Fatal(err)
	}
	if evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(evidence.Cases) != 941 {
		t.Fatal("native evidence mismatch")
	}
	base := pressureFixture(t)
	for _, c := range evidence.Cases {
		doc, _ := OpenDocument(base.Data)
		for i := range doc {
			for j := range doc[i].Entries {
				entry := &doc[i].Entries[j]
				for k, v := range c.Axis {
					if doc[i].Name == "PressioneDifferenziale" && entry.Key == fmt.Sprintf("RifPressDiff%d", k) {
						entry.Value = strconv.Itoa(v)
					}
				}
			}
		}
		source, err := EncodeDocument(doc)
		if err != nil {
			t.Fatal(err)
		}
		before := documentValues(doc)
		target, err := EditPressureSettings(source, PressureEdit{Working: &c.Requested})
		// Preserve unchanged raw values; reject native truncations that collapse neighbours.
		expected := c.Accepted && c.Stored > c.Axis[10] && c.Stored < c.Axis[12]
		if c.Requested == c.Axis[11] {
			expected = true
		}
		if (err == nil) != expected {
			t.Fatalf("request %d axis %v: accepted=%v expected=%v (%v)", c.Requested, c.Axis, err == nil, expected, err)
		}
		if !expected {
			continue
		}
		if !c.Preserved {
			t.Fatal("native changed coefficients")
		}
		afterDoc, _ := OpenDocument(target)
		after := documentValues(afterDoc)
		stored := c.Stored
		if c.Requested == c.Axis[11] {
			stored = c.Axis[11]
		}
		if after["PressioneDifferenziale.RifPressDiff11"] != strconv.Itoa(stored) {
			t.Fatalf("request %d stored wrong", c.Requested)
		}
		for k, v := range before {
			if k != "PressioneDifferenziale.RifPressDiff11" && k != "Generale.Ufficiale" && after[k] != v {
				t.Fatal("unrelated field changed", k)
			}
		}
		if stored == c.Axis[11] && !bytes.Equal(source, target) {
			t.Fatal("no-op changed bytes")
		}
	}
}

func TestWorkingPressurePlanCombinedEditAndStaleEvidence(t *testing.T) {
	t.Parallel()
	before := pressureFixture(t)
	working, low := 970, 505
	target, err := EditPressureSettings(before.Data, PressureEdit{Working: &working})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := PlanRestore(before, target)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Writes) != 1 || plan.Writes[0].Record != 123 {
		t.Fatalf("working-only writes: %v", plan.Writes)
	}
	combined, err := EditPressureSettings(before.Data, PressureEdit{Working: &working, Low: &low})
	if err != nil {
		t.Fatal(err)
	}
	doc, _ := OpenDocument(combined)
	s, err := ReadPressureSetup(doc, nil)
	if err != nil {
		t.Fatal(err)
	}
	axis, coeff := nativePressureCurve(low, working)
	if !reflect.DeepEqual(s.Axis, axis) || !reflect.DeepEqual(s.Corrections, coeff) {
		t.Fatal("combined edit order differs from native")
	}
	original, _ := OpenDocument(before.Data)
	for _, record := range []uint16{3, 123, 124} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Record == record {
				reads[i].Data = append([]byte(nil), reads[i].Data...)
				reads[i].Data[0] ^= 1
			}
		}
		if _, err := ReadPressureSetup(original, reads); err == nil {
			t.Fatal("stale evidence accepted", record)
		}
	}
	if _, err := EditPressureSettings(before.Data, PressureEdit{}); err == nil {
		t.Fatal("empty edit accepted")
	}
}
