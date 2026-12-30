package gui

import (
	"github.com/acheronfail/prado_view/internal/config"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestExtraInjectionDisabledFileReviewBackupAndRestore(t *testing.T) {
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
		if doc[i].Name == "Generale" {
			for j := range doc[i].Entries {
				entry := &doc[i].Entries[j]
				if entry.Key == "Flag1" {
					n, e := strconv.Atoi(entry.Value)
					if e != nil {
						t.Fatal(e)
					}
					entry.Value = strconv.Itoa(n | 512)
				}
			}
		}
	}
	target, e := config.EncodeDocument(doc)
	if e != nil {
		t.Fatal(e)
	}
	cmp, e := c.CompareConfiguration(context.Background(), state.Session, target)
	if e != nil || !cmp.Comparison.CanRestore || len(cmp.Comparison.Differences) != 1 {
		t.Fatal("filter-state file review", e, cmp.Comparison)
	}
	d := cmp.Comparison.Differences[0]
	if d.Label != "Extra-injection sensitivity" || d.Before != "On" || d.After != "Off" {
		t.Fatal("incorrect filter meaning", d)
	}
	if cmp.Target.Engine == nil || cmp.Target.Map == nil || cmp.Target.Pressure == nil || len(cmp.Target.Corrections) == 0 {
		t.Fatal("disabled sensitivity hid unrelated settings")
	}
	loaded, e := c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, target)
	if e != nil || loaded.Configuration.Engine == nil || loaded.Configuration.Map == nil || loaded.Configuration.Pressure == nil {
		t.Fatal("disabled profile readback failed", e)
	}
	backup, e := os.ReadFile(filepath.Join(c.options.ExportDir, loaded.Backup))
	if e != nil {
		t.Fatal(e)
	}
	original, e := config.CompareConfigurations(backup, before.Data)
	if e != nil || len(original.Differences) != 0 {
		t.Fatal("original backup differs", e)
	}
	cmp, e = c.CompareConfiguration(context.Background(), state.Session, backup)
	if e != nil || !cmp.Comparison.CanRestore || len(cmp.Comparison.Differences) != 1 || cmp.Comparison.Differences[0].Before != "Off" || cmp.Comparison.Differences[0].After != "On" {
		t.Fatal("reverse filter review", e, cmp.Comparison)
	}
	if _, e = c.RestoreConfiguration(context.Background(), state.Session, cmp.Current.Data, backup); e != nil {
		t.Fatal("original filter state not restored", e)
	}
}
