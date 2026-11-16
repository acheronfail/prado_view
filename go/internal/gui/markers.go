package gui

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

type recordingMarker struct {
	ID          string    `json:"id"`
	Time        time.Time `json:"time"`
	Description string    `json:"description,omitempty"`
}

type markerChange struct {
	Time        *time.Time `json:"time"`
	Delete      string     `json:"delete"`
	ID          string     `json:"id"`
	Description string     `json:"description"`
}

func (c *Controller) ChangeMarker(session string, change markerChange) ([]recordingMarker, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.state.Session != session || c.state.Timeline == nil || !c.state.HasRecording {
		return nil, fmt.Errorf("the recording has changed")
	}
	actions := 0
	if change.Time != nil {
		actions++
	}
	if change.Delete != "" {
		actions++
	}
	if change.ID != "" {
		actions++
	}
	if actions != 1 {
		return nil, fmt.Errorf("choose a marker action")
	}
	description := strings.TrimSpace(change.Description)
	if utf8.RuneCountInString(description) > 120 {
		return nil, fmt.Errorf("marker notes must be 120 characters or fewer")
	}
	previous := append([]recordingMarker(nil), c.state.Markers...)
	if at := change.Time; at != nil {
		if at.Before(c.state.Timeline.Start) || at.After(c.state.Timeline.End) || len(c.state.Markers) >= 1000 {
			return nil, fmt.Errorf("choose a time within this recording")
		}
		var id [12]byte
		if _, err := rand.Read(id[:]); err != nil {
			return nil, err
		}
		c.state.Markers = append(c.state.Markers, recordingMarker{ID: hex.EncodeToString(id[:]), Time: *at, Description: description})
	} else {
		index := -1
		for i, marker := range c.state.Markers {
			if marker.ID == change.Delete || marker.ID == change.ID {
				index = i
				break
			}
		}
		if index < 0 {
			return nil, fmt.Errorf("marker not found")
		}
		if change.ID != "" {
			c.state.Markers[index].Description = description
		} else {
			c.state.Markers = append(c.state.Markers[:index], c.state.Markers[index+1:]...)
		}
	}
	// The acquisition goroutine owns the active file. Once it closes, marker
	// edits can be appended safely without changing sample offsets.
	if !c.state.Recording && c.file != "" {
		if err := appendMarkers(c.file, c.state.Markers); err != nil {
			c.state.Markers = previous
			return nil, err
		}
	}
	c.sendLocked("state", c.snapshotLocked(false))
	return append([]recordingMarker{}, c.state.Markers...), nil
}

func appendMarkers(path string, markers []recordingMarker) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := json.NewEncoder(f).Encode(struct {
		Kind    string            `json:"kind"`
		Markers []recordingMarker `json:"markers"`
	}{"markers", markers}); err != nil {
		return err
	}
	return f.Sync()
}

func exportRecordingJSONL(out io.Writer, in io.Reader, markers []recordingMarker) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 65536), 1024*1024)
	for scanner.Scan() {
		var line struct {
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &line); err != nil {
			return err
		}
		if line.Kind == "markers" {
			continue
		}
		if _, err := out.Write(append(scanner.Bytes(), '\n')); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if len(markers) == 0 {
		return nil
	}
	return json.NewEncoder(out).Encode(struct {
		Kind    string            `json:"kind"`
		Markers []recordingMarker `json:"markers"`
	}{"markers", markers})
}
