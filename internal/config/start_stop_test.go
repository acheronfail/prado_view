package config

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestStartStopMatchesNativeAndPreservesFlags(t *testing.T) {
	t.Parallel()
	b, e := os.ReadFile("../../research/start_stop_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var evidence struct {
		SHA          string              `json:"exe_sha256"`
		Cases        [][]json.RawMessage `json:"cases"`
		Capabilities [][]json.RawMessage `json:"capabilities"`
	}
	if e = json.Unmarshal(b, &evidence); e != nil || evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(evidence.Cases) != 192 || len(evidence.Capabilities) != 512 {
		t.Fatal("native evidence", e)
	}
	baselines := map[[2]int]Readback{}
	for _, row := range evidence.Cases {
		var flag1, flag2, flag3, flag4 int
		var enabled bool
		var after [2]int
		for i, d := range []any{&flag1, &flag2, &flag3, &flag4, &enabled, &after} {
			if e = json.Unmarshal(row[i], d); e != nil {
				t.Fatal(e)
			}
		}
		key := [2]int{flag1, flag2}
		before, ok := baselines[key]
		if !ok {
			before, _ = transitionFixture(t, flag1, flag2, 1)
			baselines[key] = before
		}
		doc := mustDoc(t, before.Data)
		for i := range doc {
			if doc[i].Name == "Generale" {
				for j := range doc[i].Entries {
					if doc[i].Entries[j].Key == "Flag3" {
						doc[i].Entries[j].Value = strconv.Itoa(flag3)
					}
					if doc[i].Entries[j].Key == "Flag4" {
						doc[i].Entries[j].Value = strconv.Itoa(flag4)
					}
				}
			}
		}
		data, e := EncodeDocument(doc)
		if e != nil {
			t.Fatal(e)
		}
		setup, e := ReadChangeoverSetup(doc, nil)
		if e != nil || setup.StartStop == nil {
			t.Fatal(e)
		}
		target, e := EditChangeoverSetup(data, ChangeoverEdit{Speed: setup.Speed, Delay: setup.Delay, StartStop: &enabled})
		if e != nil {
			t.Fatal(e)
		}
		old, v := documentValues(doc), documentValues(mustDoc(t, target))
		if v["Generale.Flag3"] != strconv.Itoa(after[0]) || v["Generale.Flag4"] != strconv.Itoa(after[1]) {
			t.Fatal("native flag mismatch", row)
		}
		for k, want := range old {
			if k != "Generale.Flag3" && k != "Generale.Ufficiale" && v[k] != want {
				t.Fatal("unrelated setting changed", k)
			}
		}
		if enabled == setup.StartStop.Enabled && !bytes.Equal(data, target) {
			t.Fatal("no-op changed flags")
		}
	}
	before, source := transitionFixture(t, 9344, 137, 1)
	doc := mustDoc(t, before.Data)
	flags := source[Query{192, -1, -1, true}]
	if len(flags) != 4 {
		t.Fatal("missing flags")
	}
	for _, row := range evidence.Capabilities {
		var available, want bool
		var value byte
		for i, d := range []any{&available, &value, &want} {
			if e = json.Unmarshal(row[i], d); e != nil {
				t.Fatal(e)
			}
		}
		reads := append([]ReadResult(nil), before.Reads...)
		for i := range reads {
			if reads[i].Query == (Query{194, -1, -1, true}) {
				reads[i].Available = available
				reads[i].Data = make([]byte, 30)
				reads[i].Data[7] = value
			}
		}
		result, e := readStartStopSetup(doc, reads)
		if (e == nil) != want || (result != nil && result.Enabled != (binary.LittleEndian.Uint16(flags)&4096 != 0)) {
			t.Fatal("native capability mismatch", available, value, e)
		}
	}
	// Short/stale flag words and short capabilities cannot become editable defaults.
	for _, q := range []Query{{192, -1, -1, true}, {194, -1, -1, true}} {
		for _, data := range [][]byte{nil, {1}, {1, 0, 0, 0}, {0, 0, 0}, {0, 0, 0, 0, 0}} {
			reads := append([]ReadResult(nil), before.Reads...)
			for i := range reads {
				if reads[i].Query == q {
					reads[i].Data = data
				}
			}
			if _, e := readStartStopSetup(doc, reads); e == nil {
				t.Fatal("malformed live option accepted", q, data)
			}
		}
	}
}
