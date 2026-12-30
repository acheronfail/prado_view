package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
)

func calibrationSettingsFixture(t *testing.T) (Readback, restoreFixtureSource) {
	_, s := sensorLiveFixture(t, 0)
	for q, data := range map[Query][]byte{{150, -1, -1, false}: {32, 3}, {144, -1, -1, false}: {67}, {145, -1, -1, true}: {78, 0, 37, 0}, {147, -1, -1, false}: {39, 0}, {151, -1, -1, true}: {1, 5, 2}} {
		s[q] = data
	}
	delete(s, Query{122, -1, -1, false})
	for row := 0; row < 8; row++ {
		data := make([]byte, 4)
		binary.LittleEndian.PutUint16(data, uint16(977+row*39))
		binary.LittleEndian.PutUint16(data[2:], uint16(1100+row*41))
		s[Query{143, row, -1, true}] = data
	}
	return restoreReadback(t, s), s
}
func TestCalibrationSettingsNativeCodecsAndSensorCurves(t *testing.T) {
	t.Parallel()
	data, e := os.ReadFile("../../research/calibration_setup_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var proof struct {
		SHA     string `json:"exe_sha256"`
		Generic []struct {
			Control string
			Cases   [][]json.RawMessage
		}
		Tolerance   [][]json.RawMessage
		Temperature []struct {
			Gas      int `json:"gas_code"`
			Cases    [][4]float64
			Readings [][3]float64 `json:"raw_readings"`
		} `json:"temperature_profiles"`
		Default []struct {
			Flag1, Column int
			Cases         [][4]float64
		} `json:"default_time"`
	}
	if e = json.Unmarshal(data, &proof); e != nil || proof.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(proof.Generic) != 9 || len(proof.Tolerance) != 50 || len(proof.Temperature) != 3 || len(proof.Default) != 6 {
		t.Fatal("incomplete native proof", e)
	}
	before, _ := calibrationSettingsFixture(t)
	v := documentValues(mustDoc(t, before.Data))
	ids := map[string]string{"EditGiriAutotaratura": "rpm", "EditTempTaratura": "temperature", "EditScartoMinAlMin": "offset", "EditSafetyTime": "safety_time", "EditDeltaK": "delta_k", "EditNumControlli": "checks", "EditNumControlliOk": "ok_checks"}
	check := func(id string, rows [][]json.RawMessage) {
		t.Helper()
		var f calibrationSetting
		for _, candidate := range calibrationSettings {
			if candidate.ID == id {
				f = candidate
			}
		}
		for _, row := range rows {
			if len(row) != 4 {
				t.Fatal("native case shape")
			}
			var wanted, display float64
			var wire struct{ Record, Width, Value int }
			if e = json.Unmarshal(row[0], &wanted); e != nil {
				t.Fatal(e)
			}
			if e = json.Unmarshal(row[1], &wire); e != nil {
				t.Fatal(e)
			}
			if e = json.Unmarshal(row[3], &display); e != nil {
				t.Fatal(e)
			}
			raw, e := calibrationRaw(f, wanted, v)
			if e != nil || raw != wire.Value || int(f.Query.Record) != wire.Record || f.Width != wire.Width {
				t.Fatal("native encoder", id, wanted, raw, wire, e)
			}
			actual, e := calibrationValue(f, raw, v)
			if e != nil || math.Abs(actual-display) > 1e-9 {
				t.Fatal("native display", id, wanted, actual, display, e)
			}
		}
	}
	for _, profile := range proof.Generic {
		if id, ok := ids[profile.Control]; ok {
			check(id, profile.Cases)
		}
	}
	check("tolerance", proof.Tolerance)
	for _, profile := range proof.Temperature {
		if len(profile.Cases) != 61 {
			t.Fatal("incomplete temperature domain")
		}
		values := map[string]string{}
		for k, x := range v {
			values[k] = x
		}
		values["Temperatura.TipoSensoreTemperaturaGas"] = fmt.Sprint(profile.Gas << 5)
		if len(profile.Readings) != 256 {
			t.Fatal("incomplete raw temperature read domain")
		}
		for _, row := range profile.Readings {
			actual, e := calibrationValue(calibrationSettings[1], int(row[0]), values)
			if e != nil || actual != row[2] {
				t.Fatal("raw temperature display", profile.Gas, row, actual, e)
			}
		}
		for _, row := range profile.Cases {
			f := calibrationSettings[1]
			raw, e := calibrationRaw(f, row[0], values)
			if e != nil || raw != int(row[1]) {
				t.Fatal("temperature encode", profile.Gas, row, raw, e)
			}
			actual, e := calibrationValue(f, raw, values)
			if e != nil || actual != row[3] {
				t.Fatal("temperature display", profile.Gas, row, actual, e)
			}
		}
	}
	for _, profile := range proof.Default {
		expected := 0
		if profile.Flag1&2 != 0 {
			expected = 1
		}
		if profile.Column != expected || len(profile.Cases) != 901 {
			t.Fatal("fuel column/domain")
		}
		for _, row := range profile.Cases {
			if extraTicks(row[0]) != uint16(row[1]) || math.Abs(extraMilliseconds(uint16(row[1]))-row[3]) > 1e-9 {
				t.Fatal("default injection codec", row)
			}
		}
	}
}

