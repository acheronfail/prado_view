package obd

import "testing"

func TestPradoSRSPossibleCounts(t *testing.T) {
	for _, pair := range []struct {
		request string
		id      byte
	}{{"21E1", 0xe1}, {"21E2", 0xe2}} {
		raw := srsFrame(0x61, pair.id, 1, 2)
		for _, frames := range [][]string{{raw}, {raw, raw}, {srsFrame(0x61, pair.id, 1)}, {srsFrame(0x7f, 0x21, 0x12)}} {
			r, err := parseSRS(pair.request, frames)
			if err != nil {
				t.Fatal(err)
			}
			if len(frames) == 1 && frames[0] == raw {
				if r.Count == nil || *r.Count != 1 || r.LocalData[0] != "01 02" {
					t.Fatal(r)
				}
			} else if r.Count != nil {
				t.Fatal(r)
			}
		}
	}
}

func TestPradoSRSChart(t *testing.T) {
	r, err := parseSRS("13", []string{srsFrame(0x53, 3, 0x80, 0x21, 0x81, 0x21, 0x91, 0x53)})
	if err != nil || len(r.Codes) != 3 || r.Codes[0].Meaning != "" || r.Codes[1].Flash != 26 || r.Codes[2].Flash != 25 {
		t.Fatal(r, err)
	}
	if len(pradoSRSChart) != 52 {
		t.Fatal(len(pradoSRSChart))
	}
	for code, entry := range pradoSRSChart {
		if code == "" || entry.name == "" || entry.flash < 11 {
			t.Fatal(code, entry)
		}
	}
	// A chart match must never make a previously ambiguous frame clearable.
	r, err = parseSRS("13", []string{srsFrame(0x53, 0x91, 0x54)})
	if err != nil || len(r.Candidates) > 0 || len(r.Codes) > 0 {
		t.Fatal(r, err)
	}
}
