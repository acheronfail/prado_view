package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func cutoffLeaningFixture(t *testing.T, flag1, flag2 int) (Readback, restoreFixtureSource) {
	t.Helper()
	_, source := transientFixture(t, byte(flag2))
	flags := make([]byte, 4)
	binary.LittleEndian.PutUint16(flags, uint16(flag1))
	binary.LittleEndian.PutUint16(flags[2:], uint16(flag2))
	source[Query{3, -1, -1, true}] = flags
	source[Query{136, -1, -1, false}] = []byte{100}
	source[Query{137, -1, -1, false}] = []byte{0}
	return restoreReadback(t, source), source
}
func TestCutoffLeaningNativeConversions(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../research/cutoff_leaning_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		SHA   string   `json:"exe_sha256"`
		Cases [][6]int `json:"cases"`
	}
	if err = json.Unmarshal(data, &evidence); err != nil || len(evidence.Cases) != 3072 || evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" {
		t.Fatal("native evidence", err)
	}
	docs := map[[2]int]Document{}
	for _, c := range evidence.Cases {
		key := [2]int{c[0], c[1]}
		doc, ok := docs[key]
		if !ok {
			before, _ := cutoffLeaningFixture(t, c[0], c[1])
			doc = mustDoc(t, before.Data)
			docs[key] = doc
		}
		field := "SmagrimentoRientroCutoff"
		if c[2] == 137 {
			field = "NumeroIniettateSmagrimento"
		}
		for i := range doc {
			if doc[i].Name == "Emulazione" {
				for j := range doc[i].Entries {
					if doc[i].Entries[j].Key == field {
						doc[i].Entries[j].Value = strconv.Itoa(c[4])
					}
				}
			}
		}
		setup, err := ReadTransientSetup(doc, nil)
		value := setup.CutoffCorrection
		if c[2] == 137 {
			value = setup.CutoffCorrectionInjections
		}
		if err != nil || value == nil || *value != c[5] || c[3] != c[5] {
			t.Fatal("native engineering conversion", c, err)
		}
	}
}
func TestCutoffLeaningPlansBackupReadbackAndCustomNoOp(t *testing.T) {
	t.Parallel()
	for _, f1 := range []int{9344, 1152, 1168} {
		for _, f2 := range []int{137, 129} {
			for _, values := range [][2]int{{-100, 1}, {-1, 254}, {100, 0}} {
				before, source := cutoffLeaningFixture(t, f1, f2)
				target, err := EditTransientSetup(before.Data, TransientEdit{CutoffCorrection: &values[0], CutoffCorrectionInjections: &values[1]})
				if err != nil {
					t.Fatal(err)
				}
				old, v := documentValues(mustDoc(t, before.Data)), documentValues(mustDoc(t, target))
				for k, want := range old {
					if k != "Emulazione.SmagrimentoRientroCutoff" && k != "Emulazione.NumeroIniettateSmagrimento" && k != "Generale.Ufficiale" && v[k] != want {
						t.Fatal("unrelated setting changed", k)
					}
				}
				if v["Emulazione.SmagrimentoRientroCutoff"] != strconv.Itoa(values[0]+100) || v["Emulazione.NumeroIniettateSmagrimento"] != strconv.Itoa(values[1]) {
					t.Fatal("encoded values differ")
				}
				plan, err := PlanRestore(before, target)
				if err != nil {
					t.Fatal(err)
				}
				for _, w := range plan.Writes {
					if w.Record != 136 && w.Record != 137 {
						t.Fatal("unexpected dependency", w.Record)
					}
					source[w.Query], err = w.ApplyToRead(source[w.Query])
					if err != nil {
						t.Fatal(err)
					}
				}
				after := restoreReadback(t, source)
				cmp, err := CompareRestoreConfigurations(after.Data, target, after.Reads)
				if err != nil || len(cmp.Differences) != 0 {
					t.Fatal("complete readback", err)
				}
			}
		}
	}
	_, source := cutoffLeaningFixture(t, 9344, 137)
	source[Query{136, -1, -1, false}] = []byte{255}
	source[Query{137, -1, -1, false}] = []byte{255}
	before := restoreReadback(t, source)
	correction, count := 155, 255
	noop, err := EditTransientSetup(before.Data, TransientEdit{CutoffCorrection: &correction, CutoffCorrectionInjections: &count})
	if err != nil || !bytes.Equal(noop, before.Data) {
		t.Fatal("custom no-op normalized", err)
	}
	for _, edit := range []TransientEdit{{CutoffCorrection: ptrInt(-101)}, {CutoffCorrection: ptrInt(101)}, {CutoffCorrectionInjections: ptrInt(-1)}, {CutoffCorrectionInjections: ptrInt(256)}} {
		if _, err := EditTransientSetup(before.Data, edit); err == nil {
			t.Fatal("invalid draft accepted")
		}
	}
	ordinary, _ := cutoffLeaningFixture(t, 9344, 137)
	if _, err := EditTransientSetup(ordinary.Data, TransientEdit{CutoffCorrectionInjections: &count}); err == nil {
		t.Fatal("new255 count accepted")
	}
}
func TestCutoffLeaningFreshAndIndependentAvailability(t *testing.T) {
	t.Parallel()
	before, _ := cutoffLeaningFixture(t, 9344, 137)
	doc := mustDoc(t, before.Data)
	for _, record := range []uint16{136, 137} {
		for _, bad := range [][]byte{{1}, {0, 0}, {}} {
			reads := append([]ReadResult(nil), before.Reads...)
			for i := range reads {
				if reads[i].Record == record {
					reads[i].Data = bad
				}
			}
			if _, err := ReadTransientSetup(doc, reads); err == nil {
				t.Fatal("stale/malformed evidence", record, bad)
			}
		}
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Record == record {
				reads[i].Available = false
			}
		}
		setup, err := ReadTransientSetup(doc, reads)
		if err != nil || setup.Acceleration == nil || (record == 136 && (setup.CutoffCorrection != nil || setup.CutoffCorrectionInjections == nil)) || (record == 137 && (setup.CutoffCorrectionInjections != nil || setup.CutoffCorrection == nil)) {
			t.Fatal("availability inferred from defaults or hid other controls", record, err)
		}
	}
}
