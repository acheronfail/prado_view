package telemetry

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestOperatingTimes(t *testing.T) {
	index0, index2 := uint16(0), uint16(2)
	p := []Parameter{{Record: 29, Vector: true, Hex: "0000000000"}, {Record: 59, Hex: "730f"}, {Record: 86, Index: &index0, Hex: "8000"}, {Record: 60, Hex: "570a"}, {Record: 86, Index: &index2, Hex: "f503"}}
	d, err := DecodeDiagnosis(p)
	if err != nil || d.GasMinutes == nil || *d.GasMinutes != 79102 || d.PetrolMinutes == nil || *d.PetrolMinutes != 52956 {
		t.Fatal(d, err)
	}
	// Native code uses integer division of the seconds remainder, including the
	// 59/60-second boundary; widening before multiplication avoids word overflow.
	for _, q := range []struct {
		coarse, seconds uint16
		want            uint32
	}{{0, 0, 0}, {0, 59, 0}, {0, 60, 1}, {1, 1199, 39}, {65535, 65535, 1311792}} {
		b := make([]byte, 2)
		binary.LittleEndian.PutUint16(b, q.coarse)
		p[1].Hex = hex.EncodeToString(b)
		binary.LittleEndian.PutUint16(b, q.seconds)
		p[2].Hex = hex.EncodeToString(b)
		d, err := DecodeDiagnosis(p)
		if err != nil || *d.GasMinutes != q.want {
			t.Fatal(q, d, err)
		}
	}
	for _, bad := range [][]Parameter{p[:2], {p[0], p[2]}, {p[0], {Record: 86, Hex: "0000"}}, append(append([]Parameter{}, p...), p[2])} {
		if _, err := DecodeDiagnosis(bad); err == nil {
			t.Fatal("accepted incomplete or ambiguous counter evidence", bad)
		}
	}
}

func TestInjectorCapabilityPredicate(t *testing.T) {
	flags := []byte{0x80, 0x24, 0x89, 0}
	if !SupportsInjectorSubstitution("0038340b", 2, flags) {
		t.Fatal("captured ECU must pass the native gate")
	}
	for _, level := range []byte{0, 1} {
		if SupportsInjectorSubstitution("0038340b", level, flags) {
			t.Fatal("accepted insufficient configuration level")
		}
	}
	if SupportsInjectorSubstitution("0038340b", 2, []byte{0xa0, 0x24, 0x89, 0}) {
		t.Fatal("feature27 disables this handler")
	}
	// Changing the unrelated second-word bit7 must not recreate the earlier
	// jump-table indexing error. Verify both settings independently.
	if !SupportsInjectorSubstitution("0038340b", 2, []byte{0x80, 0x24, 0x09, 0}) {
		t.Fatal("tested the wrong capability word")
	}
	if SupportsInjectorSubstitution("0038350b", 2, flags) || SupportsInjectorSubstitution("0038340b", 2, flags[:2]) {
		t.Fatal("accepted unproven profile or incomplete evidence")
	}
}

func TestInjectorCapabilityAgainstOriginalPredicate(t *testing.T) {
	b, err := os.ReadFile("testdata/native_injector_capabilities.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Hash  string `json:"exe_sha256"`
		Cases []struct {
			First  uint16 `json:"first_word"`
			Second uint16 `json:"second_word"`
			Value  uint32 `json:"feature27"`
		} `json:"features"`
	}
	if err := json.Unmarshal(b, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Hash != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(fixture.Cases) != 16 {
		t.Fatal("unexpected native predicate evidence")
	}
	for _, c := range fixture.Cases {
		flags := make([]byte, 4)
		binary.LittleEndian.PutUint16(flags, c.First)
		binary.LittleEndian.PutUint16(flags[2:], c.Second)
		got := SupportsInjectorSubstitution("0038340b", 2, flags)
		if c.Value > 1 || got != (c.Value == 0) {
			t.Fatalf("native predicate mismatch for %04x/%04x: %t vs %d", c.First, c.Second, got, c.Value)
		}
	}
}

func TestDiagnosisEvidence(t *testing.T) {
	stamp := time.Date(2026, 11, 8, 12, 0, 0, 0, time.UTC)
	p := []Parameter{{Record: 29, Vector: true, Time: stamp, Hex: "1100010080"}, {Record: 172, Hex: "1001"}}
	d, err := DecodeDiagnosis(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Faults) != 4 || d.Faults[0].Name != "Gas injectors" || d.Faults[1].Name != "Gas pressure sensor" || d.Faults[2].Name != "High reducer temperature" || d.Faults[3].Known || d.Faults[3].Index != 39 {
		t.Fatalf("fault indexing: %+v", d.Faults)
	}
	if !d.Time.Equal(stamp) || d.GasOverrideMask == nil || *d.GasOverrideMask != 0x110 {
		t.Fatal("lost raw read context", d)
	}
	d, err = DecodeDiagnosis([]Parameter{{Record: 29, Vector: true, Hex: "0000000000"}})
	if err != nil || d.Faults == nil || len(d.Faults) != 0 || d.GasOverrideMask != nil {
		t.Fatal("zero faults must not invent override evidence", d, err)
	}
}

func TestDiagnosisRejectsMalformedEvidence(t *testing.T) {
	valid := Parameter{Record: 29, Vector: true, Hex: "0000000000"}
	for _, p := range [][]Parameter{nil, {{Record: 29, Vector: true, Hex: "0000"}}, {{Record: 29, Hex: "0000000000"}}, {{Record: 29, Vector: true, Hex: "bad"}}, {valid, valid}, {valid, {Record: 172, Hex: "00"}}, {valid, {Record: 172, Vector: true, Hex: "0000"}}, {valid, {Record: 57, Vector: true, Hex: "0000000000"}}} {
		if _, err := DecodeDiagnosis(p); err == nil {
			t.Errorf("accepted invalid evidence: %+v", p)
		}
	}
}
