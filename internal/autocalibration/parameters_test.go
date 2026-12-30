package autocalibration

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestAdvancedParametersNativeRegionBindingsAndFileExclusion(t *testing.T) {
	data, err := os.ReadFile("../../research/autocal_parameters_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		SHA     string   `json:"exe_sha256"`
		Regions []string `json:"regions"`
		Default []byte   `json:"defaults"`
		Display []struct {
			Raw     []byte
			Display [][]json.RawMessage
		} `json:"display"`
		Configuration []struct {
			Mode, Section, Status int
			After                 []byte
			Events                []struct{ Kind string }
		} `json:"configuration"`
	}
	if err = json.Unmarshal(data, &evidence); err != nil || evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(evidence.Display) != 256 || len(evidence.Configuration) != 28 {
		t.Fatal("native parameter evidence", err)
	}
	for _, tc := range evidence.Display {
		parameters, err := DecodeAdvancedParameters(tc.Raw)
		if err != nil || !bytes.Equal(parameters.Raw[:], tc.Raw) {
			t.Fatal("raw parameters", err)
		}
		regions := parameters.RegionRequirements()
		if len(tc.Display) != len(regions) {
			t.Fatal("native region count")
		}
		for i, native := range tc.Display {
			var name string
			var value byte
			if len(native) != 2 {
				t.Fatal("invalid native display")
			}
			if err = json.Unmarshal(native[0], &name); err != nil {
				t.Fatal(err)
			}
			if err = json.Unmarshal(native[1], &value); err != nil {
				t.Fatal(err)
			}
			if name != regions[i].Region || value != regions[i].Required {
				t.Fatal("native region binding differs", i)
			}
		}
	}
	for _, tc := range evidence.Configuration {
		if tc.Mode == 1 || tc.Mode == 4 {
			if len(tc.Events) != 0 {
				t.Fatal("native file mode unexpectedly transports/serializes233")
			}
			if tc.Mode == 1 && tc.Section == 1 && !bytes.Equal(tc.After, evidence.Default) {
				t.Fatal("native file load defaults differ")
			}
		}
	}
}
func TestAdvancedParametersExactShapeCopyAndOpaqueTail(t *testing.T) {
	raw := []byte{0, 255, 1, 15, 16, 200, 165, 0, 255, 73}
	p, err := DecodeAdvancedParameters(raw)
	if err != nil || !bytes.Equal(p.Raw[:], raw) {
		t.Fatal(err)
	}
	raw[0] = 99
	if p.Raw[0] != 0 {
		t.Fatal("raw snapshot aliases mutable transport buffer")
	}
	if p.RegionRequirements()[1].Required != 255 {
		t.Fatal("custom requirement normalized")
	}
	for _, length := range []int{0, 1, 9, 11, 20} {
		if _, err := DecodeAdvancedParameters(make([]byte, length)); err == nil {
			t.Fatal("incomplete/oversized parameters accepted", length)
		}
	}
}
