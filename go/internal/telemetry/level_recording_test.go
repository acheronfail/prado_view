package telemetry

import (
	"encoding/json"
	"testing"
	"time"
)

func TestLevelRecordingRejectsInvalidSequenceAndWord(t *testing.T) {
	base := InjectorAction{Kind: "configuration_action", Operation: "capture_level_empty", Time: time.Now(), Result: "prepared", Backup: "before.ml8", Writes: []ActionWrite{{Record: 18, Hex: "1ed2"}}}
	for _, kind := range []string{"valid", "empty", "vector", "short", "wrong-record", "complete", "find-missing-clear"} {
		t.Run(kind, func(t *testing.T) {
			a := base
			a.Writes = append([]ActionWrite(nil), base.Writes...)
			switch kind {
			case "empty":
				a.Writes = nil
			case "vector":
				a.Writes[0].Vector = true
			case "short":
				a.Writes[0].Hex = "1e"
			case "wrong-record":
				a.Writes[0].Record = 16
			case "complete":
				a.CompleteConfiguration = true
			case "find-missing-clear":
				a.Operation = "calibrate_level"
				a.CompleteConfiguration = true
				a.Writes = nil
			}
			b, _ := json.Marshal(a)
			_, e := RecordingAction(b)
			if (kind == "valid") != (e == nil) {
				t.Fatal(kind, e)
			}
		})
	}
}
