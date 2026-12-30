package config

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"testing"
)

func filterFixture(t *testing.T) (Readback, restoreFixtureSource) {
	t.Helper()
	_, source := changeoverSetupFixture(t, 0)
	for i := 0; i < 12; i++ {
		row := make([]byte, 12)
		for c := range row {
			row[c] = byte(i*12 + c)
		}
		source[Query{113, i, -1, true}] = row
	}
	for _, record := range []uint16{61, 114, 115, 152} {
		count, width := 12, 2
		if record == 115 {
			width = 1
		}
		if record == 152 {
			count = 8
		}
		data := make([]byte, count*width)
		for i := 0; i < count; i++ {
			n := i*200 + 500
			if record == 61 {
				n = i*500 + 500
			}
			if record == 115 {
				n = i * 7
			}
			if width == 1 {
				data[i] = byte(n)
			} else {
				binary.LittleEndian.PutUint16(data[i*2:], uint16(n))
			}
		}
		source[Query{record, -1, -1, true}] = data
	}
	return restoreReadback(t, source), source
}

func TestInjectionFilterFileAndMatchingLiveRead(t *testing.T) {
	t.Parallel()
	before, _ := filterFixture(t)
	for _, reads := range [][]ReadResult{nil, before.Reads} {
		got, e := ReadInjectionFilter(mustDoc(t, before.Data), reads)
		if e != nil {
			t.Fatal(e)
		}
		if len(got.RPM) != 12 || len(got.Values) != 12 || got.RPM[11] != 6000 || got.TimeMS[11] != 2.7 || got.Release[11] != 77 || got.MaximumMS != 4.36 {
			t.Fatal(got)
		}
		for r, row := range got.Values {
			for c, v := range row {
				if v != float64(r*12+c)/5 {
					t.Fatal(r, c, v)
				}
			}
		}
	}
}

func TestInjectionFilterRejectsUnavailableMalformedAndStaleReads(t *testing.T) {
	t.Parallel()
	before, _ := filterFixture(t)
	for _, q := range []Query{{3, -1, -1, true}, {121, -1, -1, false}, {61, -1, -1, true}, {114, -1, -1, true}, {115, -1, -1, true}, {152, -1, -1, true}, {113, 0, -1, true}, {113, 11, -1, true}} {
		for mode := 0; mode < 3; mode++ {
			reads := append([]ReadResult{}, before.Reads...)
			found := false
			for i := range reads {
				if reads[i].Query == q {
					found = true
					reads[i].Data = append([]byte{}, reads[i].Data...)
					switch mode {
					case 0:
						reads[i].Available = false
					case 1:
						reads[i].Data = reads[i].Data[:len(reads[i].Data)-1]
					case 2:
						offset := 0
						if q.Record == 152 {
							offset = 12
						}
						reads[i].Data[offset] ^= 1
					}
				}
			}
			if !found {
				t.Fatal("missing fixture", q)
			}
			if _, e := ReadInjectionFilter(mustDoc(t, before.Data), reads); e == nil {
				t.Fatal("accepted absent/malformed/stale", q, mode)
			}
		}
	}
}

func TestInjectionFilterNativeConversionEvidence(t *testing.T) {
	t.Parallel()
	data, e := os.ReadFile("../../research/injection_filter_evidence.json")
	if e != nil {
		t.Fatal(e)
	}
	var proof struct {
		SHA                   string   `json:"exe_sha256"`
		Positions             [][3]int `json:"matrix_positions"`
		Matrix, Axis, Maximum [][3]float64
		Release               [][2]float64
		Widget                []float64 `json:"maximum_widget"`
	}
	if e = json.Unmarshal(data, &proof); e != nil || proof.SHA != "714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433" || len(proof.Positions) != 144 || len(proof.Matrix) != 256 || len(proof.Axis) != 3001 || len(proof.Release) != 256 || len(proof.Maximum) != 1500 || len(proof.Widget) != 1500 {
		t.Fatal("incomplete native evidence", e)
	}
	for _, r := range proof.Matrix {
		if math.Abs(r[2]-r[1]/5) > 1e-12 {
			t.Fatal("matrix", r)
		}
	}
	for _, r := range proof.Axis {
		if r[1] != math.Trunc(r[0]*1000) || math.Abs(r[2]-r[1]/1000) > 1e-12 {
			t.Fatal("axis", r)
		}
	}
	for _, r := range proof.Release {
		if r[0] != r[1] {
			t.Fatal("release", r)
		}
	}
	for i, r := range proof.Maximum {
		if extraTicks(r[0]) != uint16(r[1]) || math.Abs(math.Round(r[1]*.00256*50)/50-proof.Widget[i]) > 1e-10 {
			t.Fatal("maximum", r, proof.Widget[i])
		}
	}
}
