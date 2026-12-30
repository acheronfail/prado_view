package config

import (
	"bytes"
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/acheronfail/prado_view/internal/protocol"
)

type restoreFixtureSource map[Query][]byte

func (s restoreFixtureSource) ReadParameter(record uint16, row, column int, vector bool) ([]byte, error) {
	if b, ok := s[Query{record, row, column, vector}]; ok {
		return append([]byte(nil), b...), nil
	}
	return nil, &protocol.StatusError{Status: 0xca, Payload: []byte{0x10}}
}
func restoreFixture(t *testing.T) (Readback, restoreFixtureSource) {
	t.Helper()
	schema, e := loadNativeSchema()
	if e != nil {
		t.Fatal(e)
	}
	source := restoreFixtureSource{}
	invalid := map[Query]bool{}
	for _, f := range schema.Fields {
		for _, s := range f.Sources {
			if s.Element < 0 || s.Element >= s.Count {
				invalid[s.Query] = true
			}
			if s.Record < 255 {
				if previous, ok := source[s.Query]; ok && len(previous) != s.Count*s.Width {
					invalid[s.Query] = true
				}
				source[s.Query] = make([]byte, s.Count*s.Width)
			}
		}
	}
	for q := range invalid {
		delete(source, q)
	}
	source[Query{121, -1, -1, false}] = []byte{0, 10}
	source[Query{3, -1, -1, true}] = []byte{128, 36, 137, 0}
	source[Query{134, -1, -1, false}] = []byte{0, 0}
	source[Query{53, -1, -1, true}] = make([]byte, 30)
	copy(source[Query{53, -1, -1, true}][2:], "SYNTHETIC TEST")
	for n := 0; n < 48; n++ {
		source[Query{27, n, -1, false}] = []byte{0}
	}
	return restoreReadback(t, source), source
}
func restoreReadback(t *testing.T, source restoreFixtureSource) Readback {
	t.Helper()
	r := NewReader(source, 0)
	doc, e := ReadDocument(context.Background(), r, "0038340b", "synthetic.ml8")
	if e != nil {
		t.Fatal(e)
	}
	data, e := EncodeDocument(doc)
	if e != nil {
		t.Fatal(e)
	}
	return Readback{Data: data, Reads: r.Results()}
}
func TestRestorePlansNativeScalarsVectorsAndTables(t *testing.T) {
	t.Parallel()
	before, source := restoreFixture(t)
	// Change all native fields which have a recovered write source, together.
	// This covers aliases and complete table/vector payloads, not just 3 scalars.
	m, e := restoreModelData()
	if e != nil {
		t.Fatal(e)
	}
	doc, e := OpenDocument(before.Data)
	if e != nil {
		t.Fatal(e)
	}
	fields := 0
	reads := restoreReads(before.Reads)
	for i := range doc {
		for j := range doc[i].Entries {
			key := doc[i].Name + "." + doc[i].Entries[j].Key
			if key == "Generale.Flag1" || key == "Generale.Flag2" || key == "Temperatura.TipoSensoreTemperaturaGas" {
				continue
			}
			f, ok := m.Fields[key]
			if !ok {
				continue
			}
			if _, ok := restorableSource(f, m, reads, false); ok {
				doc[i].Entries[j].Value = "1"
				fields++
			}
		}
	}
	target, e := EncodeDocument(doc)
	if e != nil {
		t.Fatal(e)
	}
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	if fields < 900 || len(plan.Writes) < 150 {
		t.Fatalf("coverage too small: %d fields, %d operations", fields, len(plan.Writes))
	}
	var scalar, vector, table bool
	for _, w := range plan.Writes {
		if e := ValidateRestoreWrite(w.ConfigurationWrite); e != nil {
			t.Fatal(e)
		}
		if w.Record == 29 || w.Record == 59 || w.Record == 60 || w.Record == 172 || w.Record == 30 {
			t.Fatal("runtime state included", w.Record)
		}
		source[w.Query], e = w.ApplyToRead(source[w.Query])
		if e != nil {
			t.Fatal(e)
		}
		scalar = scalar || (!w.Vector && w.Row < 0)
		vector = vector || (w.Vector && w.Row < 0)
		table = table || (w.Vector && w.Row >= 0)
	}
	if !scalar || !vector || !table {
		t.Fatal("missing operation kind")
	}
	after := restoreReadback(t, source)
	cmp, e := CompareRestoreConfigurations(after.Data, target, after.Reads)
	if e != nil {
		t.Fatal(e)
	}
	for _, d := range cmp.Differences {
		if !d.Unavailable {
			t.Errorf("readback differs: %s.%s", d.Section, d.Key)
		}
	}
}
func TestRestoreBlocksWholeFileForUnknownUnavailableOrMalformedNativeSetting(t *testing.T) {
	t.Parallel()
	before, _ := restoreFixture(t)
	for _, change := range []struct{ section, key, value string }{
		{"Extra", "Unknown", "1"},
		{"Generale", "Flag2", "0"},
		{"Accensione-Cambio", "RitardoMinimoCambio", "256"},
		{"MappaCoefficientiK", "NumeroRighe", "99"},
	} {
		t.Run(change.section+change.key, func(t *testing.T) {
			target := mutateConfiguration(t, before.Data, "Arricchimento", "TipoIniezione", "4")
			target = mutateConfiguration(t, target, change.section, change.key, change.value)
			if p, e := PlanRestore(before, target); e == nil || len(p.Writes) != 0 {
				t.Fatal("partial restore accepted")
			}
		})
	}
}
func TestRestoreOptionalModuleAvailabilityIsExplicit(t *testing.T) {
	t.Parallel()
	before, _ := restoreFixture(t)
	doc, _ := OpenDocument(before.Data)
	values := documentValues(doc)
	schema, _ := loadComponentSchema()
	for _, p := range schema.Profiles {
		if p.Module != 4 {
			continue
		}
		for _, f := range p.Fields {
			if _, ok := values[f.Section+"."+f.Key]; ok {
				continue
			}
			found := false
			for i := range doc {
				if doc[i].Name == f.Section {
					doc[i].Entries = append(doc[i].Entries, Entry{f.Key, f.Default})
					found = true
					break
				}
			}
			if !found {
				doc = append(doc, Section{Name: f.Section, Entries: []Entry{{f.Key, f.Default}}})
			}
		}
	}
	target, e := EncodeDocument(doc)
	if e != nil {
		t.Fatal(e)
	}
	live, e := CompareRestoreConfigurations(before.Data, target, before.Reads)
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for _, d := range live.Differences {
		if d.Section == "AutoCal_2" {
			found = d.Unavailable && !d.Supported
		}
	}
	if !found || live.Blocked != 0 || live.CanRestore {
		t.Fatal("optional module was not explicitly unavailable")
	}
	offline, e := CompareRestoreConfigurations(before.Data, target, nil)
	if e != nil {
		t.Fatal(e)
	}
	if offline.Blocked == 0 {
		t.Fatal("offline comparison invented ECU availability")
	}
	target = mutateConfiguration(t, target, "Arricchimento", "TipoIniezione", "4")
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	if len(plan.Writes) != 1 || plan.Writes[0].Record != 52 {
		t.Fatal("optional module was written")
	}
}
func TestNotesPackingAndMetadataPlan(t *testing.T) {
	t.Parallel()
	before, source := restoreFixture(t)
	source[Query{53, -1, -1, true}][0] = 0x11
	source[Query{53, -1, -1, true}][1] = 0x42
	before = restoreReadback(t, source)
	notes := ""
	for i := 0; i < 64; i++ {
		notes += string(byte(32 + i))
	}
	target := mutateConfiguration(t, before.Data, "Generale", "NoteConfig", notes)
	target = mutateConfiguration(t, target, "Generale", "DescrizAuto", "NEW SYNTHETIC NAME")
	target = mutateConfiguration(t, target, "Generale", "Ufficiale", "1")
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	for _, w := range plan.Writes {
		if w.Record == 53 && (w.Data[0] != 0x91 || w.Data[1] != 0x42) {
			t.Fatal("runtime metadata bits overwritten")
		}
		source[w.Query] = w.Data
	}
	after := restoreReadback(t, source)
	cmp, e := CompareRestoreConfigurations(after.Data, target, after.Reads)
	if e != nil || len(cmp.Differences) != 0 {
		t.Fatal(fmt.Sprint(e), "metadata roundtrip mismatch")
	}
}

