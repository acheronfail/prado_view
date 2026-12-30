package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestMazdaLeaningNativeProfilesAndPreservedCustomValues(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../research/mazda_leaning_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		SHA   string   `json:"exe_sha256"`
		Cases [][5]int `json:"cases"`
	}
	if err = json.Unmarshal(data, &evidence); err != nil || len(evidence.Cases) != 1536 || evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" {
		t.Fatal("native evidence", err)
	}
	baselines := map[[2]int]Readback{}
	for _, c := range evidence.Cases {
		if c[2] != c[3] || c[3] != c[4] {
			t.Fatal("native scale changed", c)
		}
		key := [2]int{c[0], c[1]}
		before, ok := baselines[key]
		if !ok {
			_, source := transientFixture(t, byte(c[1]))
			flags := make([]byte, 4)
			binary.LittleEndian.PutUint16(flags, uint16(c[0]))
			binary.LittleEndian.PutUint16(flags[2:], uint16(c[1]))
			source[Query{3, -1, -1, true}] = flags
			source[Query{22, -1, -1, false}] = []byte{0}
			before = restoreReadback(t, source)
			baselines[key] = before
		}
		doc, _ := OpenDocument(before.Data)
		for i := range doc {
			for j := range doc[i].Entries {
				if doc[i].Name == "MappaCoefficientiK" && doc[i].Entries[j].Key == "SmagrimentoExtra" {
					doc[i].Entries[j].Value = strconv.Itoa(c[3])
				}
			}
		}
		current, _ := EncodeDocument(doc)
		setup, err := ReadTransientSetup(doc, nil)
		if err != nil || setup.MazdaLeaning == nil || *setup.MazdaLeaning != c[4] {
			t.Fatal("native read scale", c, err)
		}
		noop, err := EditTransientSetup(current, TransientEdit{MazdaLeaning: &c[2]})
		if err != nil || !bytes.Equal(current, noop) {
			t.Fatal("custom no-op altered file", c, err)
		}
		if c[2] > 50 {
			continue
		}
		target, err := EditTransientSetup(before.Data, TransientEdit{MazdaLeaning: &c[2]})
		if err != nil {
			t.Fatal(err)
		}
		after, _ := OpenDocument(target)
		old, v := documentValues(mustDoc(t, before.Data)), documentValues(after)
		for k, want := range old {
			if k != "MappaCoefficientiK.SmagrimentoExtra" && k != "Generale.Ufficiale" && v[k] != want {
				t.Fatal("unrelated field changed", k)
			}
		}
		if v["MappaCoefficientiK.SmagrimentoExtra"] != strconv.Itoa(c[3]) {
			t.Fatal("stored value differs")
		}
		if c[2] != 1 && c[2] != 50 {
			continue
		}
		plan, err := PlanRestore(before, target)
		if err != nil || len(plan.Writes) != 1 || plan.Writes[0].Record != 22 {
			t.Fatal("scalar plan", c, err)
		}
		// Preserve the complete baseline, apply the native scalar, then compare full readback.
		source := restoreFixtureSource{}
		for _, r := range before.Reads {
			if r.Available {
				source[r.Query] = bytes.Clone(r.Data)
			}
		}
		w := plan.Writes[0]
		source[w.Query], err = w.ApplyToRead(source[w.Query])
		if err != nil {
			t.Fatal(err)
		}
		result := restoreReadback(t, source)
		cmp, err := CompareRestoreConfigurations(result.Data, target, result.Reads)
		if err != nil || len(cmp.Differences) != 0 {
			t.Fatal("full readback", err)
		}
	}
}
func mustDoc(t *testing.T, data []byte) Document {
	t.Helper()
	d, e := OpenDocument(data)
	if e != nil {
		t.Fatal(e)
	}
	return d
}
func TestMazdaLeaningAvailabilityValidationAndReview(t *testing.T) {
	t.Parallel()
	_, source := transientFixture(t, 137)
	source[Query{22, -1, -1, false}] = []byte{0}
	before := restoreReadback(t, source)
	doc := mustDoc(t, before.Data)
	for _, bad := range [][]byte{{1}, {0, 0}, {}} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Record == 22 {
				reads[i].Data = bad
			}
		}
		if _, err := ReadTransientSetup(doc, reads); err == nil {
			t.Fatal("stale/malformed evidence accepted", bad)
		}
	}
	reads := append([]ReadResult(nil), before.Reads...)
	for i := range reads {
		if reads[i].Record == 22 {
			reads[i].Available = false
		}
	}
	s, err := ReadTransientSetup(doc, reads)
	if err != nil || s.MazdaLeaning != nil || s.Acceleration == nil {
		t.Fatal("missing record inferred or hid sibling", err)
	}
	for _, n := range []int{-1, 51, 256} {
		if _, err := EditTransientSetup(before.Data, TransientEdit{MazdaLeaning: &n}); err == nil {
			t.Fatal("invalid input accepted", n)
		}
	}
	n := 7
	target, err := EditTransientSetup(before.Data, TransientEdit{MazdaLeaning: &n})
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := CompareRestoreConfigurations(before.Data, target, before.Reads)
	if err != nil || !cmp.CanRestore || len(cmp.Differences) != 1 || cmp.Differences[0].Label != "Mazda leaning" || cmp.Differences[0].After != "7" {
		t.Fatal("human review", err, cmp)
	}
}
