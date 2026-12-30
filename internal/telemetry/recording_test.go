package telemetry

import (
	"encoding/json"
	"testing"
	"time"
)

func TestRecordingActionDiscriminator(t *testing.T) {
	if a, err := RecordingAction([]byte(`{"timebase":2560}`)); err != nil || a != nil {
		t.Fatal(a, err)
	}
	a := InjectorAction{Kind: "injector_action", Time: time.Now().UTC(), Operation: "close", Result: "unverified", Error: "no response"}
	b, _ := json.Marshal(a)
	got, err := RecordingAction(b)
	if err != nil || got.Error != a.Error || got.Operation != "close" {
		t.Fatal(got, err)
	}
	for _, bad := range []string{`{`, `{"kind":"unknown"}`, `{"kind":"injector_action"}`, `{"kind":"injector_action","time":"2026-11-09T00:00:00Z","operation":"clear","result":"verified"}`, `{"kind":"injector_action","time":"2026-11-09T00:00:00Z","operation":"start","result":"maybe"}`, `{"kind":"injector_action","time":"2026-11-09T00:00:00Z","operation":"start","result":"verified","requested_mask":1024}`} {
		if _, err := RecordingAction([]byte(bad)); err == nil {
			t.Fatal("accepted invalid action", bad)
		}
	}
}

func TestDiagnosisActionRecomputesBeforeAfter(t *testing.T) {
	p := Parameter{Record: 29, Vector: true, Time: time.Now().UTC(), Hex: "0400000000"}
	d, err := DecodeDiagnosis([]Parameter{p})
	if err != nil {
		t.Fatal(err)
	}
	d.Faults = nil
	a := ECUAction{Kind: "diagnosis_action", Time: p.Time, Operation: "clear_faults", Result: "verified", Before: d, After: d}
	b, _ := json.Marshal(a)
	v, err := RecordingAction(b)
	if err != nil || len(v.Before.Faults) != 1 || len(v.After.Faults) != 1 {
		t.Fatal(v, err)
	}
	a.After.Parameters[0].Hex = "00"
	b, _ = json.Marshal(a)
	if _, err = RecordingAction(b); err == nil {
		t.Fatal("accepted malformed fault evidence")
	}
}
