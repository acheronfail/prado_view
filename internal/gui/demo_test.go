package gui

import (
	"context"
	"testing"
	"time"

	"github.com/acheronfail/prado_view/internal/telemetry"
)

func newDemo() *demo {
	return &demo{emergencyStarts: 3, started: time.Now(), profile: &telemetry.Context{Identification: "0038340b", Source: "SIMULATED calibration for demonstration", Parameters: []telemetry.Parameter{
		{Record: 3, Vector: true, Hex: "80248900"}, {Record: 120, Vector: true, Hex: "6400f4016400f40123003a03"}, {Record: 134, Hex: "00"}, {Record: 194, Vector: true, Hex: "7fff07ffc103ff7d3f426000000000000400000000000000000000000000"},
	}}}
}

func TestDemoRepeatedClockReadingsRemainReplayable(t *testing.T) {
	d := newDemo()
	first, err := d.nextAt(context.Background(), d.started)
	if err != nil {
		t.Fatal(err)
	}
	for _, now := range []time.Time{d.started, d.started.Add(-time.Second)} {
		next, err := d.nextAt(context.Background(), now)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := recompute(next)
		if err != nil || !decoded.Time.After(first.Time) {
			t.Fatalf("non-increasing replay timestamp: %v, %v", decoded.Time, err)
		}
		if next.Packets[2].Time.Sub(next.Packets[0].Time) != 2*time.Millisecond {
			t.Fatal("demo packet spacing changed")
		}
		first = next
	}
}
