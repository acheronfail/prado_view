package obd

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
)

// Individual responses from the GRJ120 drive, without journal metadata.
// The ELM uses headers off for the engine and full KWP frames elsewhere.
func TestGRJPowertrainCapture(t *testing.T) {
	replies := map[string]string{
		"0100": "4100BF9FA891", "0120": "412011000000", "0101": "410100",
		"07": "47000000000000", "13": "53000000000000", "0113": "411333",
		"01A0": "41A0E0C1", "01C0": "41C00020A161", "01E0": "41E0911205F0",
		"01CB": "41CB00000000", "01D1": "41D101", "01D3": "41D33641333230",
		"01D8": "41D811", "01DA": "41DA00000000147E", "01DB": "41DB0000001E147E",
		"01E1": "41E10000", "01EC": "41EC00", "01F6": "41F600",
		"020000": "4200007F9A0001", "022000": "42200000000000", "020200": "4202000000",
	}
	for _, scope := range []string{"all", "codes", "monitors", "sensors", "toyota"} {
		t.Run(scope, func(t *testing.T) {
			c, elm := engineFixture(replies)
			report, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: scope}, nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[string]bool{}
			for _, q := range elm.commands {
				if seen[q] || q == "01B4" || q == "01B6" || q == "020500" || q == "020C00" {
					t.Fatal("unexpected request", q, elm.commands)
				}
				seen[q] = true
			}
			read := func(q string) DiagnosticRead { return lookupRead(t, report, q) }
			if scope != "toyota" {
				status := read("0101")
				if status.Status != "ok" || status.MIL == nil || *status.MIL || *status.DTCCount != 0 || len(status.Fields) != 2 || !strings.Contains(status.Note, "readiness") {
					t.Fatal(status)
				}
			}
			if scope == "all" || scope == "codes" {
				if r := read("03"); r.Status != "no_data" || !strings.Contains(r.Note, "0101 reported 0") {
					t.Fatal(r)
				}
				if r := read("07"); r.Status != "ok" || len(r.Codes) != 0 {
					t.Fatal(r)
				}
				if r := read("13"); r.Status != "ok" || len(r.Codes) != 0 || !strings.Contains(r.Note, "01E1") {
					t.Fatal(r)
				}
				if r := read("020200"); r.Fields[0].Value != "No frame stored" {
					t.Fatal(r)
				}
			}
			if scope == "all" || scope == "toyota" {
				if r := read("01A0"); r.Status != "raw" || !r.Page || r.Watchable || len(r.Supported) > 0 || r.Data[0] != "E0 C1" {
					t.Fatal(r)
				}
				if r := read("01D1"); r.Fields[0].Value != "No EGR" || !r.Fields[0].Candidate {
					t.Fatal(r)
				}
				if r := read("01D3"); r.Status != "raw" || r.Fields[0].Value != "6A320" {
					t.Fatal(r)
				}
				if r := read("01D8"); r.Status != "raw" || r.Fields[0].Value != "Set A.0, A.4" || !r.Watchable {
					t.Fatal(r)
				}
				for _, q := range []string{"01DA", "01DB"} {
					r := read(q)
					if r.Status != "ok" || len(r.Fields) != 3 || !r.Fields[2].Candidate ||
						r.Fields[2].Value != "32.01904297" || r.Fields[2].Unit != "%" {
						t.Fatal(r)
					}
				}
				if r := read("01DB"); r.Fields[1].Value != "0.29296875" || !r.Watchable {
					t.Fatal(r)
				}
				if r := read("01CB"); r.Status != "raw" || !r.Watchable || len(r.Fields) != 0 {
					t.Fatal(r)
				}
			}
			if scope == "all" || scope == "monitors" {
				if r := read("050020"); r.Status != "no_data" || !strings.Contains(r.Name, "B2S2") {
					t.Fatal(r)
				}
				for _, q := range []string{"01EC", "01F6"} {
					if r := read(q); r.Status != "ok" || !r.Fields[0].Candidate || r.Fields[1].Value != "Complete" {
						t.Fatal(r)
					}
				}
			}
		})
	}
}

