package gui

import (
	"github.com/acheronfail/prado_view/internal/config"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestInjectorProjectionUsesFreshTypeInsteadOfHostLabel(t *testing.T) {
	r := configurationFixture(t)
	doc, e := config.OpenDocument(r.Data)
	if e != nil {
		t.Fatal(e)
	}
	for i := range doc {
		if doc[i].Name != "Iniezione" {
			continue
		}
		for j := range doc[i].Entries {
			entry := &doc[i].Entries[j]
			switch entry.Key {
			case "TipoIniettoreSoftware":
				entry.Value = "42"
			case "NomeIniettore":
				entry.Value = "Incorrect host label"
			}
		}
	}
	data, e := config.EncodeDocument(doc)
	if e != nil {
		t.Fatal(e)
	}
	view, e := projectConfiguration(data, "test.ml8", "file", "", nil)
	if e != nil {
		t.Fatal(e)
	}
	value := fieldValue(view, "Gas injectors")
	if value == nil || *value != "Valtek 30 3ohm" {
		t.Fatal("host label overrode measured type", value)
	}
	for i := range r.Reads {
		if r.Reads[i].Record == 148 {
			r.Reads[i].Available = false
		}
	}
	view, e = projectConfiguration(data, "test.ml8", "ecu", "test", r.Reads)
	if e != nil {
		t.Fatal(e)
	}
	if fieldValue(view, "Gas injectors") != nil {
		t.Fatal("missing injector type became a measured default")
	}
}

func TestCompleteFileInjectorTypeDemoRoundTripAndBackup(t *testing.T) {
	c := testController(t)
	defer c.Close()
	if e := c.Connect("demo", ""); e != nil {
		t.Fatal(e)
	}
	state := waitLive(t, c)
	before, e := c.InspectConfiguration(context.Background(), state.Session)
	if e != nil {
		t.Fatal(e)
	}
	doc, e := config.OpenDocument(before.Data)
	if e != nil {
		t.Fatal(e)
	}
	for i := range doc {
		if doc[i].Name == "Iniezione" {
			for j := range doc[i].Entries {
				if doc[i].Entries[j].Key == "TipoIniettoreSoftware" {
					doc[i].Entries[j].Value = "42"
				}
			}
		}
	}
	target, e := config.EncodeDocument(doc)
	if e != nil {
		t.Fatal(e)
	}
	comparison, e := c.CompareConfiguration(context.Background(), state.Session, target)
	if e != nil || !comparison.Comparison.CanRestore {
		t.Fatal("file injector type could not be reviewed", e)
	}
	result, e := c.RestoreConfiguration(context.Background(), state.Session, comparison.Current.Data, target)
	if e != nil {
		t.Fatal(e)
	}
	if name := fieldValue(result.Configuration, "Gas injectors"); name == nil || *name != "Valtek 30 3ohm" {
		t.Fatal("restored label incorrect")
	}
	for _, r := range result.Configuration.reads {
		if r.Record == 148 && (len(r.Data) != 2 || r.Data[0] != 42 || r.Data[1] != 42) {
			t.Fatal("demo did not apply indexed writes to read vector")
		}
	}
	backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, result.Backup))
	if e != nil {
		t.Fatal(e)
	}
	old, e := projectConfiguration(backup, "backup.ml8", "file", "", nil)
	if e != nil {
		t.Fatal(e)
	}
	if name := fieldValue(old, "Gas injectors"); name == nil || *name != "Valtek" {
		t.Fatal("pre-change injector missing from backup")
	}
}
