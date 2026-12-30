package config

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestGasTemperatureModeRawChangesMatchCompleteNativeTransitions(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/gas_changeover_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var proof struct {
		SHA   string `json:"exe_sha256"`
		Cases []struct {
			Selector        int
			Enabled         bool
			Inputs, Changes map[string]string
		}
	}
	if e = json.Unmarshal(b, &proof); e != nil || proof.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(proof.Cases) != 42 {
		t.Fatal("incomplete native transition proof", e)
	}
	for _, c := range proof.Cases {
		before := map[string]string{}
		for k, v := range c.Inputs {
			before[k] = v
		}
		changes, e := gasTemperatureModeRawChanges(c.Inputs, c.Enabled)
		if e != nil || !reflect.DeepEqual(changes, c.Changes) {
			t.Fatal("native conversion mismatch", c.Selector, c.Enabled, changes, c.Changes, e)
		}
		if !reflect.DeepEqual(before, c.Inputs) {
			t.Fatal("conversion mutated input snapshot")
		}
		noop, e := gasTemperatureModeRawChanges(c.Inputs, !c.Enabled)
		if e != nil || len(noop) != 0 {
			t.Fatal("same-state request re-quantized custom values", e)
		}
	}
}

func TestGasTemperatureChangeoverStageLoadReturnAndEvidence(t *testing.T) {
	t.Parallel()
	before, source := sensorLiveFixture(t, 0)
	enabled := true
	target, e := EditGasTemperatureChangeover(before.Data, &enabled, nil)
	if e != nil {
		t.Fatal(e)
	}
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	for _, w := range plan.Writes {
		switch w.Record {
		case 3, 53, 117, 81, 92, 47:
		default:
			t.Fatal("unexpected dependent write", w.Record)
		}
		source[w.Query], e = w.ApplyToRead(source[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	after := restoreReadback(t, source)
	got, e := ReadGasTemperatureChangeover(mustDoc(t, after.Data), after.Reads)
	if e != nil || !got.Enabled {
		t.Fatal("mode did not load", got, e)
	}
	cmp, e := CompareConfigurations(after.Data, target)
	if e != nil || len(cmp.Differences) > 0 {
		t.Fatal("readback differs", cmp, e)
	}
	if _, e := PlanRestore(after, before.Data); e != nil {
		t.Fatal("original unquantized backup cannot be restored", e)
	}
	for _, q := range []Query{{3, -1, -1, true}, {134, -1, -1, false}, {121, -1, -1, false}, {117, -1, -1, false}, {81, -1, -1, true}, {92, -1, -1, true}, {47, -1, -1, true}} {
		for _, bad := range []string{"missing", "short", "extra", "stale"} {
			current := Readback{Data: before.Data, Reads: append([]ReadResult(nil), before.Reads...)}
			for i := range current.Reads {
				r := &current.Reads[i]
				if r.Query != q {
					continue
				}
				r.Data = bytes.Clone(r.Data)
				switch bad {
				case "missing":
					r.Available = false
				case "short":
					r.Data = r.Data[:len(r.Data)-1]
				case "extra":
					r.Data = append(r.Data, 0)
				case "stale":
					r.Data[0] ^= 1
				}
			}
			if _, e := PlanRestore(current, target); e == nil {
				t.Fatal("incomplete evidence allowed compound load", q, bad)
			}
		}
	}
}
func TestGasTemperatureChangeoverThresholdAndRawNoops(t *testing.T) {
	t.Parallel()
	before, _ := sensorLiveFixture(t, 0)
	enabled, disabled := true, false
	untouched, e := EditGasTemperatureChangeover(before.Data, &disabled, nil)
	if e != nil || !bytes.Equal(untouched, before.Data) {
		t.Fatal("disabled no-op changed file", e)
	}
	want := 21
	target, e := EditGasTemperatureChangeover(before.Data, &enabled, &want)
	if e != nil {
		t.Fatal(e)
	}
	got, e := ReadGasTemperatureChangeover(mustDoc(t, target), nil)
	if e != nil || !got.Enabled {
		t.Fatal(e)
	}
	expected := got.Temperature.Options[want+40]
	if got.Temperature.Raw != uint16(expected.Raw) {
		t.Fatal("threshold encoding differs")
	}
	same := got.Temperature.Celsius
	noop, e := EditGasTemperatureChangeover(target, &enabled, &same)
	if e != nil || !bytes.Equal(noop, target) {
		t.Fatal("untouched quantized value changed", e)
	}
	for _, n := range []int{-41, 121} {
		if _, e := EditGasTemperatureChangeover(before.Data, &enabled, &n); e == nil {
			t.Fatal("invalid threshold accepted")
		}
	}
	if _, e := EditGasTemperatureChangeover(before.Data, &disabled, &want); e == nil {
		t.Fatal("inactive threshold accepted")
	}
	settings, e := ReadChangeoverSetup(mustDoc(t, before.Data), nil)
	if e != nil {
		t.Fatal(e)
	}
	combined, e := EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: settings.Speed, Delay: settings.Delay, GasTemperatureEnabled: &enabled, GasTemperatureCelsius: &want})
	if e != nil || !bytes.Equal(combined, target) {
		t.Fatal("changeover workflow does not include gas setting", e)
	}
}

func TestGasTemperatureThresholdCannotBeSkippedDuringOtherChanges(t *testing.T) {
	t.Parallel()
	before, _ := sensorLiveFixture(t, 0)
	enabled, wanted := true, 21
	target, e := EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: 1700, Delay: 20, GasTemperatureEnabled: &enabled, GasTemperatureCelsius: &wanted})
	if e != nil {
		t.Fatal(e)
	}
	// Both a flag transition and a threshold-only edit must fail as a whole when
	// the requested threshold is unavailable; the speed must not load alone.
	for _, mode := range []bool{false, true} {
		current, source := sensorLiveFixture(t, 0)
		if mode {
			data, e := EditGasTemperatureChangeover(before.Data, &enabled, nil)
			if e != nil {
				t.Fatal(e)
			}
			plan, e := PlanRestore(current, data)
			if e != nil {
				t.Fatal(e)
			}
			for _, w := range plan.Writes {
				source[w.Query], e = w.ApplyToRead(source[w.Query])
				if e != nil {
					t.Fatal(e)
				}
			}
			current = restoreReadback(t, source)
		}
		for i := range current.Reads {
			if current.Reads[i].Query == (Query{117, -1, -1, false}) {
				current.Reads[i].Available = false
			}
		}
		if _, e = PlanRestore(current, target); e == nil {
			t.Fatal("unavailable threshold was skipped", mode)
		}
	}
}