func TestGRJLimitShortAndEmptyDecodes(t *testing.T) {
	for _, tc := range []struct{ q, reply, status string }{
		{"0101", "410181", "ok"}, {"0101", "41010000", "invalid"}, {"0101", "4101000000", "invalid"},
		{"0141", "414100", "invalid"}, {"01A0", "41A0E0", "invalid"}, {"01A0", "41A0000000", "invalid"},
		{"01C0", "41C0E0C1", "invalid"}, {"01D3", "41D30141424344", "raw"}, {"01D1", "41D10001", "invalid"},
	} {
		c, _ := engineFixture(map[string]string{"0100": "410080000001", "0120": "412000000001", "0140": "414080000000", "01C0": "41C00020A161", tc.q: tc.reply})
		report, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "all"}, nil)
		r := lookupRead(t, report, tc.q)
		if err != nil || r.Status != tc.status || (r.Status != "ok" && (len(r.Fields) != 0 || r.MIL != nil || r.DTCCount != nil)) {
			t.Fatal(tc, r, err)
		}
		if r.Status == "ok" && (!*r.MIL || *r.DTCCount != 1) {
			t.Fatal(r)
		}
	}
	for _, counts := range []string{"NO DATA", "41E100", "41E10100", "41E10001", "41E1000000"} {
		c, _ := engineFixture(map[string]string{"01E0": "41E080000000", "01E1": counts, "13": "53000000000000"})
		r, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "codes"}, nil)
		if row := lookupRead(t, r, "13"); err != nil || row.Status != "raw" || len(row.Codes) > 0 {
			t.Fatal(counts, row, err)
		}
	}
	c, elm := engineFixture(map[string]string{"01B4": "41B47530", "01B6": "41B65046400110"})
	r, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "atf-cruise"}, nil)
	if err != nil || strings.Join(elm.commands, " ") != "01B4 01B6" || !r.Reads[0].Watchable || !r.Reads[1].Watchable {
		t.Fatal(r, err)
	}
}

func TestGRJBodyInitRetry(t *testing.T) {
	synctest.Test(t, checkBodyInitRetry)
}