func TestProgrammingDateMatchesCapturedNativeCalendarDate(t *testing.T) {
	t.Parallel()
	local := time.FixedZone("Australia/Adelaide", 10*3600+30*60)
	value, e := RestoreDate(time.Date(2026, 11, 9, 0, 15, 0, 0, local))
	if e != nil || !bytes.Equal(value, []byte{0xff, 0xb4}) {
		t.Fatal("native scalar30 date mismatch", value, e)
	}
	value, e = RestoreDate(time.Date(1899, 12, 30, 23, 59, 0, 0, time.UTC))
	if e != nil || !bytes.Equal(value, []byte{0, 0}) {
		t.Fatal(value, e)
	}
	if _, e = RestoreDate(time.Date(1800, 1, 1, 0, 0, 0, 0, time.UTC)); e == nil {
		t.Fatal("accepted date outside ECU word")
	}
}

func TestNotesPaddingAndHostInjectorLabelAreNotECUChanges(t *testing.T) {
	t.Parallel()
	before, _ := restoreFixture(t)
	target := mutateConfiguration(t, before.Data, "Generale", "NoteConfig", "")
	target = mutateConfiguration(t, target, "Iniezione", "NomeIniettore", "FILE LABEL ONLY")
	cmp, e := CompareConfigurations(before.Data, target)
	if e != nil || len(cmp.Differences) != 0 {
		t.Fatal("file padding/label became an ECU write", e)
	}
}

