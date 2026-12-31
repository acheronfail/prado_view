package updater

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestDownloadProgress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var events []Progress
		p := downloadProgress{total: 100, report: func(v Progress) { events = append(events, v) }}
		p.Write(make([]byte, 10))
		p.Write(make([]byte, 10))
		if len(events) != 1 || events[0].Received != 10 || events[0].SecondsLeft != 0 {
			t.Fatalf("expected throttled progress without a premature estimate: %+v", events)
		}
		time.Sleep(2500 * time.Millisecond)
		p.Write(make([]byte, 30))
		if len(events) != 2 || events[1].Received != 50 || events[1].SecondsLeft != 3 {
			t.Fatalf("missing transfer estimate: %+v", events)
		}
		p.Write(make([]byte, 50))
		if len(events) != 3 || events[2].Received != 100 || events[2].SecondsLeft != 0 {
			t.Fatalf("missing final download event: %+v", events)
		}
	})
}