func checkBodyInitRetry(t *testing.T) {
	for _, tc := range []struct {
		scope, q, payload string
		addr              byte
	}{
		{"body", "2100", "610000000000", 0x40}, {"body-switches", "21E2", "61E20080", 0x40}, {"door", "2100", "610000000000", 0xa1},
	} {
		for _, retry := range []string{"BUS INIT: ...ERROR", "NO DATA", "?", moduleFrame(0x58, tc.payload), "BUS INIT: ...OK\r" + moduleFrame(tc.addr, tc.payload)} {
			c, e := moduleFixture(tc.addr)
			e.replies[tc.q] = "BUS INIT: ...ERROR"
			e.hook = func() {
				if e.commands[len(e.commands)-1] == "ATKW0" {
					e.replies[tc.q] = retry
				}
			}
			r, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: tc.scope}, nil)
			got := lookupRead(t, r, tc.q)
			wire := strings.Join(e.commands[10:], " ")
			if !strings.HasPrefix(wire, fmt.Sprintf("%s ATPC ATTP4 ATIB96 ATIIA%02X ATSH81%02XF0 ATST50 ATAT0 ATKW0 ATSI %s ", tc.q, tc.addr, tc.addr, tc.q)) ||
				!strings.HasSuffix(wire, "ATKW1 ATPC") || len(got.InitialLines) != 1 || got.InitialLines[0] != "BUS INIT: ...ERROR" {
				t.Fatal(tc, r, wire)
			}
			if strings.Contains(retry, "OK") {
				if err != nil || got.Status != "ok" {
					t.Fatal(got, err)
				}
			} else if !errors.Is(err, errTarget) || len(r.Reads) != 1 || (got.Status == "init_failed") != (retry == "BUS INIT: ...ERROR") {
				t.Fatal(err, got)
			}
		}
	}
	c, e := moduleFixture(0x40)
	e.replies["2100"] = "BUS INIT: ...ERROR"
	e.replies["ATKW0"] = "?"
	r, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "body"}, nil)
	if !errors.Is(err, errTarget) || len(r.Reads) != 1 || !strings.Contains(r.Error, "ATKW0") || strings.Count(strings.Join(e.commands, " "), "2100") != 1 {
		t.Fatal(r, e.commands)
	}
	for _, addr := range []byte{0x29, 0x38, 0x58} {
		c, e = moduleFixture(addr)
		e.replies["2100"] = "BUS INIT: ...ERROR"
		r, err = c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: map[byte]string{0x29: "abs", 0x38: "suspension", 0x58: "srs-data"}[addr]}, nil)
		if !errors.Is(err, errTarget) || len(r.Reads) != 1 || strings.Join(e.commands[10:], " ") != "2100 ATPC" {
			t.Fatal(r, e.commands)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	c, e = moduleFixture(0x40)
	e.replies["2100"] = "BUS INIT: ...ERROR"
	e.hook = func() {
		if e.commands[len(e.commands)-1] == "ATST50" {
			cancel()
		}
	}
	if _, err = c.ReadDiagnostics(ctx, DiagnosticPlan{Scope: "body"}, nil); !errors.Is(err, context.Canceled) || slices.Contains(e.commands, "ATKW0") {
		t.Fatal(err, e.commands)
	}
}

func TestGRJChassisCodes(t *testing.T) {
	c, e := moduleFixture(0x29)
	for cmd, line := range map[string]string{
		"2100": "BUS INIT: ...OK\r86F029610000AC0001AD", "2120": "86F0296120F001000011",
		"21E1": "83F02961E102E0", "13": "85F0295352235241F9", "210E": "84F029610E83FF8E",
		"2130": moduleFrame(0x29, "6130ABCD"),
	} {
		e.replies[cmd] = line
	}
	r, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "abs"}, nil)
	code := lookupRead(t, r, "13")
	if err != nil || len(code.Codes) != 2 || code.Codes[0].Code != "C1223" || code.Codes[1].Code != "C1241" ||
		!strings.Contains(code.Note, "matches") || !strings.Contains(lookupRead(t, r, "210E").Note, "limit") || lookupRead(t, r, "2130").Status != "raw" {
		t.Fatal(r, err)
	}
	e.replies["21E1"] = moduleFrame(0x29, "61E101")
	r, err = c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "abs"}, nil)
	if err != nil || lookupRead(t, r, "13").Status != "incomplete" {
		t.Fatal(r, err)
	}
	c, e = moduleFixture(0x38)
	e.replies["2100"] = "86F03861003E85500022"
	e.replies["21E1"] = "83F03861E101EE"
	e.replies["13"] = "83F0385357358A"
	r, err = c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "suspension"}, nil)
	code = lookupRead(t, r, "13")
	if err != nil || code.Status != "ok" || len(code.Codes) != 1 || code.Codes[0].Code != "C1735" || !strings.Contains(code.Codes[0].Meaning, "circuit") {
		t.Fatal(code, err)
	}
}

