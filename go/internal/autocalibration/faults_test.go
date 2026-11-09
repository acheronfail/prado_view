package autocalibration

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestNativeFaultDispatch(t *testing.T) {
	b, err := os.ReadFile("../../research/autocal_runtime_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		Messages []struct {
			Mask  byte   `json:"mask"`
			Index int    `json:"language_index"`
			Key   string `json:"key"`
		} `json:"fault_messages"`
		Cases []struct {
			Mask    byte  `json:"mask"`
			Indexes []int `json:"language_indexes"`
		} `json:"fault_cases"`
	}
	if err := json.Unmarshal(b, &evidence); err != nil {
		t.Fatal(err)
	}
	if len(evidence.Messages) != 7 || len(evidence.Cases) != 256 {
		t.Fatal("missing native fault evidence")
	}
	keys := map[string]string{
		"MESSSOTTOCHIAVETAR": "ignition_signal",
		"MESSSEGNALEGIRITAR": "rpm_signal",
		"MESSTEMPACQUATAR":   "reducer_temperature",
		"MESSTEMPGASTAR":     "gas_temperature",
		"MESSINIETTORITAR":   "ecu_reset_requested",
		"MESSMONOFUELTAR":    "monofuel",
		"MESSSENSOREMAP":     "map_sensor",
	}
	byIndex := map[int]struct {
		mask byte
		code string
	}{}
	for _, m := range evidence.Messages {
		code := keys[m.Key]
		if code == "" {
			t.Fatalf("unrecognised native label %q", m.Key)
		}
		byIndex[m.Index] = struct {
			mask byte
			code string
		}{m.Mask, code}
	}
	for _, tc := range evidence.Cases {
		status, err := DecodeStatus([]byte{12, tc.Mask, 3, 0, 0})
		if err != nil {
			t.Fatal(err)
		}
		got := status.Problems()
		wantCount := len(tc.Indexes)
		if tc.Mask&0x80 != 0 {
			wantCount++
		}
		if len(got) != wantCount {
			t.Fatalf("mask %x: %+v", tc.Mask, got)
		}
		for i, index := range tc.Indexes {
			want, ok := byIndex[index]
			if !ok || got[i].Mask != want.mask || got[i].Code != want.code || got[i].Message == "" {
				t.Fatalf("mask %x index %d: %+v", tc.Mask, index, got)
			}
		}
		if tc.Mask&0x80 != 0 {
			last := got[len(got)-1]
			if last.Code != "unclassified" || last.Mask != 0x80 || !strings.Contains(last.Message, "0x03") || strings.Contains(last.Message, "nozzle") {
				t.Fatalf("ungated nozzle interpretation: %+v", last)
			}
		}
	}
}