func TestInjectorTypeRestoreUsesCapturedIndexedWrites(t *testing.T) {
	t.Parallel()
	_, source := restoreFixture(t)
	source[Query{148, -1, -1, true}] = []byte{22, 22}
	before := restoreReadback(t, source)
	target := mutateConfiguration(t, before.Data, "Iniezione", "TipoIniettoreSoftware", "42")
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	if len(plan.Writes) != 2 {
		t.Fatal("wrong injector write count", len(plan.Writes))
	}
	back := []byte{22, 22}
	for i, index := range []int{1, 0} {
		w := plan.Writes[i]
		if w.Record != 148 || w.Row != index || w.Vector || w.Column != -1 || !bytes.Equal(w.Data, []byte{42}) {
			t.Fatal("not a native indexed injector write", w)
		}
		if e := ValidateRestoreWrite(w.ConfigurationWrite); e != nil {
			t.Fatal(e)
		}
		value, e := w.ReadValue(back)
		if e != nil || !bytes.Equal(value, w.Before) {
			t.Fatal("incorrect scalar verification", e)
		}
		back, e = w.ApplyToRead(back)
		if e != nil {
			t.Fatal(e)
		}
	}
	if !bytes.Equal(back, []byte{42, 42}) {
		t.Fatal("hardware/software pair not synchronized")
	}
	for _, w := range plan.Writes {
		if _, e := w.ReadValue([]byte{42}); e == nil {
			t.Fatal("truncated pair accepted")
		}
	}
	if e := ValidateRestoreWrite(protocol.ConfigurationWrite{Record: 148, Row: -1, Column: -1, Vector: true, Data: []byte{42, 42}}); e == nil {
		t.Fatal("unproven vector write accepted")
	}
	source[Query{148, -1, -1, true}] = back
	after := restoreReadback(t, source)
	cmp, e := CompareRestoreConfigurations(after.Data, target, after.Reads)
	if e != nil || len(cmp.Differences) != 0 {
		t.Fatal("pair did not retain file type", e)
	}
}
