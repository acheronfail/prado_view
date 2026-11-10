package config

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestGasTemperatureModeRawChangesMatchCompleteNativeTransitions(t *testing.T) {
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
