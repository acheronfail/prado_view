package autocalibration

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestCalibrationCapabilityMappingMatchesNative(t *testing.T) {
	data, err := os.ReadFile("../../research/autocal_eligibility_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		SHA         string              `json:"exe_sha256"`
		Capability  [][]json.RawMessage `json:"capabilities"`
		Eligibility [][]json.RawMessage `json:"eligibility"`
	}
	if err = json.Unmarshal(data, &evidence); err != nil || evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(evidence.Capability) != 512 || len(evidence.Eligibility) != 36 {
		t.Fatal("native eligibility evidence", err)
	}
	for _, row := range evidence.Capability {
		var available, want bool
		var value byte
		for i, dest := range []any{&available, &value, &want} {
			if err = json.Unmarshal(row[i], dest); err != nil {
				t.Fatal(err)
			}
		}
		if !available {
			if want {
				t.Fatal("native predicate inferred unavailable capabilities")
			}
			continue
		}
		raw := bytes.Repeat([]byte{165}, 30)
		raw[9] = value
		c, err := DecodeCapabilities(raw)
		if err != nil || c.UsesAdvancedResetCommand != want || !bytes.Equal(c.Raw[:], raw) {
			t.Fatal("native capability byte mapping", value, err)
		}
		raw[9] ^= 8
		if c.Raw[9] != value {
			t.Fatal("capability data aliases reply")
		}
	}
	for _, n := range []int{0, 1, 29, 31} {
		if _, err := DecodeCapabilities(make([]byte, n)); err == nil {
			t.Fatal("malformed capabilities accepted", n)
		}
	}
	for _, row := range evidence.Eligibility {
		var connected, eligible bool
		var model, status, stale int
		for i, dest := range []any{&connected, &model, &status, &stale, &eligible} {
			if err = json.Unmarshal(row[i], dest); err != nil {
				t.Fatal(err)
			}
		}
		if connected && status == 4 && eligible {
			t.Fatal("native advanced eligibility ignored unavailable reply", stale)
		}
	}
}
func TestFittedECUCapturedAdvancedUnavailableEvidence(t *testing.T) {
	data, err := os.ReadFile("testdata/fitted-capabilities.json")
	if err != nil {
		t.Fatal(err)
	}
	// Use explicit wire field names; the fixture contains no ECU serial or vehicle settings.
	var wire struct {
		ID           string `json:"identification_hex"`
		Version      int    `json:"protocol_version"`
		Transactions []struct {
			Request  string `json:"request_hex"`
			Response string `json:"response_hex"`
			Payload  string `json:"payload_hex"`
			Status   byte
		}
	}
	if err = json.Unmarshal(data, &wire); err != nil || wire.ID != "0038340b" || wire.Version != 0 || len(wire.Transactions) != 3 {
		t.Fatal("physical fixture", err)
	}
	seen := map[byte]bool{}
	for _, tc := range wire.Transactions {
		request, e := hex.DecodeString(tc.Request)
		if e != nil {
			t.Fatal(e)
		}
		response, e := hex.DecodeString(tc.Response)
		if e != nil {
			t.Fatal(e)
		}
		payload, e := hex.DecodeString(tc.Payload)
		if e != nil {
			t.Fatal(e)
		}
		check := func(b []byte) bool {
			var sum byte
			for _, v := range b[:len(b)-1] {
				sum += v
			}
			return sum == b[len(b)-1]
		}
		if len(request) != 3 || len(response) < 3 || !check(request) || !check(response) || request[0] != 40 || response[0] != tc.Status || int(response[1])+3 != len(response) || !bytes.Equal(response[2:len(response)-1], payload) {
			t.Fatal("invalid captured envelope")
		}
		record := request[1]
		seen[record] = true
		if record == 194 {
			capabilities, err := DecodeCapabilities(payload)
			if err != nil || tc.Status != 83 || capabilities.UsesAdvancedResetCommand {
				t.Fatal("fitted capability mismatch", err)
			}
		} else if (record != 217 && record != 233) || tc.Status != 202 || !bytes.Equal(payload, []byte{16}) {
			t.Fatal("unexpected physical unavailable evidence")
		}
	}
	if !seen[194] || !seen[217] || !seen[233] {
		t.Fatal("missing captured probe")
	}
}
