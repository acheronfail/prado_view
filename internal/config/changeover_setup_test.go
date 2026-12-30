package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func changeoverSetupFixture(t *testing.T, selector uint16) (Readback, restoreFixtureSource) {
	t.Helper()
	_, source := sensorLiveFixture(t, selector)
	source[Query{16, -1, -1, false}] = []byte{64, 6}
	source[Query{17, -1, -1, false}] = []byte{30}
	source[Query{15, -1, -1, false}] = []byte{117}
	return restoreReadback(t, source), source
}
func TestChangeoverOptionsMatch483NativeEngineeringDispatchCases(t *testing.T) {
	t.Parallel()
	data, e := os.ReadFile("../../research/changeover_temperature_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var fixture struct {
		SHA   string `json:"exe_sha256"`
		Cases []struct {
			Gas       byte `json:"gas_code"`
			Requested int  `json:"requested_c"`
			Raw       byte
			Actual    int `json:"actual_c"`
		}
	}
	if e = json.Unmarshal(data, &fixture); e != nil {
		t.Fatal(e)
	}
	if fixture.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(fixture.Cases) != 483 {
		t.Fatal("native changeover evidence mismatch")
	}
	for reducer := uint16(0); reducer < 7; reducer++ {
		for gas := uint16(0); gas < 3; gas++ {
			before, _ := changeoverSetupFixture(t, reducer|gas<<5)
			doc, _ := OpenDocument(before.Data)
			setup, e := ReadChangeoverSetup(doc, before.Reads)
			if e != nil || setup.Temperature == nil || len(setup.Temperature.Options) != 161 {
				t.Fatal("selected changeover options missing", reducer, gas, e)
			}
			n := 0
			for _, sample := range fixture.Cases {
				if uint16(sample.Gas) != gas {
					continue
				}
				option := setup.Temperature.Options[sample.Requested+40]
				if option.Celsius != sample.Requested || option.Raw != sample.Raw || option.Actual != sample.Actual {
					t.Fatal("changeover option differs from native dispatch", reducer, gas, sample, option)
				}
				n++
			}
			if n != 161 {
				t.Fatal("incomplete native gas-curve coverage")
			}
		}
	}
}
func TestChangeoverSetupStagesSelectedCurveAndPreservesRawNoOp(t *testing.T) {
	t.Parallel()
	for reducer := uint16(0); reducer < 7; reducer++ {
		for gas := uint16(0); gas < 3; gas++ {
			selector := reducer | gas<<5
			t.Run(fmt.Sprint(selector), func(t *testing.T) {
				before, source := changeoverSetupFixture(t, selector)
				doc, _ := OpenDocument(before.Data)
				setup, e := ReadChangeoverSetup(doc, before.Reads)
				if e != nil {
					t.Fatal(e)
				}
				same, e := EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: 1600, Delay: 30, Temperature: &setup.Temperature.Celsius})
				if e != nil || !bytes.Equal(same, before.Data) {
					t.Fatal("current temperature re-encoded a custom raw byte", e)
				}
				target, e := EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: 1600, Delay: 31, Temperature: ptrInt(80)})
				if e != nil {
					t.Fatal(e)
				}
				plan, e := PlanRestore(before, target)
				if e != nil {
					t.Fatal(e)
				}
				if len(plan.Writes) != 3 || plan.Writes[0].Record != 15 || plan.Writes[1].Record != 17 || plan.Writes[2].Record != 53 {
					t.Fatal("unexpected staged changeover operations", plan.Writes)
				}
				for _, w := range plan.Writes {
					source[w.Query], e = w.ApplyToRead(source[w.Query])
					if e != nil {
						t.Fatal(e)
					}
				}
				after := restoreReadback(t, source)
				cmp, e := CompareRestoreConfigurations(after.Data, target, after.Reads)
				if e != nil || len(cmp.Differences) != 0 {
					t.Fatal("selected changeover readback differs", cmp, e)
				}
				for i := 0; i < 12; i++ {
					if source[Query{158, -1, -1, true}][i] != byte(int8(i-6)) {
						t.Fatal("changeover edit altered bank correction")
					}
				}
				changed := append([]ReadResult(nil), before.Reads...)
				for i := range changed {
					if changed[i].Query == (Query{134, -1, -1, false}) {
						changed[i].Data = []byte{255, 0}
					}
				}
				if _, e := ReadChangeoverSetup(doc, changed); e == nil {
					t.Fatal("changed sensor evidence was accepted")
				}
			})
		}
	}
}
func TestChangeoverDraftBoundsAndUnknownProfiles(t *testing.T) {
	t.Parallel()
	before, _ := changeoverSetupFixture(t, 0)
	for _, edit := range []ChangeoverEdit{{Speed: 399, Delay: 30}, {Speed: 1601, Delay: 251}, {Speed: 1600, Delay: 30, Temperature: ptrInt(-41)}, {Speed: 1600, Delay: 30, Temperature: ptrInt(121)}} {
		if _, e := EditChangeoverSetup(before.Data, edit); e == nil {
			t.Fatal("invalid changeover draft accepted", edit)
		}
	}
	data := mutateConfiguration(t, before.Data, "Temperatura", "TipoSensoreTemperaturaGas", "255")
	if _, e := EditChangeoverSetup(data, ChangeoverEdit{Speed: 1600, Delay: 31}); e == nil {
		t.Fatal("unknown curve accepted")
	}
}