func TestGRJSRSUnqualifiedLists(t *testing.T) {
	for _, pair := range []string{"539153", "53019153"} {
		c, e := moduleFixture(0x58)
		e.replies["130000"] = "BUS INIT: ...OK\r" + moduleFrame(0x58, pair)
		e.replies["1300FF"] = moduleFrame(0x58, pair)
		r, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "srs-lists"}, nil)
		if err != nil || len(r.Reads) != 2 || strings.Join(e.commands[10:], " ") != "130000 1300FF ATPC" {
			t.Fatal(r, err)
		}
		for _, read := range r.Reads {
			if read.Status != "ok" || len(read.Codes) != 1 || read.Codes[0].Code != "B1153" || !read.Codes[0].Candidate || !read.SelectorOmitted || !strings.Contains(read.Note, "not echoed") || read.Watchable {
				t.Fatal(read)
			}
		}
	}
	for _, bad := range []string{"83F05853915303", "539153", moduleFrame(0x40, "539153"), moduleFrame(0x58, "5300FF9153"),
		moduleFrame(0x58, "539154"), moduleFrame(0x58, "530191"), moduleFrame(0x58, "539153") + "\r" + moduleFrame(0x58, "5300009153"),
		moduleFrame(0x58, "5300009153") + "\r" + moduleFrame(0x58, "539153"), moduleFrame(0x58, "539153") + "\rNO DATA"} {
		c, e := moduleFixture(0x58)
		e.replies["130000"] = bad
		r, _ := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "srs-lists"}, nil)
		if row := lookupRead(t, r, "130000"); row.Status != "invalid" || row.SelectorOmitted || len(row.Codes) > 0 {
			t.Fatal(bad, row)
		}
	}
}

func TestGRJSRSDataBoundedByMaskAndProfile(t *testing.T) {
	for _, tc := range []struct{ mask, requests string }{
		{"86F0586100B0FE0000DD", "2100 2101 2103 2104 2109 210A 210B 210C 210D 210E 210F"},
		{moduleFrame(0x58, "6100C0000001"), "2100 2101"},
		{moduleFrame(0x58, "6100B0FE"), "2100"},
		{"NO DATA", "2100"},
	} {
		c, e := moduleFixture(0x58)
		e.replies["2100"] = tc.mask
		e.replies["2101"] = moduleFrame(0x58, "610100FF")
		r, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "srs-data"}, nil)
		if err != nil || strings.Join(e.commands[10:], " ") != tc.requests+" ATPC" {
			t.Fatal(r, err, e.commands)
		}
		if len(r.Reads) > 1 {
			if x := r.Reads[1]; x.Status != "raw" || x.Data[0] != "00 FF" || x.Watchable {
				t.Fatal(x)
			}
		}
	}
}

func TestP3VVTBounds(t *testing.T) {
	for _, id := range []byte{0xda, 0xdb} {
		r := DiagnosticRead{Status: "ok"}
		if err := decodeToyota(&r, id, []byte{0x18, 0, 0x18, 0, 0x40, 0}); err != nil || r.Status != "ok" || r.Fields[0].Value != "60" || r.Fields[1].Value != "60" || r.Fields[2].Value != "100" {
			t.Fatal(r, err)
		}
		for _, pos := range []int{1, 3, 5} {
			r = DiagnosticRead{Status: "ok"}
			d := []byte{0x18, 0, 0x18, 0, 0x40, 0}
			d[pos]++
			if err := decodeToyota(&r, id, d); err != nil || r.Status != "raw" || len(r.Fields) != 0 {
				t.Fatal(r, err)
			}
		}
	}
}

