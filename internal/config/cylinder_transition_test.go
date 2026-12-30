package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func transitionFixture(t *testing.T, flag1, flag2, control int) (Readback, restoreFixtureSource) {
	t.Helper()
	_, source := changeoverSetupFixture(t, 0)
	flags := make([]byte, 4)
	binary.LittleEndian.PutUint16(flags, uint16(flag1))
	binary.LittleEndian.PutUint16(flags[2:], uint16(flag2))
	source[Query{3, -1, -1, true}] = flags
	source[Query{53, -1, -1, true}] = bytes.Clone(source[Query{53, -1, -1, true}])
	source[Query{53, -1, -1, true}][0] &^= 128
	data := make([]byte, 8)
	for i, n := range []int{control, 4321, 7, 1234} {
		binary.LittleEndian.PutUint16(data[2*i:], uint16(n))
	}
	source[Query{226, -1, -1, true}] = data
	return restoreReadback(t, source), source
}
func TestCylinderTransitionMatchesNativeHandlerAndPreservesSiblings(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../research/cylinder_transition_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var raw struct {
		SHA   string            `json:"exe_sha256"`
		Cases []json.RawMessage `json:"cases"`
	}
	if err = json.Unmarshal(data, &raw); err != nil || len(raw.Cases) != 288 || raw.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" {
		t.Fatal("native evidence", err)
	}
	baselines := map[[3]int]Readback{}
	for _, entry := range raw.Cases {
		var cells []json.RawMessage
		if err = json.Unmarshal(entry, &cells); err != nil || len(cells) != 5 {
			t.Fatal("case", err)
		}
		var numbers [4]int
		for i := range numbers {
			if err = json.Unmarshal(cells[i], &numbers[i]); err != nil {
				t.Fatal(err)
			}
		}
		var vector [4]int
		if err = json.Unmarshal(cells[4], &vector); err != nil {
			t.Fatal(err)
		}
		key := [3]int{numbers[0], numbers[1], numbers[2]}
		before, ok := baselines[key]
		if !ok {
			before, _ = transitionFixture(t, key[0], key[1], key[2])
			baselines[key] = before
		}
		doc := mustDoc(t, before.Data)
		setup, err := ReadChangeoverSetup(doc, before.Reads)
		if err != nil || setup.Transition == nil {
			t.Fatal("transition unavailable", err)
		}
		target, err := EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: setup.Speed, Delay: setup.Delay, TransitionInjections: &numbers[3]})
		if err != nil {
			t.Fatal(err)
		}
		if numbers[3] == 7 {
			if !bytes.Equal(before.Data, target) {
				t.Fatal("unchanged count reset custom control")
			}
			continue
		}
		v, old := documentValues(mustDoc(t, target)), documentValues(doc)
		for i, n := range vector {
			if v["Accensione-Cambio.Prt0025"+strconv.Itoa(i)] != strconv.Itoa(n) {
				t.Fatal("native vector mismatch", numbers, i)
			}
		}
		for k, want := range old {
			if k != "Accensione-Cambio.Prt00250" && k != "Accensione-Cambio.Prt00252" && k != "Generale.Ufficiale" && v[k] != want {
				t.Fatal("unrelated setting changed", k)
			}
		}
		if numbers[3] != 0 && numbers[3] != 15 {
			continue
		}
		plan, err := PlanRestore(before, target)
		if err != nil || len(plan.Writes) != 1 || plan.Writes[0].Record != 226 {
			t.Fatal("transition plan", err, plan.Writes)
		}
		_, source := transitionFixture(t, key[0], key[1], key[2])
		w := plan.Writes[0]
		source[w.Query], err = w.ApplyToRead(source[w.Query])
		if err != nil || len(source[w.Query]) != 8 {
			t.Fatal("vector encoding", err)
		}
		after := restoreReadback(t, source)
		cmp, err := CompareRestoreConfigurations(after.Data, target, after.Reads)
		if err != nil || len(cmp.Differences) != 0 {
			t.Fatal("full readback", err)
		}
	}
}
func TestCylinderTransitionAvailabilityCustomNoOpAndReview(t *testing.T) {
	t.Parallel()
	before, source := transitionFixture(t, 9344, 137, 1)
	doc := mustDoc(t, before.Data)
	setup, err := ReadChangeoverSetup(doc, before.Reads)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{-1, 16, 65536} {
		if _, err := EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: setup.Speed, Delay: setup.Delay, TransitionInjections: &n}); err == nil {
			t.Fatal("invalid count", n)
		}
	}
	count := 3
	target, err := EditChangeoverSetup(before.Data, ChangeoverEdit{Speed: setup.Speed, Delay: setup.Delay, TransitionInjections: &count})
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := CompareRestoreConfigurations(before.Data, target, before.Reads)
	if err != nil || len(cmp.Differences) != 2 || !cmp.CanRestore {
		t.Fatal("review", err, cmp)
	}
	labels := map[string]string{}
	for _, d := range cmp.Differences {
		labels[d.Label] = d.Detail
	}
	if labels["Changeover transition control"] == "" {
		t.Fatal("dependent clear not disclosed")
	}
	for _, bad := range [][]byte{{}, {0, 0}, bytes.Repeat([]byte{1}, 8)} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Record == 226 {
				reads[i].Data = bad
			}
		}
		if _, err := readCylinderTransition(doc, reads); err == nil {
			t.Fatal("malformed/stale vector accepted")
		}
	}
	for i := range before.Reads {
		if before.Reads[i].Record == 226 {
			before.Reads[i].Available = false
		}
	}
	missing, err := ReadChangeoverSetup(doc, before.Reads)
	if err != nil || missing.Transition != nil || missing.Speed != setup.Speed {
		t.Fatal("missing transition hid changeover", err)
	}
	binary.LittleEndian.PutUint16(source[Query{226, -1, -1, true}][4:], 40)
	custom := restoreReadback(t, source)
	count = 40
	noop, err := EditChangeoverSetup(custom.Data, ChangeoverEdit{Speed: setup.Speed, Delay: setup.Delay, TransitionInjections: &count})
	if err != nil || !bytes.Equal(noop, custom.Data) {
		t.Fatal("custom no-op normalized", err)
	}
}
