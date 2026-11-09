package autocalibration

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestRuntimeModeNativeAdvancedBranches(t *testing.T) {
	data, err := os.ReadFile("../../research/autocal_advanced_routing_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		SHA   string              `json:"exe_sha256"`
		Cases [][]json.RawMessage `json:"handlers"`
	}
	if err = json.Unmarshal(data, &evidence); err != nil || evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(evidence.Cases) != 576 {
		t.Fatal("native advanced evidence", err)
	}
	for _, row := range evidence.Cases {
		if len(row) != 9 {
			t.Fatal("invalid native case")
		}
		var kind, before, after int
		var access, available, capability, blocked, finish, helper bool
		for i, dest := range []any{&kind, &access, &available, &capability, &blocked, &finish, &before, &after, &helper} {
			if err = json.Unmarshal(row[i], dest); err != nil {
				t.Fatal(err)
			}
		}
		payload := []byte{byte(before), 123, 2, 3, 4, 5, 6, 7, 8, 255}
		mode, err := DecodeRuntimeMode(payload)
		if err != nil || !bytes.Equal(mode.Raw[:], payload) {
			t.Fatal("runtime mode/raw bytes", err)
		}
		expected := before
		expectedHelper := false
		if kind == 1 && access {
			if mode.AdvancedActive {
				if available && capability {
					expectedHelper = true
				} else {
					expected = before & 254
				}
			} else if !blocked {
				expected = before | 1
			}
		}
		if after != expected || helper != expectedHelper {
			t.Fatal("native branch differs from decoded active state", before, after)
		}
	}
}
func TestRuntimeModeByteSweepAndExactShape(t *testing.T) {
	for n := 0; n < 256; n++ {
		payload := bytes.Repeat([]byte{0xa5}, 10)
		payload[0] = byte(n)
		mode, err := DecodeRuntimeMode(payload)
		if err != nil || mode.AdvancedActive != (n%2 != 0) || !bytes.Equal(mode.Raw[:], payload) {
			t.Fatal("bit0 classification", n, err)
		}
		payload[0] ^= 1
		if mode.Raw[0] != byte(n) {
			t.Fatal("mode aliases mutable transport buffer")
		}
	}
	for _, length := range []int{0, 1, 9, 11, 20} {
		if _, err := DecodeRuntimeMode(make([]byte, length)); err == nil {
			t.Fatal("malformed mode accepted", length)
		}
	}
}
