package config

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"os"
	"testing"
)

func TestStrategyProfilesReadCompleteNativeAndComponentEvidence(t *testing.T) {
	t.Parallel()

	var core struct {
		SHA      string `json:"exe_sha256"`
		Baseline struct {
			Reads       int    `json:"read_descriptors"`
			Bindings    int    `json:"file_bindings"`
			Writes      int    `json:"write_calls"`
			ReadsSHA    string `json:"reads_sha256"`
			BindingsSHA string `json:"bindings_sha256"`
		} `json:"baseline"`
		Profiles []struct {
			Reads       bool              `json:"same_reads"`
			Bindings    bool              `json:"same_bindings"`
			Writes      bool              `json:"same_write_layout"`
			Differences []json.RawMessage `json:"other_value_differences"`
		} `json:"profiles"`
	}
	readEvidence := func(path string, out any) {
		t.Helper()
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(b, out); e != nil {
			t.Fatal(e)
		}
	}
	readEvidence("../../research/strategy_profile_evidence.json", &core)
	if core.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(core.Profiles) != 10 || core.Baseline.Reads != 395 || core.Baseline.Bindings != 1784 || core.Baseline.Writes != 774 {
		t.Fatal("incomplete native core evidence")
	}
	for _, p := range core.Profiles {
		if !p.Reads || !p.Bindings || !p.Writes || len(p.Differences) != 0 {
			t.Fatal("native profile differs")
		}
	}
	var previous struct {
		ReadsSHA    string `json:"read_descriptors_sha256"`
		BindingsSHA string `json:"file_bindings_sha256"`
	}
	readEvidence("../../research/engine_options_profile_evidence.json", &previous)
	if core.Baseline.ReadsSHA != previous.ReadsSHA || core.Baseline.BindingsSHA != previous.BindingsSHA {
		t.Fatal("strategy schema differs from established native layouts")
	}
	var components struct {
		SHA      string            `json:"binary_sha256"`
		Entries  int               `json:"component_entries"`
		EntrySHA string            `json:"entries_sha256"`
		Reads    []json.RawMessage `json:"observed_flag_word_reads"`
		Profiles []struct {
			SHA string `json:"entries_sha256"`
		} `json:"profiles"`
	}
	readEvidence("../../research/strategy_component_evidence.json", &components)
	if components.SHA != core.SHA || components.Entries != 553 || len(components.Reads) != 0 || len(components.Profiles) != 10 {
		t.Fatal("incomplete component evidence")
	}
	for _, p := range components.Profiles {
		if p.SHA != components.EntrySHA {
			t.Fatal("strategy component conversion differs")
		}
	}
	var oldComponents struct {
		SHA string `json:"entries_sha256"`
	}
	readEvidence("../../research/map_component_evidence.json", &oldComponents)
	if oldComponents.SHA != components.EntrySHA {
		t.Fatal("established component conversion differs")
	}

	_, s := restoreFixture(t)
	for mode := 0; mode < 5; mode++ {
		for _, turbo := range []bool{false, true} {
			f1, f2, f4 := uint16(9344), uint16(137), uint16(0)
			if mode == 2 || mode == 4 {
				f1 |= 64
			}
			if mode == 1 {
				f2 |= 16384
			}
			if mode == 3 || mode == 4 {
				f4 |= 64
			}
			if turbo {
				f2 |= 32
			}
			flags := make([]byte, 4)
			binary.LittleEndian.PutUint16(flags, f1)
			binary.LittleEndian.PutUint16(flags[2:], f2)
			s[Query{3, -1, -1, true}] = flags
			extra := make([]byte, 4)
			binary.LittleEndian.PutUint16(extra[2:], f4)
			s[Query{192, -1, -1, true}] = extra
			reader := NewReader(s, 0)
			doc, e := ReadDocument(context.Background(), reader, "0038340b", "strategy.ml8")
			if e != nil {
				t.Fatal(mode, turbo, e)
			}
			got, e := ReadInjectionStrategy(doc, reader.Results())
			if e != nil || got.Code != mode || got.Turbo != turbo {
				t.Fatal("strategy misread", mode, turbo, got, e)
			}
			data, e := EncodeDocument(doc)
			if e != nil {
				t.Fatal(e)
			}
			if !ordinaryFlag1(uint64(f1)) || !ordinaryFlag2(uint64(f2)) {
				target := mutateConfiguration(t, data, "Accensione-Cambio", "RitardoMinimoCambio", "31")
				cmp, e := CompareRestoreConfigurations(data, target, reader.Results())
				if e != nil || cmp.CanRestore || cmp.Blocked == 0 {
					t.Fatal("read support authorised editing", cmp, e)
				}
				if _, e = PlanRestore(Readback{Data: data, Reads: reader.Results()}, target); e == nil {
					t.Fatal("read-only profile planned a write")
				}
			}
		}
	}
}
func TestStrategyReadRejectsUnprovenRuntimeProfiles(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"missing-flags", "short-flags", "other-option", "other-sensor", "extended-protocol", "invalid-combination", "other-map", "other-diagnosis"} {
		t.Run(kind, func(t *testing.T) {
			_, s := restoreFixture(t)
			s[Query{3, -1, -1, true}] = []byte{0xc0, 0x24, 0x89, 0}
			s[Query{192, -1, -1, true}] = []byte{0, 0, 0, 0}
			version := byte(0)
			switch kind {
			case "missing-flags":
				delete(s, Query{192, -1, -1, true})
			case "short-flags":
				s[Query{192, -1, -1, true}] = []byte{0}
			case "other-sensor":
				s[Query{134, -1, -1, false}] = []byte{1, 0}
			case "other-option":
				s[Query{192, -1, -1, true}][0] = 4
			case "extended-protocol":
				version = 1
			case "invalid-combination":
				s[Query{3, -1, -1, true}][3] = 64
			case "other-map":
				s[Query{3, -1, -1, true}][0] = 0xd0
			case "other-diagnosis":
				s[Query{3, -1, -1, true}][2] = 0xa1
			}
			if _, e := ReadDocument(context.Background(), NewReader(s, version), "0038340b", "invalid.ml8"); e == nil {
				t.Fatal("unproven profile admitted")
			}
		})
	}
}
