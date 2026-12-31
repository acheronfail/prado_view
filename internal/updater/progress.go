package updater

import (
	"math"
	"time"
)

// Progress measures archive bytes against the signed manifest. Later phases
// have no measurable total and should be shown as indeterminate.
type Progress struct {
	Phase       string `json:"phase"`
	Received    int64  `json:"received,omitempty"`
	Total       int64  `json:"total,omitempty"`
	SecondsLeft int64  `json:"seconds_left,omitempty"`
}

type downloadProgress struct {
	total, received int64
	started, last   time.Time
	report          func(Progress)
}

// Write runs after the file and hash writers. Limit event traffic to five
// updates per second, always including the final byte count.
func (p *downloadProgress) Write(data []byte) (int, error) {
	now := time.Now()
	if p.started.IsZero() {
		p.started = now
	}
	p.received += int64(len(data))
	if p.received <= p.total && (p.received == p.total || now.Sub(p.last) >= 200*time.Millisecond) {
		p.last = now
		progress := Progress{Phase: "download", Received: p.received, Total: p.total}
		if elapsed := now.Sub(p.started); elapsed >= time.Second && p.received > 0 {
			progress.SecondsLeft = int64(math.Ceil(elapsed.Seconds() * float64(p.total-p.received) / float64(p.received)))
		}
		p.report(progress)
	}
	return len(data), nil
}
