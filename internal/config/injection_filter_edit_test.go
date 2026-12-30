package config

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"strconv"
	"testing"
)

func TestInjectionFilterStagesReviewAndCompleteBackupReturn(t *testing.T) {
	t.Parallel()
	before, source := filterFixture(t)
	desired := InjectionFilterChanges{"cell:0:0": 12.4, "cell:11:11": 51, "time:2": .901, "release:5": 77, "maximum_ms": 12.34}
	target, e := EditInjectionFilter(before.Data, desired)
	if e != nil {
		t.Fatal(e)
	}
	cmp, e := CompareRestoreConfigurations(before.Data, target, before.Reads)
	if e != nil || !cmp.CanRestore {
		t.Fatal(cmp, e)
	}
	labels := map[string]bool{}
	for _, d := range cmp.Differences {
		labels[d.Label] = true
	}
	for _, label := range []string{"Petrol filter · 500 rpm · 0.500 ms", "Petrol filter · 6000 rpm · 2.700 ms", "Petrol filter time heading 3", "Petrol filter release · 3000 rpm", "Petrol filter maximum injection time"} {
		if !labels[label] {
			t.Fatal("missing named review", label)
		}
	}
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	touched := map[uint16]bool{}
	for _, w := range plan.Writes {
		touched[w.Record] = true
		if w.Record != 113 && w.Record != 114 && w.Record != 115 && w.Record != 152 && w.Record != 53 {
			t.Fatal("unrelated write", w)
		}
		source[w.Query], e = w.ApplyToRead(source[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, record := range []uint16{113, 114, 115, 152} {
		if !touched[record] {
			t.Fatal("missing write", record)
		}
	}
	after := restoreReadback(t, source)
	cmp, e = CompareConfigurations(after.Data, target)
	if e != nil || len(cmp.Differences) > 0 {
		t.Fatal("readback mismatch", cmp, e)
	}
	original, updated := documentValues(mustDoc(t, before.Data)), documentValues(mustDoc(t, target))
	allowed := map[string]bool{"Generale.Ufficiale": true}
	for _, f := range filterFields {
		if _, ok := desired[f.ID]; ok {
			allowed[f.Key] = true
		}
	}
	for key, value := range original {
		if !allowed[key] && updated[key] != value {
			t.Fatal("untouched value changed", key)
		}
	}
	back, e := PlanRestore(after, before.Data)
	if e != nil {
		t.Fatal("original not restorable", e)
	}
	for _, w := range back.Writes {
		source[w.Query], e = w.ApplyToRead(source[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	returned := restoreReadback(t, source)
	cmp, e = CompareConfigurations(returned.Data, before.Data)
	if e != nil || len(cmp.Differences) > 0 {
		t.Fatal("backup return mismatch", cmp, e)
	}
}

func TestInjectionFilterNoOpBoundsAndStoredAxisGuards(t *testing.T) {
	t.Parallel()
	before, _ := filterFixture(t)
	settings, e := ReadInjectionFilter(mustDoc(t, before.Data), nil)
	if e != nil {
		t.Fatal(e)
	}
	all := InjectionFilterChanges{}
	for _, f := range filterFields {
		all[f.ID] = filterDisplay(f, settings)
	}
	same, e := EditInjectionFilter(before.Data, all)
	if e != nil || !bytes.Equal(same, before.Data) {
		t.Fatal("raw no-op changed", e)
	}
	for _, bad := range []InjectionFilterChanges{{}, {"unknown": 1}, {"cell:12:0": 1}, {"cell:0:0": -.2}, {"cell:0:0": 51.2}, {"cell:0:0": 1.1}, {"time:0": 3.001}, {"time:0": .7}, {"time:1": .5001}, {"release:0": 1.5}, {"maximum_ms": 0}, {"maximum_ms": 30.02}, {"maximum_ms": .01}, {"cell:0:0": math.NaN()}, {"time:0": math.Inf(1)}} {
		if _, e := EditInjectionFilter(before.Data, bad); e == nil {
			t.Fatal("invalid edit accepted", bad)
		}
	}
	// The request stores the previous heading, despite being numerically greater.
	doc := mustDoc(t, before.Data)
	for i := range doc {
		if doc[i].Name == "Sez0003" {
			for j := range doc[i].Entries {
				entry := &doc[i].Entries[j]
				if entry.Key == "Prt00010" {
					entry.Value = "1000"
				}
				if entry.Key == "Prt00011" {
					entry.Value = "1100"
				}
				if entry.Key == "Prt00012" {
					entry.Value = "1200"
				}
			}
		}
	}
	data, _ := EncodeDocument(doc)
	if _, e := EditInjectionFilter(data, InjectionFilterChanges{"time:1": 1.001}); e == nil {
		t.Fatal("stored axis collision accepted")
	}
	// Explicit unchanged 1.001ms must keep raw1001 rather than truncate to1000.
	for i := range doc {
		if doc[i].Name == "Sez0003" {
			for j := range doc[i].Entries {
				if doc[i].Entries[j].Key == "Prt00010" {
					doc[i].Entries[j].Value = "1001"
				}
			}
		}
	}
	data, _ = EncodeDocument(doc)
	same, e = EditInjectionFilter(data, InjectionFilterChanges{"time:0": 1.001})
	if e != nil || !bytes.Equal(data, same) {
		t.Fatal("axis no-op quantized", e)
	}
	for _, body := range []string{`null`, `{}`, `{"cell:0:0":null}`, `{"time:0":"1"}`} {
		var changes InjectionFilterChanges
		if json.Unmarshal([]byte(body), &changes) == nil {
			t.Fatal("bad JSON accepted", body)
		}
	}
}

func TestInjectionFilterEditorMatchesAllNativeCodecInputs(t *testing.T) {
	t.Parallel()
	data, e := os.ReadFile("../../research/injection_filter_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var proof struct {
		Matrix, Axis, Maximum [][3]float64
		Release               [][2]float64
	}
	if e = json.Unmarshal(data, &proof); e != nil {
		t.Fatal(e)
	}
	for _, family := range []struct {
		kind string
		rows [][3]float64
	}{{"cell", proof.Matrix}, {"time", proof.Axis}, {"maximum", proof.Maximum}} {
		for _, r := range family.rows {
			raw, e := filterRaw(filterField{Kind: family.kind}, r[0])
			if e != nil || raw != int(r[1]) {
				t.Fatal("native codec differs", family.kind, r, raw, e)
			}
		}
	}
	for _, r := range proof.Release {
		raw, e := filterRaw(filterField{Kind: "release"}, r[0])
		if e != nil || raw != int(r[0]) {
			t.Fatal("release", r, e)
		}
	}
}

func TestInjectionFilterMissingEvidenceBlocksWholeRestore(t *testing.T) {
	t.Parallel()
	before, _ := filterFixture(t)
	target, e := EditInjectionFilter(before.Data, InjectionFilterChanges{"cell:0:0": 12, "release:0": 100})
	if e != nil {
		t.Fatal(e)
	}
	for _, record := range []uint16{3, 61, 113, 114, 115, 121, 152} {
		current := Readback{Data: before.Data, Reads: append([]ReadResult{}, before.Reads...)}
		for i := range current.Reads {
			if current.Reads[i].Record == record {
				current.Reads[i].Available = false
			}
		}
		cmp, e := CompareRestoreConfigurations(current.Data, target, current.Reads)
		if e != nil || cmp.CanRestore || cmp.Blocked == 0 {
			t.Fatal("partial restore admitted", record, cmp, e)
		}
		if _, e := PlanRestore(current, target); e == nil {
			t.Fatal("missing evidence planned", strconv.Itoa(int(record)))
		}
	}
}

func TestInjectionFilterReturnsOriginalTimerOutsideWidgetRange(t *testing.T) {
	t.Parallel()
	_, source := filterFixture(t)
	source[Query{152, -1, -1, true}][12] = 255
	source[Query{152, -1, -1, true}][13] = 255
	before := restoreReadback(t, source)
	settings, e := ReadInjectionFilter(mustDoc(t, before.Data), before.Reads)
	if e != nil {
		t.Fatal(e)
	}
	same, e := EditInjectionFilter(before.Data, InjectionFilterChanges{"maximum_ms": settings.MaximumMS})
	if e != nil || !bytes.Equal(same, before.Data) {
		t.Fatal("custom timer no-op changed", e)
	}
	target, e := EditInjectionFilter(before.Data, InjectionFilterChanges{"maximum_ms": 30})
	if e != nil {
		t.Fatal(e)
	}
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	for _, w := range plan.Writes {
		source[w.Query], e = w.ApplyToRead(source[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	after := restoreReadback(t, source)
	back, e := PlanRestore(after, before.Data)
	if e != nil {
		t.Fatal("original custom timer not restorable", e)
	}
	for _, w := range back.Writes {
		source[w.Query], e = w.ApplyToRead(source[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	if source[Query{152, -1, -1, true}][12] != 255 || source[Query{152, -1, -1, true}][13] != 255 {
		t.Fatal("custom timer lost")
	}
}
