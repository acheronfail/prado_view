package config

import (
	"bytes"
	"encoding/json"
	"math"
	"testing"
)

func monofuelFixture(t *testing.T, enabled bool) (Readback, restoreFixtureSource) {
	t.Helper()
	_, source := changeoverSetupFixture(t, 0)
	if enabled {
		source[Query{3, -1, -1, true}][1] |= 1
	}
	source[Query{110, -1, -1, false}] = []byte{25}
	source[Query{104, -1, -1, true}] = []byte{141, 88}
	source[Query{105, -1, -1, true}] = []byte{4, 0, 8, 0, 148, 4, 80, 18}
	source[Query{48, -1, -1, false}] = []byte{196, 9}
	source[Query{98, -1, -1, false}] = []byte{161, 7}
	source[Query{108, -1, -1, false}] = []byte{4}
	return restoreReadback(t, source), source
}

func TestMonofuelModePreservesInactiveValuesAndReturnsToOrdinaryModes(t *testing.T) {
	t.Parallel()
	for _, speed := range []uint16{0, 1600, 1601} {
		before, source := monofuelFixture(t, false)
		source[Query{16, -1, -1, false}] = []byte{byte(speed), byte(speed >> 8)}
		before = restoreReadback(t, source)
		on := true
		target, e := EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: speed, Delay: 30, Monofuel: &on})
		if e != nil {
			t.Fatal(e)
		}
		plan, e := PlanRestore(before, target)
		if e != nil {
			t.Fatal(e)
		}
		for _, w := range plan.Writes {
			if w.Record != 3 && w.Record != 53 {
				t.Fatal("mode entry changed inactive settings", w)
			}
			source[w.Query], e = w.ApplyToRead(source[w.Query])
			if e != nil {
				t.Fatal(e)
			}
		}
		doc, _ := OpenDocument(target)
		settings, e := ReadMonofuelSetup(doc, nil)
		if e != nil || !settings.Enabled || !settings.CanEdit {
			t.Fatal(settings, e)
		}
		after := restoreReadback(t, source)
		for _, ordinary := range []uint16{0, 1600, 1601} {
			off := false
			back, e := EditChangeoverSetup(after.Data, ChangeoverEdit{Speed: ordinary, Delay: 30, Monofuel: &off})
			if e != nil {
				t.Fatal(e)
			}
			if _, e = PlanRestore(after, back); e != nil {
				t.Fatal("ordinary departure", ordinary, e)
			}
			bd, _ := OpenDocument(back)
			if monofuelMode(documentValues(bd)) {
				t.Fatal("mode was not cleared")
			}
		}
	}
}