func TestGRJSeparatedInit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, si := range []string{"BUS INIT: ...ERROR", "?", "BUS INIT: ...OK", "OK", "UNEXPECTED"} {
			c, e := moduleFixture(0x40)
			e.replies["21E2"] = "BUS INIT: ...ERROR"
			e.replies["ATSI"] = si
			e.replies["ATTP5"] = "OK"
			e.replies["ATFI"] = "BUS INIT: ...ERROR"
			e.hook = func() {
				if e.commands[len(e.commands)-1] == "ATSI" {
					e.replies["21E2"] = moduleFrame(0x40, "61E20080")
				}
			}
			r, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "body-switches"}, nil)
			row := lookupRead(t, r, "21E2")
			wire := strings.Join(e.commands, " ")
			if !strings.HasSuffix(wire, "ATKW1 ATPC") || row.DurationMS < 5100 {
				t.Fatal(wire, row)
			}
			if si == "BUS INIT: ...ERROR" || si == "UNEXPECTED" {
				if !errors.Is(err, errTarget) || row.Status != "init_failed" || strings.Count(wire, "21E2") != 1 || row.Lines[0] != si {
					t.Fatal(wire, row, err)
				}
			} else if err != nil || row.Status != "ok" || strings.Count(wire, "21E2") != 2 || si != "?" && row.DurationMS < 5350 {
				t.Fatal(wire, row, err)
			}
		}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		c, e := moduleFixture(0xa1)
		e.replies["2100"] = "BUS INIT: ...ERROR"
		e.hook = func() {
			if e.commands[len(e.commands)-1] == "ATKW0" {
				cancel()
			}
		}
		_, err := c.ReadDiagnostics(ctx, DiagnosticPlan{Scope: "door"}, nil)
		if !errors.Is(err, context.Canceled) || slices.Contains(e.commands, "ATSI") || !strings.HasSuffix(strings.Join(e.commands, " "), "ATKW1 ATPC") {
			t.Fatal(e.commands, err)
		}
	})
}

func TestGRJSupportGaps(t *testing.T) {
	for _, tc := range []struct{ mask, count, reply, want string }{
		{"BF9FA891", "00", "NO DATA", "profile_silence"},
		{"BF9FA891", "81", "NO DATA", ""},
		{"BF9FA890", "00", "NO DATA", ""},
		{"BF9FA891", "00", "7F0311", "unsupported"},
		{"BF9FA891", "00", "7F0322", ""},
		{"BF9FA891", "00", "7F0311\r430000", ""},
		{"BF9FA891", "00", "43000000000000", ""},
	} {
		c, _ := engineFixture(map[string]string{"0100": "4100" + tc.mask, "0101": "4101" + tc.count, "03": tc.reply})
		r, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "codes"}, nil)
		if got := lookupRead(t, r, "03"); err != nil || got.Availability != tc.want {
			t.Fatal(tc, got, err)
		}
	}
}

func TestGRJDirectGroups(t *testing.T) {
	for _, mask := range []string{"E0C1", "E0C0", "00000000"} {
		c, e := engineFixture(map[string]string{"01A0": "41A0" + mask, "01B1": "41B101", "01B7": "41B7648081", "01B8": "41B86480", "01BC": "41BC03"})
		r, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "toyota"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, q := range strings.Fields("01A9 01B1 01B2 01B3 01B7 01B8 01BC 01BD 01BE") {
			if slices.Contains(e.commands, q) != (mask == "E0C1") {
				t.Fatal(q, e.commands)
			}
		}
		if mask != "E0C1" {
			continue
		}
		if lookupRead(t, r, "01B1").Fields[0].Value != "NG" || lookupRead(t, r, "01BC").Fields[0].Value != "150" || lookupRead(t, r, "01B8").Status != "invalid" {
			t.Fatal(r)
		}
		f := lookupRead(t, r, "01B7").Fields
		if len(f) != 3 || !f[0].Candidate || f[0].Value != "0.5" || f[2].Value != "0.14" {
			t.Fatal(f)
		}
	}
}

