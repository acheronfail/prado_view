package config

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"
)

func TestPetrolModeProfilesMatchNativeCompleteFileEvidence(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("../../research/petrol_modes_profile_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		SHA      string `json:"exe_sha256"`
		Reads    int    `json:"read_descriptors"`
		Bindings int    `json:"file_bindings"`
		Writes   int    `json:"write_calls"`
		Entries  int    `json:"component_entries"`
		Profiles []struct {
			F1 uint16 `json:"flag1"`
			F2 uint16 `json:"flag2"`
		}
	}
	if err = json.Unmarshal(b, &evidence); err != nil || evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || evidence.Reads != 395 || evidence.Bindings != 1784 || evidence.Writes != 774 || evidence.Entries != 553 || len(evidence.Profiles) != 48 {
		t.Fatal("native petrol-mode profile evidence", err)
	}
	_, source := restoreFixture(t)
	baseline := documentValues(mustDoc(t, restoreReadback(t, source).Data))
	seen := map[[2]uint16]bool{}
	for _, p := range evidence.Profiles {
		key := [2]uint16{p.F1, p.F2}
		if seen[key] || !ordinaryFlag1(uint64(p.F1)) || !ordinaryFlag2(uint64(p.F2)) {
			t.Fatal("unsupported or duplicate native profile", p)
		}
		seen[key] = true
		// Live fuel bits remain observations, independently of saved petrol modes.
		for _, fuel := range []uint16{0, 0x800, 0x1000, 0x1800} {
			f1 := p.F1 | fuel
			source[Query{3, -1, -1, true}] = []byte{byte(f1), byte(f1 >> 8), byte(p.F2), byte(p.F2 >> 8)}
			current := restoreReadback(t, source)
			values := documentValues(mustDoc(t, current.Data))
			if len(values) != len(baseline) {
				t.Fatal("file layout changed", p)
			}
			for key, want := range baseline {
				switch key {
				case "Generale.Flag1":
					want = strconv.Itoa(int(f1))
				case "Generale.Flag2":
					want = strconv.Itoa(int(p.F2))
				}
				if values[key] != want {
					t.Fatal("unrelated saved value changed", p, fuel, key, values[key], want)
				}
			}
			comparison, err := CompareRestoreConfigurations(current.Data, current.Data, current.Reads)
			if err != nil || len(comparison.Differences) != 0 {
				t.Fatal("same-profile backup cannot be reviewed without changes", p, fuel, err)
			}
		}
	}
}

func TestDiagnosisPreservesPetrolModesMatchingNative(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("../../research/petrol_modes_diagnosis_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		Cases []struct {
			Enabled bool    `json:"enabled"`
			First   bool    `json:"selector_0x80000"`
			Second  bool    `json:"selector_0x10000"`
			Flag2   uint16  `json:"flag2"`
			Masks   []int   `json:"detection_masks"`
			Actions [][]int `json:"actions"`
		}
	}
	if err = json.Unmarshal(b, &evidence); err != nil || len(evidence.Cases) != 32 {
		t.Fatal("native diagnosis/petrol evidence", err)
	}
	_, source := restoreFixture(t)
	for _, c := range evidence.Cases {
		if c.First || c.Second {
			continue
		} // Installed ordinary product selectors are off.
		from := c.Flag2 ^ 8
		source[Query{3, -1, -1, true}] = []byte{128, 36, byte(from), byte(from >> 8)}
		before := restoreReadback(t, source)
		target, err := EditDiagnosticSettings(before.Data, DiagnosticEdit{Enabled: &c.Enabled})
		if err != nil {
			t.Fatal(err)
		}
		v := documentValues(mustDoc(t, target))
		if v["Generale.Flag2"] != strconv.Itoa(int(c.Flag2)) {
			t.Fatal("diagnosis changed petrol mode bits", c.Flag2, v["Generale.Flag2"])
		}
		for i, n := range c.Masks {
			if v[fmt.Sprintf("Diagnosi.Abilitazione%d", i)] != strconv.Itoa(n) {
				t.Fatal("native detection mask mismatch", c.Flag2, i)
			}
		}
		for row := 0; row < 3; row++ {
			for col := 0; col < 3; col++ {
				if v[fmt.Sprintf("Diagnosi.Azione%d_%d", row, col)] != strconv.Itoa(c.Actions[row][col]) {
					t.Fatal("native response mask mismatch", c.Flag2, row, col)
				}
			}
		}
		plan, err := PlanRestore(before, target)
		if err != nil {
			t.Fatal("diagnosis restore under petrol mode", c.Flag2, err)
		}
		for _, w := range plan.Writes {
			if w.Record == 3 && binary.LittleEndian.Uint16(w.Data[2:]) != c.Flag2 {
				t.Fatal("wrong flag vector")
			}
			source[w.Query], err = w.ApplyToRead(source[w.Query])
			if err != nil {
				t.Fatal(err)
			}
		}
		after := restoreReadback(t, source)
		cmp, err := CompareRestoreConfigurations(after.Data, target, after.Reads)
		if err != nil || len(cmp.Differences) != 0 {
			t.Fatal("diagnosis readback under petrol mode", err, cmp)
		}
		// Mode changes also require fresh capability evidence, absent here.
		for _, mask := range []uint16{128, 256} {
			unreviewed := mutateConfiguration(t, after.Data, "Generale", "Flag2", strconv.Itoa(int(c.Flag2^mask)))
			if _, err = PlanRestore(after, unreviewed); err == nil {
				t.Fatal("mode write accepted without fresh capability evidence")
			}
		}
	}
	for _, n := range []uint64{0, 2, 5, 7, 17, 0x200, 0x201, 0x10001} {
		if ordinaryFlag2(n) {
			t.Fatal("unrecovered flag accepted", n)
		}
	}
}

func TestPetrolModeReadSupportDoesNotEnableUnprovenInjectorPresets(t *testing.T) {
	t.Parallel()
	before := calibrationMapFixture(t)
	for _, f2 := range []int{1, 9, 129, 137, 257, 265, 385, 393} {
		data := mutateConfiguration(t, before.Data, "Generale", "Flag2", strconv.Itoa(f2))
		setup, err := ReadInjectorSetup(mustDoc(t, data), nil)
		if err != nil {
			t.Fatal("fitted injector identity lost", f2, err)
		}
		if (len(setup.Options) > 0) != (f2 == 129 || f2 == 137) {
			t.Fatal("preset capability widened without reset evidence", f2, len(setup.Options))
		}
	}
}
