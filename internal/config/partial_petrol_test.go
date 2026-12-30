package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestPartialPetrolProfileCompatibilityMatches384NativeContexts(t *testing.T) {
	t.Parallel()
	baselineBytes, e := os.ReadFile("../../research/petrol_modes_component_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var baseline struct {
		Hash string `json:"entries_sha256"`
	}
	if e = json.Unmarshal(baselineBytes, &baseline); e != nil || baseline.Hash == "" {
		t.Fatal("missing native component baseline", e)
	}
	for _, name := range []string{"partial_petrol_profile_evidence.json", "partial_petrol_component_evidence.json"} {
		data, e := os.ReadFile("../../research/" + name)
		if e != nil {
			t.Fatal(e)
		}
		var proof struct {
			SHA       string `json:"exe_sha256"`
			Binary    string `json:"binary_sha256"`
			Reads     int    `json:"read_descriptors"`
			Bindings  int    `json:"file_bindings"`
			Writes    int    `json:"write_calls"`
			Entries   int    `json:"component_entries"`
			Hash      string `json:"entries_sha256"`
			FlagReads []any  `json:"observed_flag_word_reads"`
			Profiles  []struct {
				F1   uint64 `json:"flag1"`
				F2   uint64 `json:"flag2"`
				Hash string `json:"entries_sha256"`
			}
		}
		if e = json.Unmarshal(data, &proof); e != nil || len(proof.Profiles) != 384 {
			t.Fatal(name, e)
		}
		sha := proof.SHA
		if sha == "" {
			sha = proof.Binary
		}
		if sha != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" {
			t.Fatal("wrong executable")
		}
		if proof.Reads != 0 && (proof.Reads != 395 || proof.Bindings != 1784 || proof.Writes != 774) {
			t.Fatal("core layout changed")
		}
		if proof.Entries != 0 && (proof.Entries != 553 || len(proof.FlagReads) != 0 || proof.Hash != baseline.Hash) {
			t.Fatal("component layout changed")
		}
		seen := map[[2]uint64]bool{}
		for _, p := range proof.Profiles {
			key := [2]uint64{p.F1, p.F2}
			if seen[key] || !ordinaryFlag1(p.F1) || !ordinaryFlag2(p.F2) {
				t.Fatal("duplicate or unsupported profile", key)
			}
			seen[key] = true
			if proof.Entries != 0 && p.Hash != proof.Hash {
				t.Fatal("component conversion differs")
			}
		}
	}
	_, source := petrolFixture(t)
	for _, f2 := range []uint16{1, 9, 129, 137, 257, 265, 385, 393} {
		source[Query{3, -1, -1, true}] = []byte{128, 36, byte(f2), byte(f2 >> 8)}
		before := restoreReadback(t, source)
		source[Query{3, -1, -1, true}][3] |= 32
		after := restoreReadback(t, source)
		cmp, e := CompareConfigurations(before.Data, after.Data)
		if e != nil {
			t.Fatal(e)
		}
		for _, d := range cmp.Differences {
			if d.Section != "Generale" || d.Key != "Flag2" {
				t.Fatal("partial profile changed unrelated file fields", d)
			}
		}
		if _, e := ReadPetrolOperation(mustDoc(t, after.Data), after.Reads); e != nil {
			t.Fatal(e)
		}
	}
}

