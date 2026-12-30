package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestPressureCalibrationMatchesEveryNativeInteger(t *testing.T) {
	t.Parallel()
	raw, e := os.ReadFile("../../research/pressure_calibration_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var proof struct {
		SHA      string `json:"exe_sha256"`
		Profiles []struct {
			Tag, Min, Max int
			Stored        []int
		}
		Handler []json.RawMessage
	}
	if e = json.Unmarshal(raw, &proof); e != nil {
		t.Fatal(e)
	}
	if proof.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(proof.Profiles) != 4 || len(proof.Handler) != 48 {
		t.Fatal("incomplete native proof")
	}
	count := 0
	for _, p := range proof.Profiles {
		if len(p.Stored) != p.Max-p.Min+1 {
			t.Fatal("incomplete range")
		}
		for i, want := range p.Stored {
			got, e := pressureCalibrationInteger(p.Min+i, -32768, p.Min, p.Max)
			if e != nil || got != want {
				t.Fatal(p.Tag, p.Min+i, got, want, e)
			}
			count++
		}
	}
	if count != 13004 {
		t.Fatal(count)
	}
}
func TestCustomPressureCalibrationDraftsPreserveSiblingsAndRestore(t *testing.T) {
	t.Parallel()
	before := pressureFixture(t)
	offset, slope, mo, ms := -109, 701, -91, 501
	target, e := EditPressureSensorSettings(before.Data, PressureSensorEdit{Offset: &offset, Slope: &slope, MAPOffset: &mo, MAPSlope: &ms})
	if e != nil {
		t.Fatal(e)
	}
	old, v := documentValues(mustDoc(t, before.Data)), documentValues(mustDoc(t, target))
	wanted := map[string]string{"Generale.OffsetDiff": "-108", "Generale.PendenzaDiff": "701", "Generale.OffsetMapEsterno": "-90", "Generale.PendenzaMapEsterno": "501", "Generale.Ufficiale": "0"}
	for k, n := range v {
		if want, ok := wanted[k]; ok {
			if n != want {
				t.Fatal("native value", k, n, want)
			}
		} else if n != old[k] {
			t.Fatal("unrelated change", k)
		}
	}
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	source := restoreFixtureSource{}
	for _, r := range before.Reads {
		if r.Available {
			source[r.Query] = bytes.Clone(r.Data)
		}
	}
	for _, w := range plan.Writes {
		if w.Query.Record != 120 && w.Query.Record != 53 {
			t.Fatal("unrelated write", w.Query)
		}
		source[w.Query], e = w.ApplyToRead(source[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	after := restoreReadback(t, source)
	cmp, e := CompareRestoreConfigurations(after.Data, target, after.Reads)
	if e != nil || len(cmp.Differences) > 0 {
		t.Fatal(e, cmp)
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
	cmp, e = CompareRestoreConfigurations(restored.Data, before.Data, restored.Reads)
	if e != nil || len(cmp.Differences) > 0 {
		t.Fatal("original backup", e, cmp)
	}
	for _, raw := range []int{-2000, -108, -1, 0, 2000} {
		data := mutateConfiguration(t, before.Data, "Generale", "OffsetDiff", strconv.Itoa(raw))
		same, e := EditPressureSensorSettings(data, PressureSensorEdit{Offset: &raw})
		if e != nil || !bytes.Equal(same, data) {
			t.Fatal("unchanged offset re-quantised", raw, e)
		}
	}
	// A requested negative value that stores the existing raw word is also a no-op.
	data := mutateConfiguration(t, before.Data, "Generale", "OffsetDiff", "-108")
	same, e := EditPressureSensorSettings(data, PressureSensorEdit{Offset: &offset})
	if e != nil || !bytes.Equal(same, data) {
		t.Fatal("stored no-op", e)
	}
	standard := true
	reset, e := EditPressureSensorSettings(target, PressureSensorEdit{MAPStandard: &standard})
	if e != nil {
		t.Fatal(e)
	}
	rv := documentValues(mustDoc(t, reset))
	if rv["Generale.OffsetMapEsterno"] != "100" || rv["Generale.PendenzaMapEsterno"] != "500" || rv["Generale.OffsetDiff"] != "-108" || rv["Generale.Flag1"] != old["Generale.Flag1"] {
		t.Fatal("MAP reset changed unrelated calibration")
	}
	// Invalid or stale/missing positive calibration must never be advertised live.
	reads := append([]ReadResult(nil), before.Reads...)
	for i := range reads {
		if reads[i].Query.Record == 120 {
			reads[i].Data = bytes.Clone(reads[i].Data)
			binary.LittleEndian.PutUint16(reads[i].Data[4:], 999)
		}
	}
	if _, e := ReadPressureSensor(mustDoc(t, before.Data), reads); e == nil {
		t.Fatal("stale calibration accepted")
	}
}
func TestPressureCalibrationRejectsInvalidAndAmbiguousEdits(t *testing.T) {
	t.Parallel()
	data := pressureFixture(t).Data
	zero, minus, large, preset := 0, -1, 3001, 1
	standard := true
	for _, edit := range []PressureSensorEdit{{}, {Preset: &preset, Offset: &zero}, {MAPStandard: &standard, MAPOffset: &zero}, {Slope: &minus}, {Slope: &large}, {MAPSlope: &large}} {
		if _, e := EditPressureSensorSettings(data, edit); e == nil {
			t.Fatal("bad edit accepted", edit)
		}
	}
	for _, n := range []int{-2001, 2001} {
		if _, e := EditPressureSensorSettings(data, PressureSensorEdit{Offset: &n}); e == nil {
			t.Fatal("offset bound", n)
		}
	}
}
