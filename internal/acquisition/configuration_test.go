package acquisition

import (
	"context"
	"errors"
	"testing"
)

func TestConfigurationRefusalAndCancellationDoNotTouchTransport(t *testing.T) {
	for _, kind := range []string{"override", "pulse", "profile", "version", "cancelled"} {
		t.Run(kind, func(t *testing.T) {
			s, p, _ := testSession()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch kind {
			case "override":
				s.injectorDirty = true
			case "pulse":
				s.fuelPulseOwned = true
			case "profile":
				s.identification = "other"
			case "version":
				s.client.Version = 1
			case "cancelled":
				cancel()
			}
			if _, err := s.ExportConfiguration(ctx, "test.ml8"); err == nil {
				t.Fatal("accepted invalid export")
			}
			if len(p.requests) != 0 || !s.streamUsable {
				t.Fatal("transport touched", p.requests)
			}
		})
	}
}
func TestConfigurationTransportFailureStopsPolling(t *testing.T) {
	s, p, _ := testSession()
	// This peer deliberately rejects the first configuration query.
	_, err := s.ExportConfiguration(context.Background(), "test.ml8")
	var fatal *FatalError
	if !errors.As(err, &fatal) || s.streamUsable {
		t.Fatal(err)
	}
	n := len(p.requests)
	if _, err = s.Next(context.Background()); err == nil || len(p.requests) != n {
		t.Fatal("failed stream reused", err)
	}
}
