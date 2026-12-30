package config

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/acheronfail/prado_view/internal/protocol"
)

func TestPreInjectionComponentRestoreSelectedCurvesAndFreshReadback(t *testing.T) {
	t.Parallel()
	_, source := restoreFixture(t)
	for reducer := uint16(0); reducer < 7; reducer++ {
		for gas := uint16(0); gas < 3; gas++ {
			selector := reducer | gas<<5
			t.Run(fmt.Sprint(selector), func(t *testing.T) {
				source[Query{134, -1, -1, false}] = []byte{byte(selector), 0}
				source[preInjectionTemperatureQuery] = []byte{141, 0}
				before := restoreReadback(t, source)
				doc, _ := OpenDocument(before.Data)
				v := documentValues(doc)
				targetValue := "0"
				if v[preInjectionTemperatureKey] == "0" {
					targetValue = "20"
				}
				target := mutateConfiguration(t, before.Data, "PRERISCALDAMENTO_ADVANCED", "TemperaturaGas11", targetValue)
				plan, e := PlanRestore(before, target)
				if e != nil {
					t.Fatal(e)
				}
				if len(plan.Writes) != 1 {
					t.Fatal("unexpected component restore plan", plan.Writes)
				}
				w := plan.Writes[0]
				if w.Query != preInjectionTemperatureQuery || w.Vector || w.Row != 11 || len(w.Data) != 2 || !bytes.Equal(w.Before, []byte{141, 0}) {
					t.Fatal("wrong component word layout", w)
				}
				if e := ValidateRestoreWrite(w.ConfigurationWrite); e != nil {
					t.Fatal(e)
				}
				source[w.Query], e = w.ApplyToRead(source[w.Query])
				if e != nil {
					t.Fatal(e)
				}
				after := restoreReadback(t, source)
				cmp, e := CompareRestoreConfigurations(after.Data, target, after.Reads)
				if e != nil || len(cmp.Differences) != 0 {
					t.Fatal("component restore did not round-trip through full export", cmp, e)
				}
			})
		}
	}
}

func TestPreInjectionComponentCapturedFrameAndInvalidRestoreInputs(t *testing.T) {
	t.Parallel()
	_, source := restoreFixture(t)
	source[preInjectionTemperatureQuery] = []byte{195, 0}
	before := restoreReadback(t, source)
	target := mutateConfiguration(t, before.Data, "PRERISCALDAMENTO_ADVANCED", "TemperaturaGas11", "20.0")
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	body, e := protocol.ConfigurationWriteBody(plan.Writes[0].ConfigurationWrite)
	if e != nil {
		t.Fatal(e)
	}
	if got := fmt.Sprintf("%x", protocol.Request(body)); got != "13f10b8d009c" {
		t.Fatal("frame differs from AEB bulk-load capture", got)
	}
	combined := mutateConfiguration(t, target, "Iniezione", "CorrSecondaBancata4", "1")
	ordered, e := PlanRestore(before, combined)
	if e != nil || len(ordered.Writes) != 2 || ordered.Writes[0].Record != 158 || ordered.Writes[1].Record != 241 {
		t.Fatal("component must follow the core configuration phase", ordered, e)
	}
	for _, value := range []string{"-1", "41", "NaN", "Inf", "21", "bad"} {
		target := mutateConfiguration(t, before.Data, "PRERISCALDAMENTO_ADVANCED", "TemperaturaGas11", value)
		if _, e := PlanRestore(before, target); e == nil {
			t.Fatal("unverifiable component value accepted", value)
		}
	}
	stale := Readback{Data: before.Data, Reads: append([]ReadResult(nil), before.Reads...)}
	for i := range stale.Reads {
		if stale.Reads[i].Query == preInjectionTemperatureQuery {
			stale.Reads[i].Data = []byte{141, 0}
		}
	}
	if _, e := PlanRestore(stale, target); e == nil {
		t.Fatal("stale component baseline accepted")
	}
	for _, data := range [][]byte{nil, {141}, {141, 0, 0}} {
		malformed := Readback{Data: before.Data, Reads: append([]ReadResult(nil), before.Reads...)}
		for i := range malformed.Reads {
			if malformed.Reads[i].Query == preInjectionTemperatureQuery {
				malformed.Reads[i].Data = data
			}
		}
		if _, e := PlanRestore(malformed, target); e == nil {
			t.Fatal("malformed available component accepted", data)
		}
	}
	delete(source, preInjectionTemperatureQuery)
	unavailable := restoreReadback(t, source)
	target = mutateConfiguration(t, unavailable.Data, "PRERISCALDAMENTO_ADVANCED", "TemperaturaGas11", "0")
	cmp, e := CompareRestoreConfigurations(unavailable.Data, target, unavailable.Reads)
	if e != nil || cmp.Unavailable != 1 || cmp.CanRestore {
		t.Fatal("unavailable component became writable", cmp, e)
	}
	for _, write := range []protocol.ConfigurationWrite{{Record: 241, Row: 10, Column: -1, Data: []byte{141, 0}}, {Record: 241, Row: 11, Column: -1, Vector: true, Data: []byte{141, 0}}, {Record: 241, Row: 11, Column: -1, Data: []byte{141}}} {
		if ValidateRestoreWrite(write) == nil {
			t.Fatal("unestablished component layout accepted", write)
		}
	}
}
