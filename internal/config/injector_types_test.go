package config

import (
	"encoding/json"
	"os"
	"testing"
)

func TestInjectorNamesMatchNativeResourceLookups(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/injector_presets_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var evidence struct {
		DLL     string `json:"dll_sha256"`
		Choices []struct {
			Code int    `json:"code"`
			Name string `json:"name"`
		} `json:"choices"`
	}
	if e = json.Unmarshal(b, &evidence); e != nil {
		t.Fatal(e)
	}
	if evidence.DLL != "eb7d1200b034f555bbd8e9c3b14d275e20e7d4847b32bfad25efbe806da2ad1e" || len(evidence.Choices) != 30 {
		t.Fatal("wrong resource evidence")
	}
	for _, choice := range evidence.Choices {
		if InjectorTypeName(choice.Code) != choice.Name {
			t.Fatal("native name mismatch", choice.Code)
		}
	}
	if InjectorTypeName(22) != "Valtek" || InjectorTypeName(42) != "Valtek 30 3ohm" || InjectorTypeName(255) != "Type 255" {
		t.Fatal("wrong injector labels")
	}
}
