package config

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"aeb.local/client/internal/protocol"
)

func TestComponentAssemblyWithNativeDefaults(t *testing.T) {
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
		Profiles []struct {
			Module  int `json:"module_selector"`
			Entries []struct {
				Section string `json:"section"`
				Key     string `json:"key"`
				Value   string `json:"value"`
			} `json:"entries"`
		} `json:"profiles"`
	}
	if err := json.NewDecoder(z).Decode(&fixture); err != nil {
		t.Fatal(err)
	}
	for _, profile := range fixture.Profiles {
		t.Run(fmt.Sprint(profile.Module), func(t *testing.T) {
			source := sourceFunc(func(code uint16, row, column int, vector bool) ([]byte, error) {
				if code == 371 && row == 0 && !vector {
					return []byte{byte(profile.Module)}, nil
				}
				return nil, &protocol.StatusError{Status: 0xca, Payload: []byte{0x10}}
			})
			doc, err := ReadComponentFields(context.Background(), NewReader(source, 1))
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]string{}
			for _, section := range doc {
				for _, entry := range section.Entries {
					key := section.Name + "." + entry.Key
					if _, ok := got[key]; ok {
						t.Fatalf("duplicate %s", key)
					}
					got[key] = entry.Value
				}
			}
			if len(got) != len(profile.Entries) {
				t.Fatalf("component coverage %d vs%d", len(got), len(profile.Entries))
			}
			for _, entry := range profile.Entries {
				want := entry.Value
				if entry.Key == "MODULE_VERSION0" {
					want = fmt.Sprint(profile.Module)
				} // fresh read overrides its factory0
				if got[entry.Section+"."+entry.Key] != want {
					t.Errorf("%s.%s differs", entry.Section, entry.Key)
				}
			}
		})
	}
}

func TestCustomComponentFreshValues(t *testing.T) {
	schema, err := loadComponentSchema()
	if err != nil {
		t.Fatal(err)
	}
	source := sourceFunc(func(code uint16, row, column int, vector bool) ([]byte, error) {
		if code == 241 && !vector {
			for _, profile := range schema.Profiles {
				if profile.Module != 0 {
					continue
				}
				for _, field := range profile.Fields {
					if field.Source.Record == code && field.Source.Row == row {
						raw := 0
						switch field.Name {
						case "PreInj_temperaturaGas":
							raw = 141
						case "PreInj_tempoBenzMin":
							raw = 5000
						case "PreInj_pressGasMax":
							raw = 1000
						default:
							continue
						}
						return []byte{byte(raw), byte(raw >> 8)}, nil
					}
				}
			}
		}
		return nil, &protocol.StatusError{Status: 0xca, Payload: []byte{0x10}}
	})
	doc, err := ReadComponentFields(context.Background(), NewReader(source, 0))
	if err != nil {
		t.Fatal(err)
	}
	wanted := map[string]string{}
	// The default converter executes the original callbacks and produces raw
	// 141/5000/1000. Re-reading those raw values must reproduce their file values.
	for _, profile := range schema.Profiles {
		if profile.Module != 0 {
			continue
		}
		for _, field := range profile.Fields {
			if _, ok := schema.Custom[field.Name]; ok {
				wanted[field.Section+"."+field.Key] = field.Default
			}
		}
	}
	matched := 0
	for _, section := range doc {
		for _, entry := range section.Entries {
			if want, ok := wanted[section.Name+"."+entry.Key]; ok {
				if entry.Value != want {
					t.Fatalf("custom %s: %q vs %q", entry.Key, entry.Value, want)
				}
				matched++
			}
		}
	}
	if matched != 3 {
		t.Fatal("custom callback coverage changed")
	}
}
