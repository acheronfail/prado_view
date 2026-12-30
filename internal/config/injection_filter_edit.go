package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

type filterField struct {
	ID, Key, Kind string
	Row, Column   int
}

var filterFields = func() []filterField {
	var fields []filterField
	for r := 0; r < 12; r++ {
		for c := 0; c < 12; c++ {
			fields = append(fields, filterField{fmt.Sprintf("cell:%d:%d", r, c), fmt.Sprintf("Sez0003.Prt0000%d_%d", r, c), "cell", r, c})
		}
		fields = append(fields, filterField{fmt.Sprintf("time:%d", r), fmt.Sprintf("Sez0003.Prt0001%d", r), "time", r, 0}, filterField{fmt.Sprintf("release:%d", r), fmt.Sprintf("Sez0003.Prt0002%d", r), "release", r, 0})
	}
	return append(fields, filterField{"maximum_ms", "TInjFiltro.TInjFiltro6", "maximum", 0, 0})
}()

// InjectionFilterChanges addresses only explicitly edited values. Null is never
// interpreted as zero; unknown IDs are rejected by the staging function.
type InjectionFilterChanges map[string]float64

func (out *InjectionFilterChanges) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if e := json.Unmarshal(data, &fields); e != nil {
		return e
	}
	if len(fields) == 0 {
		return fmt.Errorf("choose injection filter changes")
	}
	values := InjectionFilterChanges{}
	for key, b := range fields {
		if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
			return fmt.Errorf("filter values must be numbers")
		}
		var n float64
		if e := json.Unmarshal(b, &n); e != nil {
			return e
		}
		values[key] = n
	}
	*out = values
	return nil
}
func filterDisplay(f filterField, v InjectionFilter) float64 {
	switch f.Kind {
	case "cell":
		return v.Values[f.Row][f.Column]
	case "time":
		return v.TimeMS[f.Row]
	case "release":
		return float64(v.Release[f.Row])
	default:
		return v.MaximumMS
	}
}
func filterRaw(f filterField, wanted float64) (int, error) {
	max, steps := 51., 5.
	switch f.Kind {
	case "time":
		max, steps = 3, 1000
	case "release":
		max, steps = 255, 1
	case "maximum":
		max, steps = 30, 50
	}
	if !extraGrid(wanted, max, steps) || f.Kind == "maximum" && wanted < .02 {
		return 0, fmt.Errorf("choose a valid %s filter value", f.Kind)
	}
	switch f.Kind {
	case "time":
		return int(math.Trunc(wanted * 1000)), nil
	case "maximum":
		return int(extraTicks(wanted)), nil
	case "release":
		return int(wanted), nil
	default:
		return int(math.Round(wanted * 5)), nil
	}
}

// EditInjectionFilter stages a complete file without serial I/O. Unchanged
// displayed values retain their original words, including rounded timer words.
func EditInjectionFilter(data []byte, desired InjectionFilterChanges) ([]byte, error) {
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	before, e := ReadInjectionFilter(doc, nil)
	if e != nil {
		return nil, e
	}
	if len(desired) == 0 || len(desired) > len(filterFields) {
		return nil, fmt.Errorf("choose injection filter changes")
	}
	values := documentValues(doc)
	changes := map[string]string{}
	axis := make([]int, 12)
	axisChanged := map[int]bool{}
	for i := range axis {
		axis[i], _ = strconv.Atoi(values[fmt.Sprintf("Sez0003.Prt0001%d", i)])
	}
	for id, wanted := range desired {
		found := false
		for _, f := range filterFields {
			if f.ID == id {
				found = true
				if wanted == filterDisplay(f, before) {
					break
				}
				raw, e := filterRaw(f, wanted)
				if e != nil {
					return nil, e
				}
				if strconv.Itoa(raw) != values[f.Key] {
					changes[f.Key] = strconv.Itoa(raw)
					if f.Kind == "time" {
						axis[f.Row] = raw
						axisChanged[f.Row] = true
					}
				}
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown injection filter value %q", id)
		}
	}
	for i := range axisChanged {
		if i > 0 && axis[i] <= axis[i-1] || i < 11 && axis[i] >= axis[i+1] {
			return nil, fmt.Errorf("filter time headings must increase after storage")
		}
	}
	if len(changes) == 0 {
		return append([]byte(nil), data...), nil
	}
	changes["Generale.Ufficiale"] = "0"
	for i := range doc {
		for j := range doc[i].Entries {
			entry := &doc[i].Entries[j]
			key := doc[i].Name + "." + entry.Key
			if value, ok := changes[key]; ok {
				entry.Value = value
				delete(changes, key)
			}
		}
	}
	if len(changes) > 0 {
		return nil, fmt.Errorf("injection filter fields are missing")
	}
	return EncodeDocument(doc)
}

// describeInjectionFilter adds native-scaled review without imposing editor
// ranges on raw backup restoration (custom original words must remain restorable).
func describeInjectionFilter(d *Difference, key string, before, after InjectionFilter, valid bool) bool {
	for _, f := range filterFields {
		if f.Key == key {
			d.Supported = d.Supported && valid
			if !valid {
				d.Detail = "Injection filter values require a complete matching read and supported profile."
				return true
			}
			switch f.Kind {
			case "cell":
				d.Label = fmt.Sprintf("Petrol filter · %d rpm · %.3f ms", after.RPM[f.Column], after.TimeMS[f.Row])
			case "time":
				d.Label = fmt.Sprintf("Petrol filter time heading %d", f.Row+1)
			case "release":
				d.Label = fmt.Sprintf("Petrol filter release · %d rpm", after.RPM[f.Row])
			default:
				d.Label = "Petrol filter maximum injection time"
			}
			format := func(v InjectionFilter) string {
				n := filterDisplay(f, v)
				switch f.Kind {
				case "time":
					return fmt.Sprintf("%.3f ms", n)
				case "maximum":
					return fmt.Sprintf("%.2f ms", n)
				default:
					return strconv.FormatFloat(n, 'f', -1, 64)
				}
			}
			d.Before, d.After = format(before), format(after)
			if d.Before == d.After {
				d.Detail = "Stored timer word changes."
			}
			return true
		}
	}
	return false
}
func injectionFilterKey(key string) bool {
	for _, f := range filterFields {
		if key == f.Key {
			return true
		}
	}
	return false
}
