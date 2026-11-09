package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type MapAxisChanges map[string]float64

func (out *MapAxisChanges) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if e := json.Unmarshal(data, &raw); e != nil {
		return e
	}
	if len(raw) == 0 {
		return fmt.Errorf("choose axis points")
	}
	values := MapAxisChanges{}
	for id, b := range raw {
		if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
			return fmt.Errorf("choose numeric axis points")
		}
		var n float64
		if e := json.Unmarshal(b, &n); e != nil {
			return e
		}
		values[id] = n
	}
	*out = values
	return nil
}
func mapAxisKey(key string) bool {
	return strings.HasPrefix(key, "RiferimentiGiriK.RifGiriK") || strings.HasPrefix(key, "RiferimentiTempiK.RifTempiK")
}

// Validate raw evidence independently of editor constraints: original complete
// backups may contain custom axes, which must remain exactly restorable.
func mapAxisEvidence(doc Document, reads []ReadResult) error {
	v := documentValues(doc)
	f1, e1 := strconv.ParseUint(v["Generale.Flag1"], 10, 16)
	f2, e2 := strconv.ParseUint(v["Generale.Flag2"], 10, 16)
	if e1 != nil || e2 != nil || !ordinaryFlag1(f1) || !ordinaryFlag2(f2) || v["Generale.Centralina"] != "MODELLO_2568D" || v["MappaCoefficientiK.NumeroRighe"] != "12" || v["MappaCoefficientiK.NumeroColonne"] != "12" {
		return fmt.Errorf("map-axis profile is not supported")
	}
	rr := restoreReads(reads)
	if reads != nil {
		flags, clock := rr[Query{3, -1, -1, true}], rr[Query{121, -1, -1, false}]
		if !flags.Available || len(flags.Data) != 4 || uint64(binary.LittleEndian.Uint16(flags.Data))&^uint64(0x1800) != f1&^uint64(0x1800) || uint64(binary.LittleEndian.Uint16(flags.Data[2:])) != f2 || !clock.Available || len(clock.Data) != 2 || binary.LittleEndian.Uint16(clock.Data) != 2560 {
			return fmt.Errorf("map-axis profile evidence changed")
		}
	}
	for _, axis := range []struct {
		section, key string
		record       uint16
	}{{"RiferimentiGiriK", "RifGiriK", 61}, {"RiferimentiTempiK", "RifTempiK", 55}} {
		q := Query{axis.record, -1, -1, true}
		read := rr[q]
		if reads != nil && (!read.Available || len(read.Data) != 24) {
			return fmt.Errorf("map axes require complete matching reads")
		}
		for i := 0; i < 12; i++ {
			n, e := strconv.Atoi(v[fmt.Sprintf("%s.%s%d", axis.section, axis.key, i)])
			if e != nil || n < 0 || n > 65535 {
				return fmt.Errorf("invalid map-axis value")
			}
			if reads != nil && int(binary.LittleEndian.Uint16(read.Data[i*2:])) != n {
				return fmt.Errorf("map-axis evidence changed")
			}
		}
	}
	return nil
}
func EditMapAxes(data []byte, changes MapAxisChanges) ([]byte, error) {
	if len(changes) == 0 || len(changes) > 26 {
		return nil, fmt.Errorf("choose map-axis points")
	}
	doc, e := OpenDocument(data)
	if e != nil {
		return nil, e
	}
	if e = mapAxisEvidence(doc, nil); e != nil {
		return nil, e
	}
	grid, e := ReadCalibrationMap(doc, nil)
	if e != nil || !grid.Editable {
		return nil, fmt.Errorf("map-axis editing is unavailable for this configuration")
	}
	rpm := append([]int(nil), grid.RPM...)
	times := append([]int(nil), grid.PetrolRaw...)
	values := map[string]string{}
	if maximum, ok := changes["rpm_max"]; ok {
		if !validAxisMaximum(maximum, 200, 8000) {
			return nil, fmt.Errorf("choose a whole maximum RPM from 200 to 8000")
		}
		for i, n := range interpolateRPM(int(maximum)) {
			rpm[i] = n
			values[fmt.Sprintf("RiferimentiGiriK.RifGiriK%d", i)] = strconv.Itoa(n)
		}
	}
	if maximum, ok := changes["time_max"]; ok {
		if !validAxisMaximum(maximum, 5, 30) {
			return nil, fmt.Errorf("choose a whole maximum time from 5 to 30 ms")
		}
		for i, n := range interpolateTime(int(maximum)) {
			raw := mapAxisTimeWord(n)
			times[i] = raw
			values[fmt.Sprintf("RiferimentiTempiK.RifTempiK%d", i)] = strconv.Itoa(raw)
		}
	}
	for id, n := range changes {
		if id == "rpm_max" || id == "time_max" {
			continue
		}
		found := false
		for i := 0; i < 12; i++ {
			if id == fmt.Sprintf("rpm:%d", i) {
				found = true
				if n == float64(rpm[i]) {
					continue
				}
				if math.IsNaN(n) || math.IsInf(n, 0) || n != math.Trunc(n) || n < 200 || n > 8000 {
					return nil, fmt.Errorf("choose whole RPM points from 200 to 8000")
				}
				rpm[i] = int(n)
				values[fmt.Sprintf("RiferimentiGiriK.RifGiriK%d", i)] = strconv.Itoa(int(n))
			}
			if id == fmt.Sprintf("time:%d", i) {
				found = true
				if n == math.Round(float64(times[i])*0.00256*100)/100 {
					continue
				}
				if math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || n > 30 || math.Abs(n*100-math.Round(n*100)) > 1e-8 {
					return nil, fmt.Errorf("choose time points from 0 to 30 ms in 0.01 ms steps")
				}
				raw := mapAxisTimeWord(n)
				times[i] = raw
				values[fmt.Sprintf("RiferimentiTempiK.RifTempiK%d", i)] = strconv.Itoa(raw)
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown map-axis point %q", id)
		}
	}
	for i := 1; i < 12; i++ {
		if rpm[i] <= rpm[i-1] || times[i] <= times[i-1] {
			return nil, fmt.Errorf("map-axis points must increase after storage")
		}
	}
	original := documentValues(doc)
	for key, value := range values {
		if original[key] == value {
			delete(values, key)
		}
	}
	if len(values) == 0 {
		return bytes.Clone(data), nil
	}
	values["Generale.Ufficiale"] = "0"
	for i := range doc {
		for j := range doc[i].Entries {
			entry := &doc[i].Entries[j]
			key := doc[i].Name + "." + entry.Key
			if n, ok := values[key]; ok {
				entry.Value = n
				delete(values, key)
			}
		}
	}
	if len(values) > 0 {
		return nil, fmt.Errorf("map-axis fields are missing")
	}
	return EncodeDocument(doc)
}

func describeMapAxis(d *Difference, key string, av, bv map[string]string) {
	for _, axis := range []struct{ prefix, label, unit string }{{"RiferimentiGiriK.RifGiriK", "Map RPM axis", "rpm"}, {"RiferimentiTempiK.RifTempiK", "Map injection-time axis", "ms"}} {
		if !strings.HasPrefix(key, axis.prefix) {
			continue
		}
		index, e := strconv.Atoi(strings.TrimPrefix(key, axis.prefix))
		if e != nil || index < 0 || index >= 12 {
			return
		}
		d.Label = fmt.Sprintf("%s · point %d", axis.label, index+1)
		before, be := strconv.Atoi(av[key])
		after, ae := strconv.Atoi(bv[key])
		if be != nil || ae != nil {
			return
		}
		if axis.unit == "ms" {
			d.Before = fmt.Sprintf("%.5f ms", float64(before)*0.00256)
			d.After = fmt.Sprintf("%.5f ms", float64(after)*0.00256)
		} else {
			d.Before = fmt.Sprintf("%d rpm", before)
			d.After = fmt.Sprintf("%d rpm", after)
		}
	}
}

func mapAxisTimeWord(ms float64) int { return int(math.Floor(ms/0.00256 + 0.5)) }

// AEB divides the maximum by twelve, fills eleven successive points from zero,
// and assigns the exact maximum last. RPM uses integer division; time passes
// through the numeric widget's 0.01 ms assignment before wire conversion.
func interpolateRPM(maximum int) [12]int {
	var points [12]int
	step := maximum / 12
	for i := 0; i < 11; i++ {
		points[i] = (i + 1) * step
	}
	points[11] = maximum
	return points
}
func interpolateTime(maximum int) [12]float64 {
	var points [12]float64
	step, total := float64(maximum)/12, 0.0
	for i := 0; i < 11; i++ {
		total += step
		points[i] = math.Floor(total*100+0.5) / 100
	}
	points[11] = float64(maximum)
	return points
}
func validAxisMaximum(value float64, min, max int) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value == math.Trunc(value) && value >= float64(min) && value <= float64(max)
}