func TestPartialPetrolStagingResetsAndPreservesNativeSiblings(t *testing.T) {
	t.Parallel()
	before, source := petrolFixture(t)
	off := false
	target, e := EditPetrolOperation(before.Data, PetrolOperationEdit{Partial: &off})
	if e != nil {
		t.Fatal(e)
	}
	plan, e := PlanRestore(before, target)
	if e != nil {
		t.Fatal(e)
	}
	v := documentValues(mustDoc(t, target))
	for key, want := range map[string]string{"Generale.Flag2": "8201", "Sez0004.Prt00001": "8500", "Sez0004.Prt0003": "9000", "Sez0004.Prt00011": "0", "Sez0004.Prt00013": "11719", "Sez0004.Prt00010": "111", "Sez0004.Prt00012": "333", "Sez0004.Prt00000": "555"} {
		if v[key] != want {
			t.Fatal("dependent reset differs", key, v[key], want)
		}
	}
	for _, w := range plan.Writes {
		source[w.Query], e = w.ApplyToRead(source[w.Query])
		if e != nil {
			t.Fatal(e)
		}
	}
	after := restoreReadback(t, source)
	if _, e := PlanRestore(after, before.Data); e != nil {
		t.Fatal("original custom backup cannot return", e)
	}
	settings, e := ReadPetrolOperation(mustDoc(t, after.Data), after.Reads)
	if e != nil || settings.Partial || settings.HighMode != "gas" {
		t.Fatal(settings, e)
	}
	same, e := EditPetrolOperation(after.Data, PetrolOperationEdit{Partial: &off})
	if e != nil || !bytes.Equal(same, after.Data) {
		t.Fatal("same selection reset custom values", e)
	}
	// A later explicit Petrol selection follows the native Gas callback, even
	// when it returns to the original displayed mode.
	petrol := "petrol"
	back, e := EditPetrolOperation(before.Data, PetrolOperationEdit{Partial: &off, HighMode: &petrol})
	if e != nil {
		t.Fatal(e)
	}
	v = documentValues(mustDoc(t, back))
	if v["Sez0004.Prt00001"] != "4500" || v["Sez0004.Prt00013"] != "5859" {
		t.Fatal("later mode did not apply native defaults")
	}
	// An already-selected Gas radio does not fire its callback: retain custom
	// gas-classified thresholds and all original timing words.
	source[Query{3, -1, -1, true}] = []byte{128, 36, 9, 0}
	binary.LittleEndian.PutUint16(source[Query{161, -1, -1, true}][2:], 8700)
	binary.LittleEndian.PutUint16(source[Query{160, -1, -1, true}][6:], 12000)
	custom := restoreReadback(t, source)
	target, e = EditPetrolOperation(custom.Data, PetrolOperationEdit{Partial: &off})
	if e != nil {
		t.Fatal(e)
	}
	v = documentValues(mustDoc(t, target))
	if v["Sez0004.Prt00001"] != "8700" || v["Sez0004.Prt00013"] != "12000" {
		t.Fatal("already-checked Gas was reset")
	}
}

func TestPartialPetrolLiveGatesAndNamedReview(t *testing.T) {
	t.Parallel()
	before, _ := petrolFixture(t)
	off := false
	target, e := EditPetrolOperation(before.Data, PetrolOperationEdit{Partial: &off})
	if e != nil {
		t.Fatal(e)
	}
	cmp, e := CompareRestoreConfigurations(before.Data, target, before.Reads)
	if e != nil || !cmp.CanRestore {
		t.Fatal(cmp, e)
	}
	for _, d := range cmp.Differences {
		if d.Key == "Flag2" && (d.Label != "Petrol / diagnosis options" || d.Before == d.After) {
			t.Fatal("partial review is not named", d)
		}
	}
	for _, kind := range []string{"flags-missing", "flags-stale", "timing-stale", "capability"} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			reads[i].Data = bytes.Clone(reads[i].Data)
			switch {
			case reads[i].Record == 3 && kind == "flags-missing":
				reads[i].Available = false
			case reads[i].Record == 3 && kind == "flags-stale":
				reads[i].Data[3] ^= 32
			case reads[i].Record == 160 && kind == "timing-stale":
				reads[i].Data[0]++
			case (reads[i].Record == 21 || reads[i].Record == 194) && kind == "capability":
				reads[i].Available = false
			}
		}
		cmp, e = CompareRestoreConfigurations(before.Data, target, reads)
		if e == nil && cmp.CanRestore {
			t.Fatal("invalid partial evidence admitted", kind)
		}
	}
	// Unknown Flag2 families remain outside the profile.
	data := mutateConfiguration(t, before.Data, "Generale", "Flag2", strconv.Itoa(137|0x4000))
	if _, e = EditPetrolOperation(data, PetrolOperationEdit{Partial: &off}); e == nil {
		t.Fatal("unrelated strategy profile admitted")
	}
}

func TestPartialPetrolContributionOnlyCapabilityAllowsNativeGasDependency(t *testing.T) {
	t.Parallel()
	_, source := petrolFixture(t)
	source[Query{21, -1, -1, false}] = []byte{1}
	caps := make([]byte, 30)
	caps[16] = 2
	source[Query{194, -1, -1, true}] = caps
	before := restoreReadback(t, source)
	off := false
	settings, e := ReadPetrolOperation(mustDoc(t, before.Data), before.Reads)
	if e != nil || !settings.CanPartial || !settings.CanContribute || settings.CanHigh {
		t.Fatal(settings, e)
	}
	target, e := EditPetrolOperation(before.Data, PetrolOperationEdit{Partial: &off})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = PlanRestore(before, target); e != nil {
		t.Fatal("native Gas dependency rejected by unrelated direct-selector gate", e)
	}
	// The same capability does not authorize an independent direct Gas change.
	gas := "gas"
	direct, e := EditPetrolOperation(before.Data, PetrolOperationEdit{HighMode: &gas})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = PlanRestore(before, direct); e == nil {
		t.Fatal("dependency exception widened independent Gas control")
	}
}
