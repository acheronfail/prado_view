package config

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"
)

func calibrationMapFixture(t *testing.T) Readback {
	_, source := restoreFixture(t)
	source[Query{52, -1, -1, false}] = []byte{5}
	times := []uint16{781, 977, 1172, 1367, 1758, 2344, 3125, 3906, 4687, 5469, 6250, 7031}
	for _, record := range []uint16{55, 61} {
		data := make([]byte, 24)
		for i := 0; i < 12; i++ {
			value := uint16((i + 1) * 500)
			if record == 55 {
				value = times[i]
			}
			binary.LittleEndian.PutUint16(data[i*2:], value)
		}
		source[Query{record, -1, -1, true}] = data
	}
	for r := 0; r <= 12; r++ {
		data := make([]byte, 12)
		for c := range data {
			data[c] = byte(100 + r*3 + c)
		}
		source[Query{84, r, -1, true}] = data
	}
	return restoreReadback(t, source)
}
func TestCalibrationMapMatchesNativeOrientationAndScale(t *testing.T) {
	t.Parallel()
	before := calibrationMapFixture(t)
	doc, e := OpenDocument(before.Data)
	if e != nil {
		t.Fatal(e)
	}
	grid, e := ReadCalibrationMap(doc, before.Reads)
	if e != nil {
		t.Fatal(e)
	}
	if len(grid.Values) != 12 || len(grid.RPM) != 12 || len(grid.PetrolMS) != 12 || grid.RPM[0] != 500 || grid.RPM[11] != 6000 || grid.PetrolMS[0] != 1.99936 || grid.Values[2][3] != 109 {
		t.Fatal("map orientation/scale mismatch")
	}
}
func TestMapDraftChangesOnlyVisibleSelectedCells(t *testing.T) {
	t.Parallel()
	before := calibrationMapFixture(t)
	target, e := EditCalibrationMap(before.Data, []MapCellEdit{{0, 0, 0}, {11, 11, 255}})
	if e != nil {
		t.Fatal(e)
	}
	a, _ := OpenDocument(before.Data)
	b, _ := OpenDocument(target)
	av, bv := documentValues(a), documentValues(b)
	changes := 0
	for key, value := range av {
		if bv[key] != value {
			changes++
			if key != "MappaCoefficientiK.MappaK0_0" && key != "MappaCoefficientiK.MappaK11_11" {
				t.Fatal("unselected setting changed", key)
			}
		}
	}
	if changes != 2 {
		t.Fatal("wrong change count")
	}
	for c := 0; c < 12; c++ {
		key := fmt.Sprintf("MappaCoefficientiK.MappaK12_%d", c)
		if av[key] != bv[key] {
			t.Fatal("stored padding row was changed")
		}
	}
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	if len(plan.Writes) != 2 || plan.Writes[0].Record != 84 || plan.Writes[0].Row != 0 || plan.Writes[1].Row != 11 {
		t.Fatal("wrong row write plan")
	}
	if len(plan.Writes[0].Data) != 12 || plan.Writes[0].Data[0] != 0 || !bytes.Equal(plan.Writes[0].Data[1:], plan.Writes[0].Before[1:]) {
		t.Fatal("unselected row bytes changed")
	}
}
func TestMapDraftRejectsInvalidCoordinatesValuesAndDuplicates(t *testing.T) {
	t.Parallel()
	before := calibrationMapFixture(t)
	for _, edits := range [][]MapCellEdit{nil, {{12, 0, 120}}, {{0, 12, 120}}, {{-1, 0, 120}}, {{0, 0, -1}}, {{0, 0, 256}}, {{0, 0, 121}, {0, 0, 122}}} {
		if _, e := EditCalibrationMap(before.Data, edits); e == nil {
			t.Fatal("invalid map edit accepted")
		}
	}
	malformed := mutateConfiguration(t, before.Data, "RiferimentiGiriK", "RifGiriK1", "500")
	if _, e := EditCalibrationMap(malformed, []MapCellEdit{{0, 0, 121}}); e == nil {
		t.Fatal("unordered axis accepted")
	}
}
func TestUnavailableMapCannotBePresentedAsLiveDefaults(t *testing.T) {
	t.Parallel()
	before := calibrationMapFixture(t)
	doc, _ := OpenDocument(before.Data)
	reads := append([]ReadResult(nil), before.Reads...)
	for i := range reads {
		if reads[i].Record == 84 && reads[i].Row == 0 {
			reads[i].Available = false
		}
	}
	if _, e := ReadCalibrationMap(doc, reads); e == nil {
		t.Fatal("fallback map was presented as measured")
	}
	if _, e := ReadCalibrationMap(doc, nil); e != nil {
		t.Fatal("saved map should remain available", e)
	}
}
