package config

import (
	"bytes"
	"compress/gzip"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"sync"

	"github.com/acheronfail/prado_view/internal/temperature"
)

//go:embed components_model2568d.json.gz
var componentSchemaData []byte

type componentField struct {
	Name    string       `json:"name"`
	Section string       `json:"section"`
	Key     string       `json:"key"`
	Default string       `json:"default"`
	Source  nativeSource `json:"source"`
}
type customTransition struct {
	First int64  `json:"first"`
	Value string `json:"value"`
}
type componentSchema struct {
	Formats  map[string]ComponentFormat `json:"formats"`
	Profiles []struct {
		Module int              `json:"module"`
		Fields []componentField `json:"fields"`
	} `json:"profiles"`
	Custom map[string][]customTransition `json:"custom_tables"`
}

var loadComponentSchema = sync.OnceValues(func() (*componentSchema, error) {
	z, err := gzip.NewReader(bytes.NewReader(componentSchemaData))
	if err != nil {
		return nil, err
	}
	defer z.Close()
	var schema componentSchema
	if err := json.NewDecoder(z).Decode(&schema); err != nil {
		return nil, err
	}
	return &schema, nil
})

// ReadComponentFields applies the native component schemas and default values.
// An unavailable module version selects the original module0 defaults, rather
// than borrowing module state from an old host configuration. The caller shares
// one Reader with native-field assembly so every export remains fresh.
func ReadComponentFields(ctx context.Context, reader *Reader) (Document, error) {
	schema, err := loadComponentSchema()
	if err != nil {
		return nil, err
	}
	version, err := reader.Read(ctx, Query{371, 0, -1, false})
	if err != nil {
		return nil, err
	}
	module := 0
	if version.Available {
		if len(version.Data) != 1 {
			return nil, fmt.Errorf("invalid AutoCal module version")
		}
		if version.Data[0] > 3 {
			module = int(version.Data[0])
		}
	}
	var fields []componentField
	for _, profile := range schema.Profiles {
		if profile.Module == module {
			fields = profile.Fields
			break
		}
	}
	if fields == nil {
		return nil, fmt.Errorf("unsupported AutoCal module version %d", module)
	}
	var doc Document
	sections := map[string]int{}
	for _, field := range fields {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		result, err := reader.Read(ctx, field.Source.Query)
		if err != nil {
			return nil, err
		}
		value := field.Default
		if result.Available {
			raw, err := nativeInteger(field.Source, result.Data)
			if err != nil {
				return nil, fmt.Errorf("%s.%s: %w", field.Section, field.Key, err)
			}
			format := schema.Formats[field.Name]
			if format.StoreUserValue && format.Transformation == "ttCustom" {
				if raw < 0 || raw > 65535 {
					return nil, fmt.Errorf("invalid custom component value")
				}
				if field.Name == "PreInj_temperaturaGas" {
					selection, e := reader.Read(ctx, Query{134, -1, -1, false})
					if e != nil {
						return nil, e
					}
					if !selection.Available {
						return nil, fmt.Errorf("pre-injection temperature sensor selection is unavailable")
					}
					selector, e := ordinarySensorSelector(selection.Data)
					if e != nil {
						return nil, e
					}
					value, err = preInjectionTemperatureValue(uint16(raw), selector, format)
					if err != nil {
						return nil, err
					}
				} else {
					table := schema.Custom[field.Name]
					index := sort.Search(len(table), func(i int) bool { return table[i].First > raw }) - 1
					if index < 0 {
						return nil, fmt.Errorf("unresolved custom component %s", field.Name)
					}
					value = table[index].Value
				}
			} else {
				value, err = format.FormatValue(raw)
				if err != nil {
					return nil, err
				}
			}
		}
		index, ok := sections[field.Section]
		if !ok {
			index = len(doc)
			sections[field.Section] = index
			doc = append(doc, Section{Name: field.Section})
		}
		doc[index].Entries = append(doc[index].Entries, Entry{field.Key, value})
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return doc, nil
}

var componentTemperatureCurves = temperature.LoadCurves()

func preInjectionTemperatureValue(raw, selector uint16, format ComponentFormat) (string, error) {
	profile, err := temperature.SensorSelection(selector)
	if err != nil {
		return "", err
	}
	curve := componentTemperatureCurves[profile.Reducer.Curve]
	value, _, err := curve.CelsiusWord(raw)
	if err != nil {
		return "", err
	}
	return format.formatEngineering(value)
}
