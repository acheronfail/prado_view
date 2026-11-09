package autocalibration

import (
	"encoding/json"
	"os"
	"testing"
)

func TestNativeProgressEvidence(t *testing.T) {
	data, err := os.ReadFile("../../research/autocal_runtime_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		SHA      string `json:"exe_sha256"`
		Progress []struct {
			Stage   int `json:"stage"`
			Percent int `json:"percent"`
		} `json:"normal_progress"`
		Completion []struct {
			Events []struct {
				Kind  string `json:"kind"`
				Value int    `json:"value"`
			} `json:"events"`
		} `json:"completion_cases"`
	}
	if err := json.Unmarshal(data, &evidence); err != nil {
		t.Fatal(err)
	}
	if evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(evidence.Progress) != 12 || len(evidence.Completion) != 2 {
		t.Fatal("native evidence is incomplete")
	}
	for _, c := range evidence.Progress {
		got, err := DecodeStatus([]byte{byte(c.Stage), 0, 0, 0, 0})
		if err != nil || got.Progress != c.Percent || got.Phase != Collecting {
			t.Fatalf("stage %d: %+v, %v", c.Stage, got, err)
		}
	}
	for _, c := range evidence.Completion {
		var progress []int
		for _, event := range c.Events {
			if event.Kind == "progress" {
				progress = append(progress, event.Value)
			}
		}
		got, err := DecodeStatus([]byte{12, 0, 0, 0, 0})
		if err != nil || len(progress) != 2 || progress[0] != got.Progress || progress[1] != 100 || got.Phase != NeedsFinalising {
			t.Fatalf("terminal stage must still require finalisation: %+v, %v", got, err)
		}
	}
}

func TestFaultPrecedesStageAndRetainsEvidence(t *testing.T) {
	for _, stage := range []byte{0, 12, 13, 127, 128, 255} {
		for mask := 1; mask <= 255; mask++ {
			payload := []byte{stage, byte(mask), 0xa5, 0x81, 0x7f}
			got, err := DecodeStatus(payload)
			if err != nil || got.Phase != Faulted || got.Faults != byte(mask) || got.Stage != int8(stage) || got.Detail != 0xa5 || got.Progress != 0 || got.Raw != [5]byte{stage, byte(mask), 0xa5, 0x81, 0x7f} {
				t.Fatalf("stage %d fault %x: %+v, %v", stage, mask, got, err)
			}
			payload[1] = 0
			if got.Raw[1] != byte(mask) {
				t.Fatal("status aliases the incoming buffer")
			}
		}
	}
}

func TestRejectIncompleteAndUnknownStatus(t *testing.T) {
	for _, size := range []int{0, 1, 2, 3, 4, 6, 7, 256} {
		if _, err := DecodeStatus(make([]byte, size)); err == nil {
			t.Fatalf("accepted length %d", size)
		}
	}
	for stage := 13; stage < 256; stage++ {
		if _, err := DecodeStatus([]byte{byte(stage), 0, 0, 0, 0}); err == nil {
			t.Fatalf("accepted unknown stage %d", stage)
		}
	}
}
