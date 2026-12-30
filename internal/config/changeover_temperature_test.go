package config

import (
	"testing"
)

func TestReducerTemperatureRequiresFreshDefaultProfile(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"supported", "missing", "sensor", "custom", "malformed", "out-of-range"} {
		t.Run(kind, func(t *testing.T) {
			reads := []ReadResult{{Query: Query{16, -1, -1, false}, Available: true, Data: []byte{64, 6}}, {Query: Query{17, -1, -1, false}, Available: true, Data: []byte{30}}, {Query: Query{15, -1, -1, false}, Available: true, Data: []byte{113}}, {Query: Query{3, -1, -1, true}, Available: true, Data: []byte{128, 36, 137, 0}}, {Query: Query{134, -1, -1, false}, Available: true, Data: []byte{0}}}
			switch kind {
			case "missing":
				reads[2].Available = false
			case "sensor":
				reads[4].Data = []byte{1}
			case "custom":
				reads[3].Data[2] |= 4
			case "malformed":
				reads[2].Data = []byte{113, 0}
			case "out-of-range":
				reads[2].Data = []byte{0}
			}
			c, err := ReadChangeover(reads)
			if err != nil {
				t.Fatal(err)
			}
			if kind == "supported" {
				if c.Temperature == nil || *c.Temperature != 113 {
					t.Fatal(c)
				}
			} else if c.Temperature != nil {
				t.Fatal("unsupported threshold exposed", c)
			}
		})
	}
}
func TestReducerRawValuePreservedAndOptionalForOlderClients(t *testing.T) {
	t.Parallel()
	raw := uint16(117)
	old := Changeover{Speed: 1600, Delay: 30, Temperature: &raw}
	desired := old
	desired.Delay = 31
	writes := desired.ChangesFrom(old)
	if len(writes) != 1 || writes[0].Record != 17 {
		t.Fatal(writes)
	}
	if !(Changeover{Speed: 1600, Delay: 30}).Matches(old) {
		t.Fatal("legacy client requires temperature")
	}
	different := uint16(118)
	desired = old
	desired.Temperature = &different
	if desired.Matches(old) || len(desired.ChangesFrom(old)) != 1 || desired.ChangesFrom(old)[0].Record != 15 {
		t.Fatal(desired)
	}
	for _, invalid := range []uint16{0, 8, 248, 256} {
		c := old
		c.Temperature = &invalid
		if c.Validate() == nil {
			t.Fatal(invalid)
		}
	}
}
