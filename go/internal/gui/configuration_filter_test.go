package gui

import (
	"context"
	"testing"
)

func TestInjectionFilterProjectionRequiresMatchingLiveEvidence(t *testing.T) {
	d := newDemo()
	defer d.Close()
	before, e := d.InspectConfiguration(context.Background(), "filter.ml8")
	if e != nil {
		t.Fatal(e)
	}
	file, e := projectConfiguration(before.Data, "filter.ml8", "file", "", nil)
	if e != nil || file.InjectionFilter == nil {
		t.Fatal("saved filter omitted", e)
	}
	live, e := projectConfiguration(before.Data, "filter.ml8", "ecu", "session", before.Reads)
	if e != nil || live.InjectionFilter == nil || live.InjectionFilter.Values[11][11] != 8.6 || live.InjectionFilter.TimeMS[11] != 2.4 || live.InjectionFilter.MaximumMS != 10 {
		t.Fatal("live filter missing or mis-scaled", live.InjectionFilter, e)
	}
	for i := range before.Reads {
		if before.Reads[i].Record == 113 && before.Reads[i].Row == 11 {
			before.Reads[i].Available = false
		}
	}
	missing, e := projectConfiguration(before.Data, "filter.ml8", "ecu", "session", before.Reads)
	if e != nil || missing.InjectionFilter != nil {
		t.Fatal("file fallback exposed as live filter", e)
	}
}
