package config

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"testing"
)

func TestComponentFormattingAgainstNativeFactoryConversions(t *testing.T) {
	t.Parallel()
	f, err := os.Open("testdata/component_defaults.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var fixture struct {
		Hash     string `json:"binary_sha256"`
		Profiles []struct {
			Entries []struct {
				Name  string `json:"name"`
				Raw   int64  `json:"raw"`
				Value string `json:"value"`
			} `json:"entries"`
		} `json:"profiles"`
	}
	if err := json.NewDecoder(z).Decode(&fixture); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../telemetry/catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	var catalog struct {
		Hash       string `json:"binary_sha256"`
		Components []struct {
			Name       string          `json:"name"`
			Properties json.RawMessage `json:"properties"`
		} `json:"components"`
	}
	if err := json.Unmarshal(data, &catalog); err != nil {
		t.Fatal(err)
	}
	if catalog.Hash != fixture.Hash {
		t.Fatal("native fixture and metadata builds differ")
	}
	formats := map[string]ComponentFormat{}
	for _, component := range catalog.Components {
		format := ComponentFormat{StoreUserValue: true, Width: 1, Mask: 255}
		if err := json.Unmarshal(component.Properties, &format); err != nil {
			t.Fatal(err)
		}
		formats[component.Name] = format
	}
	checked, custom := 0, 0
	for _, profile := range fixture.Profiles {
		for _, entry := range profile.Entries {
			format, ok := formats[entry.Name]
			if !ok {
				t.Fatalf("missing component %s", entry.Name)
			}
			if format.Transformation == "ttCustom" {
				custom++
				continue
			}
			got, err := format.FormatValue(entry.Raw)
			if err != nil || got != entry.Value {
				t.Errorf("%s raw%d: Go %q, native %q (%v)", entry.Name, entry.Raw, got, entry.Value, err)
			}
			checked++
		}
	}
	if checked != 1124 || custom != 6 {
		t.Fatalf("native coverage changed: %d standard, %d custom", checked, custom)
	}
}