func TestCalibrationSettingsStagedCompoundReviewAndBackupReturn(t *testing.T) {
	t.Parallel()
	before, s := calibrationSettingsFixture(t)
	view, e := ReadCalibrationSettings(mustDoc(t, before.Data), before.Reads)
	if e != nil || len(view.Parameters) != 7 || view.DefaultTime == nil || view.DefaultTime.Uniform != nil {
		t.Fatal("live settings", view, e)
	}
	desired := CalibrationSettingsChanges{"rpm": 2500, "temperature": 46, "tolerance": .24, "offset": .1, "delta_k": 2, "checks": 7, "ok_checks": 3, "default_gas_ms": 3.25}
	target, e := EditCalibrationSettings(before.Data, desired)
	if e != nil {
		t.Fatal(e)
	}
	cmp, e := CompareRestoreConfigurations(before.Data, target, before.Reads)
	if e != nil || !cmp.CanRestore {
		t.Fatal(cmp, e)
	}
	labels := map[string]bool{}
	for _, d := range cmp.Differences {
		labels[d.Label] = true
	}
	for _, name := range []string{"Calibration speed", "Minimum water temperature", "Petrol timing tolerance", "K adjustment step", "Tolerance checks", "Successful tolerance checks", "Default gas injection · LPG · point 8"} {
		if !labels[name] {
			t.Fatal("missing named review", name)
		}
	}
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	untouched := map[Query][]byte{}
	for q, data := range s {
		untouched[q] = bytes.Clone(data)
	}
	for _, w := range plan.Writes {
		s[w.Query], e = w.ApplyToRead(s[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	for row := 0; row < 8; row++ {
		q := Query{143, row, -1, true}
		if !bytes.Equal(s[q][2:], untouched[q][2:]) || binary.LittleEndian.Uint16(s[q]) != extraTicks(3.25) {
			t.Fatal("default time changed unselected column", row)
		}
	}
	if !bytes.Equal(s[Query{145, -1, -1, true}][2:], untouched[Query{145, -1, -1, true}][2:]) {
		t.Fatal("tolerance sibling changed")
	}
	after := restoreReadback(t, s)
	actual, e := ReadCalibrationSettings(mustDoc(t, after.Data), after.Reads)
	if e != nil {
		t.Fatal(e)
	}
	for _, p := range actual.Parameters {
		if p.ID == "temperature" && p.Value != 47 {
			t.Fatal("stored temperature preview disagrees", p)
		}
	}
	back, e := PlanRestore(after, before.Data)
	if e != nil {
		t.Fatal("backup return", e)
	}
	for _, w := range back.Writes {
		s[w.Query], e = w.ApplyToRead(s[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	returned := restoreReadback(t, s)
	cmp, e = CompareConfigurations(returned.Data, before.Data)
	if e != nil || len(cmp.Differences) > 0 {
		t.Fatal("original differs", cmp, e)
	}
}

func TestCalibrationSettingsNoOpsBoundsAndUnavailableWrites(t *testing.T) {
	t.Parallel()
	before, s := calibrationSettingsFixture(t)
	view, e := ReadCalibrationSettings(mustDoc(t, before.Data), nil)
	if e != nil {
		t.Fatal(e)
	}
	desired := CalibrationSettingsChanges{}
	for _, p := range view.Parameters {
		desired[p.ID] = p.Value
	}
	same, e := EditCalibrationSettings(before.Data, desired)
	if e != nil || !bytes.Equal(same, before.Data) {
		t.Fatal("raw no-op changed", e)
	}
	for _, bad := range []CalibrationSettingsChanges{{}, {"unknown": 1}, {"rpm": 3501}, {"rpm": 500.5}, {"temperature": 19}, {"temperature": 80.5}, {"tolerance": 0}, {"offset": .01}, {"safety_time": 4}, {"delta_k": 3}, {"checks": 0}, {"ok_checks": 11}, {"default_gas_ms": .99}, {"default_gas_ms": 10.01}, {"default_gas_ms": 3.251}, {"rpm": math.NaN()}} {
		if _, e := EditCalibrationSettings(before.Data, bad); e == nil {
			t.Fatal("invalid setting", bad)
		}
	}
	for _, body := range []string{`null`, `{}`, `{"rpm":null}`, `{"rpm":"2500"}`} {
		var changes CalibrationSettingsChanges
		if json.Unmarshal([]byte(body), &changes) == nil {
			t.Fatal("bad JSON", body)
		}
	}
	// A negative122 response must not silently omit a requested safety-time write.
	target, e := EditCalibrationSettings(before.Data, CalibrationSettingsChanges{"safety_time": 10, "rpm": 2500})
	if e != nil {
		t.Fatal(e)
	}
	cmp, e := CompareRestoreConfigurations(before.Data, target, before.Reads)
	if e != nil || cmp.CanRestore || cmp.Blocked == 0 {
		t.Fatal("partial calibration restore admitted", cmp, e)
	}
	// Default time requires all eight actual row replies and the timer clock.
	target, e = EditCalibrationSettings(before.Data, CalibrationSettingsChanges{"default_gas_ms": 3.25})
	if e != nil {
		t.Fatal(e)
	}
	for _, q := range []Query{{143, 7, -1, true}, {121, -1, -1, false}, {134, -1, -1, false}} {
		reads := append([]ReadResult{}, before.Reads...)
		for i := range reads {
			if reads[i].Query == q {
				reads[i].Available = false
			}
		}
		cmp, e := CompareRestoreConfigurations(before.Data, target, reads)
		if e != nil || cmp.CanRestore || cmp.Blocked == 0 {
			t.Fatal("missing dependency admitted", q, cmp, e)
		}
	}
	// Native UI's rounded default value must not re-encode a custom uniform word.
	for row := 0; row < 8; row++ {
		binary.LittleEndian.PutUint16(s[Query{143, row, -1, true}], 1001)
	}
	custom := restoreReadback(t, s)
	v, e := ReadCalibrationSettings(mustDoc(t, custom.Data), nil)
	if e != nil || v.DefaultTime.Uniform == nil {
		t.Fatal(e)
	}
	same, e = EditCalibrationSettings(custom.Data, CalibrationSettingsChanges{"default_gas_ms": *v.DefaultTime.Uniform})
	if e != nil || !bytes.Equal(same, custom.Data) {
		t.Fatal("rounded default no-op changed", e)
	}
}
