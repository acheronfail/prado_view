package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func diagnosticFixture(t *testing.T, flags3, flags4 uint16) (Readback, restoreFixtureSource) {
	t.Helper()
	_, source := restoreFixture(t)
	f := make([]byte, 4)
	binary.LittleEndian.PutUint16(f, flags3)
	binary.LittleEndian.PutUint16(f[2:], flags4)
	source[Query{192, -1, -1, true}] = f
	caps := make([]byte, 30)
	caps[7] = 32
	source[Query{194, -1, -1, true}] = caps
	return restoreReadback(t, source), source
}
func TestDiagnosticStartupMatchesNativeFlagsAndReadback(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../research/diagnostic_settings_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		SHA     string `json:"exe_sha256"`
		Mask    int    `json:"mask"`
		Toggles []struct {
			Flag3   uint16 `json:"flag3"`
			Flag4   uint16 `json:"flag4"`
			Enabled bool   `json:"enabled"`
			After3  uint16 `json:"after3"`
			After4  uint16 `json:"after4"`
		} `json:"toggles"`
	}
	if err = json.Unmarshal(data, &evidence); err != nil {
		t.Fatal(err)
	}
	if evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || evidence.Mask != 8192 || len(evidence.Toggles) != 8 {
		t.Fatal("native evidence mismatch")
	}
	for _, c := range evidence.Toggles {
		before, source := diagnosticFixture(t, c.Flag3, c.Flag4)
		doc, _ := OpenDocument(before.Data)
		setup, err := ReadDiagnosticSetup(doc, before.Reads)
		if err != nil {
			t.Fatal(err)
		}
		target, err := EditDiagnosticSetup(before.Data, c.Enabled)
		if err != nil {
			t.Fatal(err)
		}
		result, _ := OpenDocument(target)
		v, original := documentValues(result), documentValues(doc)
		if v["Generale.Flag3"] != strconv.Itoa(int(c.After3)) || v["Generale.Flag4"] != strconv.Itoa(int(c.After4)) {
			t.Fatal("native flag mismatch")
		}
		for k, want := range original {
			if k != "Generale.Flag3" && k != "Generale.Ufficiale" && v[k] != want {
				t.Fatal("unrelated field changed", k)
			}
		}
		if setup.Startup == c.Enabled {
			if !bytes.Equal(before.Data, target) {
				t.Fatal("no-op changed bytes")
			}
			continue
		}
		comparison, err := CompareRestoreConfigurations(before.Data, target, before.Reads)
		if err != nil || !comparison.CanRestore {
			t.Fatal("startup review failed", err)
		}
		named := false
		for _, d := range comparison.Differences {
			if d.Label == "Run diagnostics at startup" {
				named = true
			}
		}
		if !named {
			t.Fatal("startup review lacks engineering label")
		}
		plan, err := PlanRestore(before, target)
		if err != nil {
			t.Fatal(err)
		}
		if len(plan.Writes) != 1 || plan.Writes[0].Record != 192 {
			t.Fatal("startup edit changed faults/actions/thresholds", len(plan.Writes))
		}
		for _, w := range plan.Writes {
			source[w.Query], err = w.ApplyToRead(source[w.Query])
			if err != nil {
				t.Fatal(err)
			}
		}
		after := restoreReadback(t, source)
		cmp, err := CompareRestoreConfigurations(after.Data, target, after.Reads)
		if err != nil || len(cmp.Differences) != 0 {
			t.Fatal("startup readback mismatch", err)
		}
	}
}
func TestDiagnosticStartupCapabilityAndFreshEvidence(t *testing.T) {
	t.Parallel()
	before, _ := diagnosticFixture(t, 0x1234, 0xabcd)
	doc, _ := OpenDocument(before.Data)
	for _, available := range []bool{false, true} {
		for _, bit := range []byte{0, 32} {
			reads := append([]ReadResult(nil), before.Reads...)
			for i := range reads {
				if reads[i].Record == 194 {
					reads[i].Available = available
					reads[i].Data = make([]byte, 30)
					reads[i].Data[7] = bit
				}
			}
			_, err := readStartupDiagnosticSetup(doc, reads)
			if (err == nil) != (available && bit != 0) {
				t.Fatal("capability predicate mismatch")
			}
		}
	}
	for _, record := range []uint16{3, 192} {
		for _, unavailable := range []bool{false, true} {
			reads := append([]ReadResult(nil), before.Reads...)
			for i := range reads {
				if reads[i].Record == record {
					reads[i].Data = append([]byte(nil), reads[i].Data...)
					reads[i].Data[0] ^= 1
					if unavailable {
						reads[i].Available = false
					}
				}
			}
			if _, err := readStartupDiagnosticSetup(doc, reads); err == nil {
				t.Fatal("stale/missing evidence accepted", record)
			}
		}
	}
}