func TestGRJTextAndLimits(t *testing.T) {
	c, e := moduleFixture(0x58)
	e.replies["2100"] = "86F0586100B0FE0000DD"
	for q, payload := range map[string]string{"2101": "00000000", "2103": "00", "2104": "FF000100", "2109": "3630303130", "210A": "FF30303130", "210B": "3030304642"} {
		e.replies[q] = moduleFrame(0x58, "61"+q[2:]+payload)
	}
	r, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "srs-data"}, nil)
	if err != nil || lookupRead(t, r, "2104").Fields[0].Value != "FF" || lookupRead(t, r, "2109").Fields[0].Value != "60010" || lookupRead(t, r, "210B").Fields[0].Value != "000FB" || len(lookupRead(t, r, "210A").Fields) != 0 {
		t.Fatal(r, err)
	}
	for _, row := range r.Reads[1:] {
		if row.Status == "ok" || row.Watchable || len(row.Codes) > 0 {
			t.Fatal(row)
		}
	}
	for _, tc := range []struct {
		id            byte
		data          []byte
		status, value string
	}{
		{0x30, []byte("60230"), "raw", "60230"}, {14, []byte{0x83, 0xff}, "raw", ""}, {14, []byte{0x7c, 0}, "raw", ""}, {14, []byte{0x80, 0}, "ok", "0"},
	} {
		x := DiagnosticRead{Status: "ok"}
		if err := (p3Data{&x, tc.data}).brakes(tc.id); err != nil || x.Status != tc.status || tc.value == "" && len(x.Fields) > 0 || tc.value != "" && x.Fields[0].Value != tc.value {
			t.Fatal(tc, x, err)
		}
	}
}

func TestGRJFastBodyInit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, tc := range []struct {
			scope, q, payload string
			addr              byte
		}{
			{"body", "2100", "610000000000", 0x40}, {"body-switches", "21E2", "61E210800081", 0x40}, {"door", "2100", "610010000000", 0xa1},
		} {
			for _, fi := range []string{"OK", "BUS INIT: ...OK", "?", "BUS INIT: ...ERROR", "OK\rNO DATA", "wrong source", "rejected protocol", "cancel"} {
				c, e := moduleFixture(tc.addr)
				ctx, cancel := context.WithCancel(t.Context())
				e.replies[tc.q] = "BUS INIT: ...ERROR"
				e.replies["ATSI"] = "BUS INIT: ...ERROR"
				e.replies["ATTP5"] = "OK"
				e.replies["ATFI"] = fi
				e.replies["2104"] = moduleFrame(tc.addr, "610480")
				e.replies["13"] = moduleFrame(tc.addr, "539211")
				if fi == "rejected protocol" {
					e.replies["ATTP5"] = "?"
				}
				e.hook = func() {
					if e.commands[len(e.commands)-1] == "ATFI" {
						e.replies[tc.q] = moduleFrame(tc.addr, tc.payload)
						if fi == "wrong source" {
							e.replies["ATFI"] = "OK"
							e.replies[tc.q] = moduleFrame(0x58, tc.payload)
						}
						if fi == "cancel" {
							e.replies["ATFI"] = "OK"
							cancel()
						}
					}
				}
				r, err := c.ReadDiagnostics(ctx, DiagnosticPlan{Scope: tc.scope}, nil)
				cancel()
				row := lookupRead(t, r, tc.q)
				wire := strings.Join(e.commands, " ")
				if !strings.HasSuffix(wire, "ATKW1 ATPC") || len(row.SlowInitLines) != 1 || len(row.InitialLines) != 1 || strings.Count(wire, "ATFI") > 1 {
					t.Fatal(wire, row)
				}
				if fi != "rejected protocol" && (!strings.Contains(wire, fmt.Sprintf("ATSI ATPC ATKW1 ATTP5 ATIB96 ATSH81%02XF0 ATAT0 ATST50 ATFI", tc.addr)) || len(row.FastInitLines) == 0) {
					t.Fatal(wire, row)
				}
				switch fi {
				case "OK", "BUS INIT: ...OK":
					if err != nil || row.Status != "ok" || strings.Count(wire, tc.q) != 2 {
						t.Fatal(wire, err, row)
					}
					if tc.scope == "door" && lookupRead(t, r, "2104").Fields[7].Value != "On" {
						t.Fatal(r)
					}
					if tc.scope == "body" && lookupRead(t, r, "13").Codes[0].Meaning != "Driver door ECU communication stopped" {
						t.Fatal(r)
					}
				case "wrong source":
					if !errors.Is(err, errTarget) || row.Status != "invalid" || len(r.Reads) != 1 {
						t.Fatal(wire, err, row)
					}
				case "cancel":
					if !errors.Is(err, context.Canceled) || strings.Count(wire, tc.q) != 1 {
						t.Fatal(wire, err)
					}
				default:
					if !errors.Is(err, errTarget) || row.Status != "init_failed" || strings.Count(wire, tc.q) != 1 || len(r.Reads) != 1 {
						t.Fatal(wire, err, row)
					}
				}
			}
		}
	})
}

