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

// Resource personalization is separate from the ECU reply. The installed AEB
// product disables the nozzle interpretation; neither detail bit alone licenses
// PradoView to replace an unclassified fault with a nozzle diagnosis.
func TestNativeNozzleRoutingKeepsInstalledProfileUnclassified(t *testing.T) {
	data, err := os.ReadFile("../../research/autocal_nozzle_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		SHA       string              `json:"exe_sha256"`
		DLL       string              `json:"dll_sha256"`
		Selector  int                 `json:"product_selector"`
		Installed bool                `json:"installed_enabled"`
		Cases     [][]json.RawMessage `json:"cases"`
	}
	if err = json.Unmarshal(data, &evidence); err != nil {
		t.Fatal(err)
	}
	if evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || evidence.DLL != "eb7d1200b034f555bbd8e9c3b14d275e20e7d4847b32bfad25efbe806da2ad1e" || evidence.Selector != 0x20000 || evidence.Installed || len(evidence.Cases) != 1024 {
		t.Fatal("native nozzle evidence changed")
	}
	seen := map[[3]int]bool{}
	for _, row := range evidence.Cases {
		if len(row) != 4 {
			t.Fatal("malformed native case")
		}
		var enabled bool
		var faults, detail int
		var indexes []int
		for i, dest := range []any{&enabled, &faults, &detail, &indexes} {
			if err = json.Unmarshal(row[i], dest); err != nil {
				t.Fatal(err)
			}
		}
		product := 0
		if enabled {
			product = 1
		}
		key := [3]int{product, faults, detail}
		if seen[key] || detail < 0 || detail > 255 || (faults != 0 && faults != 128) {
			t.Fatal("invalid/duplicate native case", key)
		}
		seen[key] = true
		expected := 0
		if enabled && faults == 128 {
			if detail&1 != 0 {
				expected = 902
			} else if detail&2 != 0 {
				expected = 903
			}
		}
		if (expected == 0 && len(indexes) != 0) || (expected != 0 && (len(indexes) != 1 || indexes[0] != expected)) {
			t.Fatal("native product/detail priority differs", key, indexes)
		}
		if enabled != evidence.Installed {
			continue
		}
		status, err := DecodeStatus([]byte{12, byte(faults), byte(detail), 77, 88})
		if err != nil {
			t.Fatal(err)
		}
		problems := status.Problems()
		if faults == 0 {
			if len(problems) != 0 || status.Phase != NeedsFinalising {
				t.Fatal("detail byte invented a fault", detail)
			}
			continue
		}
		if status.Phase != Faulted || len(problems) != 1 || problems[0].Code != "unclassified" || problems[0].Mask != 128 || !strings.Contains(problems[0].Message, "0x80") || !strings.Contains(problems[0].Message, "detail") || status.Raw[2] != byte(detail) || status.Raw[3] != 77 || status.Raw[4] != 88 {
			t.Fatal("installed-profile fault or raw detail lost", detail, problems)
		}
	}
}