func TestMonofuelCompoundParametersReviewAndExactReadback(t *testing.T) {
	t.Parallel()
	before, source := monofuelFixture(t, false)
	on := true
	params := MonofuelChanges{"priming_seconds": 1.2, "minimum_temperature": 0, "maximum_temperature": 80, "minimum_injections": 7, "maximum_injections": 12, "minimum_injection_ms": 4.25, "maximum_injection_ms": 15.5, "filter_rpm": 2800, "filter_time_ms": 6.25, "filter_seconds": 6}
	target, e := EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: 1600, Delay: 30, Monofuel: &on, MonofuelParameters: params})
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
	for _, f := range monofuelFields {
		if !labels[f.Label] {
			t.Fatal("missing named review", f.Label)
		}
	}
	if !labels["Monofuel starting"] {
		t.Fatal("missing mode review")
	}
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	oldFlags := bytes.Clone(source[Query{3, -1, -1, true}])
	for _, w := range plan.Writes {
		if w.Record == 78 || w.Record == 16 {
			t.Fatal("unexpected counter/speed write", w)
		}
		source[w.Query], e = w.ApplyToRead(source[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	flags := source[Query{3, -1, -1, true}]
	oldFlags[1] |= 1
	if !bytes.Equal(flags, oldFlags) {
		t.Fatal("unrelated flag changed")
	}
	after := restoreReadback(t, source)
	cmp, e = CompareRestoreConfigurations(after.Data, target, after.Reads)
	if e != nil || len(cmp.Differences) != 0 {
		t.Fatal("readback differs", cmp, e)
	}
	if _, e = PlanRestore(after, before.Data); e != nil {
		t.Fatal("original backup return", e)
	}
	// A one-word edit keeps all three vector siblings exact.
	one, e := EditChangeoverSetup(after.Data, ChangeoverEdit{Speed: 1600, Delay: 30, MonofuelParameters: MonofuelChanges{"minimum_injections": 19}})
	if e != nil {
		t.Fatal(e)
	}
	plan, e = PlanRestore(after, one)
	if e != nil {
		t.Fatal(e)
	}
	for _, w := range plan.Writes {
		if w.Record == 105 && !bytes.Equal(w.Data[2:], source[w.Query][2:]) {
			t.Fatal("vector siblings changed")
		}
	}
}

func TestMonofuelNoOpBoundsAndStrictJSON(t *testing.T) {
	t.Parallel()
	before, _ := monofuelFixture(t, true)
	doc, _ := OpenDocument(before.Data)
	settings, e := ReadMonofuelSetup(doc, before.Reads)
	if e != nil || !settings.CanEdit {
		t.Fatal(e)
	}
	same, e := EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: 1600, Delay: 30, MonofuelParameters: MonofuelChanges(settings.Values)})
	if e != nil || !bytes.Equal(same, before.Data) {
		t.Fatal("display values re-encoded raw data", e)
	}
	for _, params := range []MonofuelChanges{{"unknown": 1}, {"priming_seconds": .01}, {"priming_seconds": 4.82}, {"minimum_temperature": -41}, {"minimum_injection_ms": math.NaN()}, {"filter_seconds": 11}, {"filter_rpm": 8001}} {
		if _, e = EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: 1600, Delay: 30, MonofuelParameters: params}); e == nil {
			t.Fatal("invalid parameter accepted", params)
		}
	}
	for _, raw := range []string{`{"monofuel_parameters":null}`, `{"monofuel_parameters":{"filter_rpm":null}}`, `{"monofuel_parameters":{"filter_rpm":"800"}}`} {
		var edit ChangeoverEdit
		if json.Unmarshal([]byte(raw), &edit) == nil {
			t.Fatal("invalid JSON accepted", raw)
		}
	}
	off := false
	if _, e = EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: 1600, Delay: 30, Monofuel: &off, MonofuelParameters: MonofuelChanges{"filter_rpm": 2800}}); e == nil {
		t.Fatal("inactive parameter edit accepted")
	}
	if _, e = EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: 1650, Delay: 30}); e == nil {
		t.Fatal("Monofuel normalized speed")
	}
}

func TestMonofuelRequiresMatchingPositiveEvidence(t *testing.T) {
	t.Parallel()
	before, _ := monofuelFixture(t, false)
	on := true
	target, e := EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: 1600, Delay: 30, Monofuel: &on})
	if e != nil {
		t.Fatal(e)
	}
	for _, record := range []uint16{3, 121, 48, 98, 104, 105, 108, 110} {
		for _, kind := range []string{"unavailable", "malformed", "stale"} {
			reads := append([]ReadResult(nil), before.Reads...)
			for i := range reads {
				if reads[i].Record == record {
					reads[i].Data = bytes.Clone(reads[i].Data)
					switch kind {
					case "unavailable":
						reads[i].Available = false
					case "malformed":
						reads[i].Data = append(reads[i].Data, 0)
					case "stale":
						reads[i].Data[0] ^= 1
					}
				}
			}
			cmp, e := CompareRestoreConfigurations(before.Data, target, reads)
			if e == nil && cmp.CanRestore {
				t.Fatal("invalid evidence admitted", record, kind)
			}
		}
	}
}

func TestMonofuelActiveParameterGatesAndUnavailableExit(t *testing.T) {
	t.Parallel()
	before, source := monofuelFixture(t, true)
	target, e := EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: 1600, Delay: 30, MonofuelParameters: MonofuelChanges{"filter_rpm": 2800}})
	if e != nil {
		t.Fatal(e)
	}
	for _, record := range []uint16{48, 104, 121} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Record == record {
				reads[i].Available = false
			}
		}
		cmp, e := CompareRestoreConfigurations(before.Data, target, reads)
		if e == nil && cmp.CanRestore {
			t.Fatal("active edit skipped unavailable evidence", record)
		}
	}
	// Missing optional data must not trap an established mode in its active state.
	delete(source, Query{104, -1, -1, true})
	partial := restoreReadback(t, source)
	doc, _ := OpenDocument(partial.Data)
	settings, e := ReadMonofuelSetup(doc, partial.Reads)
	if e != nil || !settings.CanSelect || settings.CanEdit {
		t.Fatal("unavailable exit eligibility", settings, e)
	}
	off := false
	exit, e := EditChangeoverSetup(partial.Data, ChangeoverEdit{Speed: 1600, Delay: 30, Monofuel: &off})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = PlanRestore(partial, exit); e != nil {
		t.Fatal("could not leave established mode", e)
	}
}