func TestGRJSilent80(t *testing.T) {
	for _, tc := range []struct {
		mask, high, short string
		direct            bool
	}{
		{"BF9FA891", "NO DATA", "E0C1", true},
		{"BF9FA891", "418000000000", "E0C1", false},
		{"BF9FA891", "418080000000", "E0C1", false},
		{"BF9FA891", "7F0112", "E0C1", false},
		{"BF9FA890", "NO DATA", "E0C1", false},
		{"BF9FA891", "NO DATA", "E0C0", false},
	} {
		c, e := engineFixture(map[string]string{"0100": "4100" + tc.mask, "0180": tc.high, "01A0": "41A0" + tc.short, "0181": "4181A0", "0189": "4189010000", "019B": "419B32", "01A9": "41A91377", "01BE": "7F0112"})
		r, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "toyota"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, q := range strings.Fields("0181 0182 0183 0184 0185 0186 0187 0188 0189 0194 0195 019B") {
			want := tc.direct || q == "0181" && tc.high == "418080000000"
			if slices.Contains(e.commands, q) != want || strings.Count(strings.Join(e.commands, " "), q) > 1 {
				t.Fatal(tc, q, e.commands)
			}
		}
		if tc.short == "E0C1" {
			for _, q := range strings.Fields("01B1 01B7 01B8 01BC 01BD") {
				if row := lookupRead(t, r, q); row.Status != "no_data" || (row.Availability == "profile_silence") != (tc.mask == "BF9FA891") {
					t.Fatal(row)
				}
			}
			if row := lookupRead(t, r, "01BE"); row.Availability != "unsupported" {
				t.Fatal(row)
			}
		}
		if tc.direct {
			for q, val := range map[string]string{"0181": "12.5", "0189": "On", "019B": "10", "01A9": "0.15571875"} {
				row := lookupRead(t, r, q)
				if !row.Watchable || row.Fields[0].Value != val || !row.Fields[0].Candidate {
					t.Fatal(row)
				}
			}
			if lookupRead(t, r, "0182").Watchable || len(lookupRead(t, r, "0180").Supported) > 0 {
				t.Fatal("invented support")
			}
		}
	}
}

func TestGRJSwitchesWithSilentPage(t *testing.T) {
	for _, tc := range []struct {
		scope, page, request, proof, payload string
		addr                                 byte
	}{
		{"body", "21E0", "21E2", "2100", "610000000000", 0x40},
		{"door", "2100", "2104", "21E1", "61E100", 0xa1},
	} {
		for _, test := range []struct {
			page        string
			proof, want bool
		}{
			{"NO DATA", true, true}, {"NO DATA", false, false}, {moduleFrame(tc.addr, "7F2112"), true, false}, {moduleFrame(tc.addr, "61"+tc.page[2:]+"00000000"), true, false},
		} {
			c, e := moduleFixture(tc.addr)
			e.replies[tc.page] = test.page
			if test.proof {
				e.replies[tc.proof] = moduleFrame(tc.addr, tc.payload)
			}
			_, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: tc.scope}, nil)
			if err != nil || slices.Contains(e.commands, tc.request) != test.want {
				t.Fatal(tc, test, err, e.commands)
			}
		}
	}
}
