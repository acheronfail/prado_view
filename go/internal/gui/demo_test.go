package gui

import (
	"context"
	"testing"
	"time"
)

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
