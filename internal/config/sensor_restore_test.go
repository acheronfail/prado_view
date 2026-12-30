package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"
)

func TestCanonicalRestoreBankLayoutMatchesNativeAcrossSensorProfiles(t *testing.T) {
	t.Parallel()
	data, e := os.ReadFile("../../research/sensor_restore_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var evidence struct {
		SHA   string `json:"exe_sha256"`
		Cases []struct {
			Selector     uint16
			Helper       string `json:"bank_helper"`
			Flags        int    `json:"bank_flags"`
			Width        int    `json:"bank_width"`
			Count        int    `json:"bank_count"`
			Values       []int  `json:"bank_values"`
			Buffer       int    `json:"bank_buffer"`
			Ordered      bool   `json:"sensor_before_bank"`
			LegacyWrites int    `json:"legacy_unsigned_axis_writes"`
		}
	}
	if e = json.Unmarshal(data, &evidence); e != nil {
		t.Fatal(e)
	}
	if evidence.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(evidence.Cases) != 21 {
		t.Fatal("native canonical loader evidence mismatch")
	}
	_, source := restoreFixture(t)
	seen := map[uint16]bool{}
	for _, c := range evidence.Cases {
		t.Run(fmt.Sprint(c.Selector), func(t *testing.T) {
			if seen[c.Selector] || c.Selector&31 > 6 || c.Selector>>5 > 2 {
				t.Fatal("invalid native selector matrix")
			}
			seen[c.Selector] = true
			if c.Helper != "0x550a9c" || c.Flags&1024 == 0 || c.Width != 1 || c.Count != 12 || c.Buffer != 0x2684 || !c.Ordered || c.LegacyWrites != 0 || len(c.Values) != 12 {
				t.Fatal("native bank write is not the canonical signed vector", c)
			}
			bank := make([]byte, 12)
			for i, v := range c.Values {
				if v != i-6 {
					t.Fatal("native file loader did not preserve signed trim", i, v)
				}
				bank[i] = byte(int8(v))
			}
			source[Query{134, -1, -1, false}] = []byte{byte(c.Selector), 0}
			source[Query{158, -1, -1, true}] = bank
			current := restoreReadback(t, source)
			// Exercise the existing canonical vector planner on each newly readable
			// profile. A one-field change must retain all eleven neighbouring trims.
			target := mutateConfiguration(t, current.Data, "Iniezione", "CorrSecondaBancata4", "-1")
			plan, e := PlanRestore(current, target)
			if e != nil {
				t.Fatal(e)
			}
			if len(plan.Writes) != 1 {
				t.Fatal("unexpected bank restore operations", plan.Writes)
			}
			w := plan.Writes[0]
			if w.Record != 158 || !w.Vector || w.Row != -1 || w.Column != -1 || len(w.Data) != 12 {
				t.Fatal("legacy axis-shaped writes emitted", w)
			}
			for i, v := range w.Data {
				want := i - 6
				if i == 4 {
					want = -1
				}
				if int(int8(v)) != want {
					t.Fatal("neighbour bank trim corrupted", i, v)
				}
			}
			changed := mutateConfiguration(t, current.Data, "Temperatura", "TipoSensoreTemperaturaGas", strconv.Itoa(7))
			if _, e := PlanRestore(current, changed); e == nil {
				t.Fatal("unknown sensor selector accepted")
			}
		})
	}
}
