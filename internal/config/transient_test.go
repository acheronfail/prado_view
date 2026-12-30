package config

import (
	"bytes"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func transientFixture(t *testing.T, flag2 byte) (Readback, restoreFixtureSource) {
	t.Helper()
	_, source := restoreFixture(t)
	source[Query{3, -1, -1, true}] = []byte{128, 36, flag2, 0}
	source[Query{116, -1, -1, false}] = []byte{0}
	source[Query{180, -1, -1, false}] = []byte{0}
	return restoreReadback(t, source), source
}
func TestTransientDraftMatchesNativeSettersAndSignedReadback(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../research/transient_settings_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		SHA   string `json:"exe_sha256"`
		Cases []struct {
			Flag2     byte   `json:"flag2"`
			Record    uint16 `json:"record"`
			Requested int    `json:"requested"`
			Stored    int    `json:"stored"`
			Actual    int    `json:"actual"`
		} `json:"cases"`
	}
	if err = json.Unmarshal(data, &evidence); err != nil {
		t.Fatal(err)
	}
	if evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(evidence.Cases) != 402 {
		t.Fatal("native transient evidence mismatch")
	}
	baselines := map[byte]Readback{}
	for _, flag := range []byte{137, 129} {
		baselines[flag], _ = transientFixture(t, flag)
	}
	for _, c := range evidence.Cases {
		before := baselines[c.Flag2]
		doc, _ := OpenDocument(before.Data)
		var edit TransientEdit
		key := "Sez0003.Prt0003"
		if c.Record == 116 {
			edit.Acceleration = &c.Requested
		} else {
			key = "Emulazione.SmagrimentoMin"
			enabled := c.Requested != 0
			edit.IdleEnabled = &enabled
			if enabled {
				edit.IdlePercent = &c.Requested
			}
		}
		target, err := EditTransientSetup(before.Data, edit)
		if err != nil {
			t.Fatal(err)
		}
		afterDoc, _ := OpenDocument(target)
		v, old := documentValues(afterDoc), documentValues(doc)
		if v[key] != strconv.Itoa(c.Stored) || c.Actual != c.Stored {
			t.Fatal("native transient scale mismatch", c)
		}
		for k, want := range old {
			if k != key && k != "Generale.Ufficiale" && v[k] != want {
				t.Fatal("unrelated transient dependency", k)
			}
		}
		if c.Stored == 0 {
			if !bytes.Equal(target, before.Data) {
				t.Fatal("no-op changed file")
			}
			continue
		}
		// All402 values exercise complete draft preservation. Full planning/readback
		// covers signed boundaries, values near zero, native toggle6 and upper limits.
		representative := (c.Record == 116 && (c.Requested == -50 || c.Requested == -1 || c.Requested == 5 || c.Requested == 50)) || (c.Record == 180 && (c.Requested == 1 || c.Requested == 6 || c.Requested == 99))
		if !representative {
			continue
		}
		_, source := transientFixture(t, c.Flag2)
		plan, err := PlanRestore(before, target)
		if err != nil {
			t.Fatal(err)
		}
		if len(plan.Writes) != 1 || plan.Writes[0].Record != c.Record {
			t.Fatal("unexpected transient write")
		}
		w := plan.Writes[0]
		source[w.Query], err = w.ApplyToRead(source[w.Query])
		if err != nil {
			t.Fatal(err)
		}
		after := restoreReadback(t, source)
		cmp, err := CompareRestoreConfigurations(after.Data, target, after.Reads)
		if err != nil || len(cmp.Differences) != 0 {
			t.Fatal("transient readback differs", err)
		}
	}
}
func TestTransientToggleAndValidation(t *testing.T) {
	t.Parallel()
	before, _ := transientFixture(t, 137)
	enabled := true
	target, err := EditTransientSetup(before.Data, TransientEdit{IdleEnabled: &enabled})
	if err != nil {
		t.Fatal(err)
	}
	doc, _ := OpenDocument(target)
	settings, err := ReadTransientSetup(doc, nil)
	if err != nil || settings.IdleLeaning == nil || *settings.IdleLeaning != 6 {
		t.Fatal("native toggle default differs", err)
	}
	if _, err := EditTransientSetup(before.Data, TransientEdit{}); err == nil {
		t.Fatal("empty edit accepted")
	}
	for _, n := range []int{-51, 51} {
		if _, err := EditTransientSetup(before.Data, TransientEdit{Acceleration: &n}); err == nil {
			t.Fatal("invalid acceleration accepted")
		}
	}
	for _, n := range []int{0, 100} {
		if _, err := EditTransientSetup(before.Data, TransientEdit{IdlePercent: &n, IdleEnabled: &enabled}); err == nil {
			t.Fatal("invalid percentage accepted")
		}
	}
	enabled = false
	n := 6
	if _, err := EditTransientSetup(before.Data, TransientEdit{IdleEnabled: &enabled, IdlePercent: &n}); err == nil {
		t.Fatal("disabled percentage accepted")
	}
	baseline, _ := OpenDocument(before.Data)
	for _, record := range []uint16{3, 116, 180} {
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Record == record {
				reads[i].Data = append([]byte(nil), reads[i].Data...)
				reads[i].Data[0] ^= 1
			}
		}
		if _, err := ReadTransientSetup(baseline, reads); err == nil {
			t.Fatal("stale evidence accepted", record)
		}
	}
}
