package config

import (
	"github.com/acheronfail/prado_view/internal/protocol"
	"context"
	"errors"
	"testing"
)

func TestDocumentProgressTracksUniqueReadsAndSkippedMetadata(t *testing.T) {
	t.Parallel()
	var updates []Progress
	ctx := WithProgress(context.Background(), func(p Progress) { updates = append(updates, p) })
	source := sourceFunc(func(record uint16, row, column int, vector bool) ([]byte, error) {
		if row < 0 {
			switch record {
			case 121:
				return []byte{0, 10}, nil
			case 3:
				return []byte{128, 36, 137, 0}, nil
			case 134:
				return []byte{0}, nil
			case 53:
				return make([]byte, 30), nil
			}
		}
		return nil, &protocol.StatusError{Status: 0xca, Payload: []byte{0x10}}
	})
	r := NewReader(source, 0)
	if _, err := ReadDocument(ctx, r, "0038340b", "test.ml8"); err != nil {
		t.Fatal(err)
	}
	if len(updates) < 3 || updates[0].Completed != 0 || len(r.pending) != 0 {
		t.Fatal("invalid plan", len(updates), len(r.pending))
	}
	previous := 0.0
	for i, p := range updates {
		ratio := float64(p.Completed) / float64(p.Total)
		if p.Stage != "Reading ECU" || ratio < previous || ratio > 1 || p.Total <= 0 {
			t.Fatal(i, p, previous)
		}
		if i < len(updates)-1 && ratio == 1 {
			t.Fatal("completed before final validation")
		}
		previous = ratio
	}
	final := updates[len(updates)-1]
	if final.Completed != final.Total || final.Total != len(r.Results())+1 {
		t.Fatal("cache or skipped reads counted twice", final, len(r.Results()))
	}
}
func TestFailedDocumentProgressNeverCompletes(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"cancelled", "transport", "profile"} {
		t.Run(kind, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var updates []Progress
			ctx = WithProgressStage(WithProgress(ctx, func(p Progress) { updates = append(updates, p) }), "Backing up configuration")
			if kind == "cancelled" {
				cancel()
			}
			r := NewReader(sourceFunc(func(uint16, int, int, bool) ([]byte, error) {
				if kind == "profile" {
					return []byte{0, 0}, nil
				}
				return nil, errors.New("lost cable")
			}), 0)
			if _, err := ReadDocument(ctx, r, "0038340b", "test.ml8"); err == nil {
				t.Fatal("expected failure")
			}
			for _, p := range updates {
				if p.Completed == p.Total || p.Stage != "Backing up configuration" {
					t.Fatal(p)
				}
			}
		})
	}
}
