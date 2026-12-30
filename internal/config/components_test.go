package config

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/acheronfail/prado_view/internal/protocol"
)

func TestComponentAssemblyWithNativeDefaults(t *testing.T) {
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
	t.Parallel()
	schema, err := loadComponentSchema()
	if err != nil {
		t.Fatal(err)
	}
	source := sourceFunc(func(code uint16, row, column int, vector bool) ([]byte, error) {
		if code == 134 && !vector {
			return []byte{0, 0}, nil
		}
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

func TestPreInjectionSelectedCurveAndWholeWordNativeFileFormatting(t *testing.T) {
	t.Parallel()
	schema, err := loadComponentSchema()
	if err != nil {
		t.Fatal(err)
	}
	format := schema.Formats["PreInj_temperaturaGas"]
	table := schema.Custom["PreInj_temperaturaGas"]
	// The tracked table was produced by the complete native component converter,
	// including its callback, precision rounding and file formatting. Check every
	// unsigned word, including out-of-table extrapolation, against that evidence.
	index := 0
	for raw := 0; raw <= 65535; raw++ {
		for index+1 < len(table) && table[index+1].First <= int64(raw) {
			index++
		}
		got, e := preInjectionTemperatureValue(uint16(raw), 0, format)
		if e != nil || got != table[index].Value {
			t.Fatalf("raw%d: file%q, native%q: %v", raw, got, table[index].Value, e)
		}
	}
	for _, test := range []struct {
		selector uint16
		raw      byte
		want     string
	}{{0, 88, "40"}, {2, 88, "20"}, {2, 141, "0"}, {32, 88, "40"}} {
		source := sourceFunc(func(code uint16, row, column int, vector bool) ([]byte, error) {
			if code == 134 && !vector {
				return []byte{byte(test.selector), byte(test.selector >> 8)}, nil
			}
			if code == 241 && row == 11 && !vector {
				return []byte{test.raw, 0}, nil
			}
			return nil, &protocol.StatusError{Status: 0xca, Payload: []byte{0x10}}
		})
		doc, e := ReadComponentFields(context.Background(), NewReader(source, 0))
		if e != nil {
			t.Fatal(e)
		}
		if got := documentValues(doc)["PRERISCALDAMENTO_ADVANCED.TemperaturaGas11"]; got != test.want {
			t.Fatal("wrong selected-curve file value", test, got)
		}
	}
	for _, selector := range [][]byte{nil, {}, {0, 0, 0}, {7}, {0, 1}, {96}} {
		source := sourceFunc(func(code uint16, row, column int, vector bool) ([]byte, error) {
			if code == 134 && !vector {
				if selector == nil {
					return nil, &protocol.StatusError{Status: 0xca, Payload: []byte{0x10}}
				}
				return selector, nil
			}
			if code == 241 && row == 11 && !vector {
				return []byte{141, 0}, nil
			}
			return nil, &protocol.StatusError{Status: 0xca, Payload: []byte{0x10}}
		})
		if _, e := ReadComponentFields(context.Background(), NewReader(source, 0)); e == nil {
			t.Fatal("unknown/unavailable selector formatted measured pre-injection temperature", selector)
		}
	}
}
