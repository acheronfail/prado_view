package gui

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"time"

	"github.com/acheronfail/prado_view/internal/telemetry"
)

const checkpointInterval = 128

type recordingRange struct {
	ID    string    `json:"id"`
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

type recordingCheckpoint struct {
	milliseconds int64
	offset       int64
}

type recordingIndex struct {
	checkpoints []recordingCheckpoint
	count       int
	endOffset   int64
	actions     []timelineAction
}

func (i *recordingIndex) addSample(t time.Time, offset, end int64) {
	if i.count%checkpointInterval == 0 {
		i.checkpoints = append(i.checkpoints, recordingCheckpoint{t.UnixMilli(), offset})
	}
	i.count++
	i.endOffset = end
}

// Only keep the fields used by chart markers. Raw action evidence stays in the file.
type timelineAction struct {
	Kind        string     `json:"kind"`
	Time        time.Time  `json:"time"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	Operation   string     `json:"operation"`
	Channel     string     `json:"channel,omitempty"`
	Result      string     `json:"result"`
}

func (i *recordingIndex) addAction(a telemetry.ECUAction) {
	if a.Result == "verified" {
		i.actions = append(i.actions, timelineAction{a.Kind, a.Time, a.CompletedAt, a.Operation, a.Channel, a.Result})
	}
}

type recordingFile struct {
	*os.File
	offset int64
}

func (f *recordingFile) Write(p []byte) (int, error) {
	n, err := f.File.Write(p)
	f.offset += int64(n)
	return n, err
}

type recordingWindow struct {
	Samples []Sample         `json:"samples"`
	Actions []timelineAction `json:"actions"`
}

func (c *Controller) recordingWindow(ctx context.Context, id string, from, to int64) (recordingWindow, error) {
	result := recordingWindow{Samples: []Sample{}, Actions: []timelineAction{}}
	// Include neighboring readings so fuel segments and transitions at the
	// edges can be drawn from evidence. Only the requested interval is plotted.
	const margin = int64(1000)
	if from < -(1<<53)+margin || to > (1<<53)-margin || to <= from || to-from > (30*time.Minute).Milliseconds()+1 {
		return result, fmt.Errorf("choose a recording window of up to 30 minutes")
	}
	c.mu.Lock()
	timeline := c.state.Timeline
	if c.closed || timeline == nil || timeline.ID != id {
		c.mu.Unlock()
		return result, fmt.Errorf("the recording has changed")
	}
	path, endOffset := c.file, c.recordingIndex.endOffset
	f := c.replay
	checkpoints := c.recordingIndex.checkpoints
	checkpoint := sort.Search(len(checkpoints), func(i int) bool { return checkpoints[i].milliseconds >= from-margin })
	offset := checkpoints[max(0, checkpoint-1)].offset
	for _, a := range c.recordingIndex.actions {
		t := a.Time
		if a.Kind == "calibration_action" && a.CompletedAt != nil {
			t = *a.CompletedAt
		}
		if ms := t.UnixMilli(); ms >= from-margin && ms <= to+margin {
			result.Actions = append(result.Actions, a)
		}
	}
	c.mu.Unlock()

	if f == nil {
		var err error
		f, err = os.Open(path)
		if err != nil {
			return result, err
		}
		defer f.Close()
	}
	scanner := bufio.NewScanner(io.NewSectionReader(f, offset, endOffset-offset))
	scanner.Buffer(make([]byte, 65536), 1024*1024)
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		// The writer stores decoded snapshots and LoadNamed recomputes them
		// before writing the replay copy. Action records have a kind field.
		var line struct {
			telemetry.Snapshot
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &line); err != nil {
			return result, err
		}
		if line.Kind != "" {
			continue
		}
		ms := line.Time.UnixMilli()
		if ms > to+margin {
			break
		}
		if ms >= from-margin {
			result.Samples = append(result.Samples, view(line.Snapshot))
		}
	}
	return result, scanner.Err()
}
