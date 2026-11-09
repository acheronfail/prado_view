package telemetry

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestEmergencyStartsDecoderMatchesNativeCounterReadback(t *testing.T) {
	raw, e := os.ReadFile("../../research/emergency_starts_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var proof struct {
		SHA   string `json:"exe_sha256"`
		Cases [][]json.RawMessage
	}
	if e = json.Unmarshal(raw, &proof); e != nil || proof.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(proof.Cases) != 2048 {
		t.Fatal("native reset evidence", e)
	}
	for _, row := range proof.Cases {
		var value byte
		if e = json.Unmarshal(row[3], &value); e != nil {
			t.Fatal(e)
		}
		d, e := DecodeDiagnosis([]Parameter{{Record: 29, Vector: true, Hex: "0000000000"}, {Record: 78, Hex: hex.EncodeToString([]byte{value})}})
		if e != nil || d.EmergencyStartsUsed == nil || *d.EmergencyStartsUsed != value {
			t.Fatal("counter conversion", d, e)
		}
	}
	for _, p := range []Parameter{{Record: 78, Vector: true, Hex: "01"}, {Record: 78, Hex: ""}, {Record: 78, Hex: "0100"}} {
		if _, e = DecodeDiagnosis([]Parameter{{Record: 29, Vector: true, Hex: "0000000000"}, p}); e == nil {
			t.Fatal("malformed counter accepted")
		}
	}
}

func TestEmergencyStartsRecordingValidatesRawEvidence(t *testing.T) {
	before, _ := DecodeDiagnosis([]Parameter{{Record: 29, Vector: true, Hex: "0000000000"}, {Record: 78, Hex: "07"}})
	after, _ := DecodeDiagnosis([]Parameter{{Record: 29, Vector: true, Hex: "0000000000"}, {Record: 78, Hex: "00"}})
	a := ECUAction{Kind: "diagnosis_action", Operation: "reset_emergency_starts", Time: time.Now(), Before: before, After: after, Result: "verified", Simulated: true}
	encode := func(a ECUAction) error {
		b, e := json.Marshal(a)
		if e != nil {
			return e
		}
		_, e = RecordingAction(b)
		return e
	}
	if e := encode(a); e != nil {
		t.Fatal(e)
	}
	for _, kind := range []string{"forged-zero", "missing-counter", "wrong-write", "before-zero", "real-no-ack"} {
		v := a
		switch kind {
		case "forged-zero":
			d := *after
			d.Parameters = []Parameter{{Record: 29, Vector: true, Hex: "0000000000"}, {Record: 78, Hex: "07"}}
			v.After = &d
		case "missing-counter":
			d := *after
			d.Parameters = d.Parameters[:1]
			v.After = &d
		case "wrong-write":
			v.Writes = []ActionWrite{{Record: 213, Hex: "00"}}
		case "before-zero":
			v.Before = after
		case "real-no-ack":
			v.Simulated = false
		}
		if e := encode(v); e == nil {
			t.Fatal("invalid reset evidence accepted", kind)
		}
	}
}
