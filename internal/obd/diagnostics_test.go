package obd

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
)

type diagnosticELM struct {
	Buffer   bytes.Buffer
	replies  map[string]string
	commands []string
	hook     func()
}

func (e *diagnosticELM) Write(b []byte) (int, error) {
	cmd := strings.TrimSuffix(string(b), "\r")
	e.commands = append(e.commands, cmd)
	if e.hook != nil {
		e.hook()
	}
	if text, ok := e.replies[cmd]; ok {
		e.Buffer.WriteString(text + "\r>")
	} else {
		e.Buffer.WriteString("NO DATA\r>")
	}
	return len(b), nil
}

func (e *diagnosticELM) Read(p []byte) (int, error) {
	return e.Buffer.Read(p[:1])
}

func engineFixture(replies map[string]string) (*Client, *diagnosticELM) {
	elm := &diagnosticELM{replies: replies}
	return &Client{input: bufio.NewReader(elm), output: elm}, elm
}

func lookupRead(t *testing.T, report DiagnosticReport, cmd string) DiagnosticRead {
	t.Helper()
	for _, r := range report.Reads {
		if r.Request == cmd {
			return r
		}
	}
	t.Fatalf("missing request %s", cmd)
	return DiagnosticRead{}
}

// The 0100 and 01E0 masks, 01EF and 01E8 are the car's November captures.
// Values beyond the captured first page are simulated to exercise traversal.
func TestEngineCapture(t *testing.T) {
	c, elm := engineFixture(map[string]string{
		"0100": "0100\rBUS INIT: ...OK\r41 00 BF 9F A8 91",
		"0120": "41 20 11 00 00 00",
		"0101": "41 01 82 07 65 04",
		"03":   "43 01 71 07 10 00 00", "07": "47 00 00 00 00 00 00",
		"0103": "41030202", "0105": "41057D", "0106": "41 06 72", "010C": "410C0BB8",
		"0113": "411333", "0115": "411580FF", "0119": "41194080",
		"0124": "412480006000",
		"01E0": "41 E0 91 12 05 F0", "01EF": "41 EF 20 4A 02", "01E8": "41 E8 70 00 01",
		"01FA": "41 FA 10 03 02", "01F8": "41F803",
		"020000": "42 00 00 48 10 00 00", "020200": "42 02 00 01 71", "020500": "42050050", "020C00": "420C000A28",
		"ATI": "ELM327 v1.5", "ATDP": "ISO 14230-4 KWP", "ATRV": "12.6V",
		"0900": "7F0911", "0600": "46 00 FF 80 00 00 00", "0601": "46010201000200\r460182010000F0",
		"050002": "45000208000000", "050502": "4505020F0120",
	})
	var n int
	report, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "all"}, func(r DiagnosticRead) error {
		n++
		if r.Time.IsZero() || r.Status == "" {
			t.Fatal(r)
		}
		return nil
	})
	if err != nil || n != len(elm.commands) || len(report.Reads) != n {
		t.Fatal(err, n, elm.commands)
	}
	want := strings.Fields("0100 0120 0101 03 07 13 0180 01A0 01C0 01E0 0113 0103 0104 0105 0106 0107 0108 0109 010C 010D 010E 010F 0110 0111 0115 0119 011C 0124 0128 01E1 01E4 01E8 01EC 01EF 01F6 01F8 01F9 01FA 01FB 01FC 020000 020200 020500 020C00 ATI ATDP ATRV 0900 0600 0601 050001 050002 050502 050010 050020")
	if !slices.Equal(elm.commands, want) {
		t.Fatal("unexpected vehicle traffic", elm.commands)
	}
	read := func(cmd string) DiagnosticRead { return lookupRead(t, report, cmd) }
	if !*read("0101").MIL || *read("0101").DTCCount != 2 || len(read("03").Codes) != 2 || read("03").Codes[1].Meaning != "ATF temperature circuit" || read("07").Status != "ok" || len(read("07").Codes) != 0 {
		t.Fatal(report.Reads[:5])
	}
	if read("01FA").Status != "invalid" || read("0900").Status != "negative" || read("0104").Status != "no_data" {
		t.Fatal("missing statuses")
	}
	for cmd, value := range map[string]string{
		"0103": "Closed loop", "0105": "85", "0106": "-10.9375", "010C": "750", "0113": "B1S1, B1S2, B2S1, B2S2", "0115": "0.64", "0124": "1", "01EF": "On", "01E8": "On", "01F8": "3", "020500": "40", "020C00": "650", "ATRV": "12.6", "0601": "256 · max 512", "050502": "0.06",
	} {
		r := read(cmd)
		if len(r.Fields) == 0 || r.Fields[0].Value != value {
			t.Errorf("%s want %s got %+v", cmd, value, r)
		}
	}
	if read("0115").Fields[1].Value != "Not used" || read("0119").Fields[1].Value != "0" || read("01EF").Fields[0].Candidate || !read("01E8").Fields[1].Candidate || !read("01F8").Fields[0].Candidate || read("020200").Codes[0].Code != "P0171" {
		t.Fatal("source or frame mix-up")
	}
}

func TestDiagnosticRefusalsAndWatchGating(t *testing.T) {
	for _, p := range []DiagnosticPlan{
		{}, {Scope: "14"}, {Scope: "all", PIDs: []int{5}}, {Scope: "codes", Label: strings.Repeat("x", 101)},
		{Scope: "watch"}, {Scope: "watch", PIDs: []int{0}}, {Scope: "watch", PIDs: []int{1, 1}},
		{Scope: "watch", PIDs: []int{0x20}}, {Scope: "watch", PIDs: []int{256}},
		{Scope: "body", PIDs: []int{0xe5}}, {Scope: "watch", PIDs: []int{5}},
	} {
		c, elm := engineFixture(nil)
		if _, err := c.ReadDiagnostics(t.Context(), p, nil); err == nil || len(elm.commands) > 0 {
			t.Fatalf("accepted %+v", p)
		}
	}
	for _, test := range []struct{ reply, status string }{
		{"410570", "ok"}, {"7F0112", "negative"}, {"7F0178", "pending"}, {"7F0312", "invalid"},
		{"NO DATA", "no_data"}, {"?", "adapter_error"}, {"BUFFER FULL", "adapter_error"}, {"", "invalid"},
		{"BUS INIT: ...ERROR", "invalid"}, {"410570\rNO DATA", "invalid"}, {"410570\r7F0112", "invalid"},
		{"41050000", "invalid"}, {"4105", "invalid"}, {"4106FF", "invalid"}, {"41056D\r41056D", "invalid"},
		{"7F0111\r41056D", "invalid"}, {"GG", "invalid"}, {"STOPPED", "adapter_error"},
	} {
		c, elm := engineFixture(map[string]string{"0100": "410008000000", "0105": test.reply})
		report, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "sensors"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		row := lookupRead(t, report, "0105")
		ok := test.status == "ok"
		if row.Status != test.status || row.Watchable != ok || (len(row.Fields) != 0) != ok {
			t.Errorf("%s: %+v", test.reply, row)
		}
		_, err = c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "watch", PIDs: []int{5}}, nil)
		if (err == nil) != ok || (len(elm.commands) == 3) != ok {
			t.Fatal(test, err, elm.commands)
		}
	}
}

func TestDiagnosticCancellationDrainsPrompt(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	c, elm := engineFixture(map[string]string{"0100": "410008000000", "0105": "410570"})
	elm.hook = cancel
	r, err := c.ReadDiagnostics(ctx, DiagnosticPlan{Scope: "all"}, nil)
	if !errors.Is(err, context.Canceled) || len(r.Reads) != 1 || len(elm.commands) != 1 || elm.Buffer.Len() != 0 {
		t.Fatal(err, elm.commands)
	}
	got, err := c.readPID(t.Context(), 5, 1)
	if err != nil || !bytes.Equal(got, []byte{0x70}) {
		t.Fatal(err, got)
	}
	c.input = bufio.NewReader(strings.NewReader("4100"))
	if _, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "codes"}, nil); !errors.Is(err, io.EOF) || !errors.Is(err, ErrDiagnosticLink) {
		t.Fatal(err)
	}
}

func TestDiagnosticCodesAndFreeze(t *testing.T) {
	for _, tc := range []struct {
		reply, status string
		count         int
	}{
		{"43017102000000", "ok", 2}, {"43017100000000", "incomplete", 1}, {"430171", "invalid", 0},
		{"43000000000000", "incomplete", 0}, {"43017100000200", "invalid", 0}, {"43017101710000", "invalid", 0},
		{"43017102000000\r43000000000000", "invalid", 0}, {"7F0311", "negative", 0}, {"NO DATA", "no_data", 0},
	} {
		c, elm := engineFixture(map[string]string{"0100": "410080000000", "0101": "410182070000", "03": tc.reply,
			"07": "47000000000000", "13": "530171", "020000": "42000048000000", "020200": "4202000000"})
		report, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "codes"}, nil)
		stored := lookupRead(t, report, "03")
		enhanced := lookupRead(t, report, "13")
		if err != nil || stored.Status != tc.status || len(stored.Codes) != tc.count || slices.Contains(elm.commands, "020500") ||
			len(enhanced.Codes) != 1 || !enhanced.Codes[0].Candidate || enhanced.Codes[0].Code != "P0171" {
			t.Fatal(err, stored, enhanced, elm.commands)
		}
	}
}

func TestDiagnosticInformationSequence(t *testing.T) {
	vin := "JT123456789012345"
	var lines []string
	data := "\x00\x00\x00" + vin
	for i := 0; i < len(data); i += 4 {
		lines = append(lines, fmt.Sprintf("4902%02X%X", i/4+1, data[i:i+4]))
	}
	for _, tc := range []struct {
		reply string
		ok    bool
	}{
		{strings.Join(lines, "\r"), true}, {strings.Join(lines[:4], "\r"), false},
		{strings.Replace(strings.Join(lines, "\r"), "490203", "490202", 1), false},
		{strings.Replace(strings.Join(lines, "\r"), "000000", "0000FF", 1), false},
	} {
		c, _ := engineFixture(map[string]string{
			"0900": "490001FC000000", "0901": "490105", "0902": tc.reply,
			"0903": "490304", "0904": "49040147524A31\r49040232303030\r49040300000000\r49040400000000",
			"0905": "490501", "0906": "7F0978\r7F0978\r4906011234ABCD", "ATRV": "12.3V",
		})
		report, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "vehicle"}, nil)
		v := lookupRead(t, report, "0902")
		if err != nil || (v.Status == "ok") != tc.ok || tc.ok && v.Fields[0].Value != vin || !tc.ok && len(v.Fields) != 0 {
			t.Fatal(err, v)
		}
		if lookupRead(t, report, "0904").Fields[0].Value != "GRJ12000" || lookupRead(t, report, "0906").Fields[0].Value != "1234ABCD" {
			t.Fatal(report)
		}
	}
}

func TestDiagnosticPendingCalibration(t *testing.T) {
	for _, tc := range []struct{ reply, status string }{
		{"7F0978", "pending"},
		{"7F0978\r7F0912", "negative"},
		{"7F0912\r4906011234ABCD", "invalid"},
		{"4906011234ABCD\r7F0978", "invalid"},
		{"7F0178\r4906011234ABCD", "invalid"},
	} {
		c, _ := engineFixture(map[string]string{"0900": "49000104000000", "0906": tc.reply})
		r, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "vehicle"}, nil)
		cvn := lookupRead(t, r, "0906")
		if err != nil || cvn.Status != tc.status || len(cvn.Fields) != 0 {
			t.Fatal(tc, err, cvn)
		}
	}
}

func TestDiagnosticMonitorScalesAndLimits(t *testing.T) {
	for _, tc := range []struct {
		id          int
		value, unit string
	}{
		{1, "0.05", "V"}, {5, "0.04", "s"}, {7, "0.05", "V"}, {9, "0.4", "s"},
		{0x2f, "0.04", "s"}, {0x30, "0.4", "s"}, {0x41, "0.05", "V"}, {0x5f, "0.5", "V"},
		{0x61, "1", "Hz"}, {0x7f, "10", "counts"},
	} {
		d := []byte{10, 0, 20}
		if tc.id <= 4 {
			d = d[:1]
		}
		r := DiagnosticRead{}
		if err := decodeOxygen(&r, tc.id, d); err != nil || len(r.Fields) != len(d) || r.Fields[0].Value != tc.value || r.Fields[0].Unit != tc.unit {
			t.Fatal(tc, r, err)
		}
	}
	for _, d := range [][]byte{{0}, {0, 1}, {10, 20, 1}, {1, 2, 3, 4}} {
		r := DiagnosticRead{}
		if err := decodeOxygen(&r, 5, d); err == nil || len(r.Fields) != 0 {
			t.Fatal(d, r)
		}
	}
	c, _ := engineFixture(map[string]string{
		"0100": "410000000001", "0120": "412000000001", "0140": "414080000000", "0141": "414100070101",
	})
	report, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "monitors"}, nil)
	if ready := lookupRead(t, report, "0141"); err != nil || ready.Fields[4].Value != "Incomplete" || ready.MIL != nil {
		t.Fatal(ready, err)
	}
}

func TestDiagnosticHighStandardPIDs(t *testing.T) {
	for _, tc := range []struct {
		id    byte
		data  []byte
		first string
		count int
	}{
		{0x5f, []byte{0x0e}, "Euro IV B1", 1},
		{0x61, []byte{125}, "0", 1},
		{0x62, []byte{175}, "50", 1},
		{0x63, []byte{1, 144}, "400", 1},
		{0x64, []byte{140, 150, 160, 170, 180}, "15", 5},
		{0x65, []byte{2, 0xff}, "Forward / reverse", 1},
		{0x65, []byte{2, 0xfd}, "Park / neutral", 1},
		{0x66, []byte{2, 255, 255, 0, 48}, "1.5", 1},
		{0x67, []byte{1, 115, 255}, "75", 1},
		{0x68, []byte{0x22, 255, 62, 255, 255, 255, 60}, "22", 2},
	} {
		var f pidFormat
		r := DiagnosticRead{}
		if err := f.decode(&r, tc.id, tc.data); err != nil || len(r.Fields) != tc.count || r.Fields[0].Value != tc.first {
			t.Fatal(tc, r, err)
		}
		if err := f.decode(&DiagnosticRead{}, tc.id, tc.data[:len(tc.data)-1]); err == nil {
			t.Fatal("accepted incomplete measurement", tc)
		}
	}
}

func TestP3EngineScalesAndIndependentPages(t *testing.T) {
	c, elm := engineFixture(map[string]string{
		"0100": "410000000000", "0180": "418080000001", "0181": "4181A0",
		"01A0": "41A000001400", "01B4": "41B47530", "01B6": "41B65046400110",
		"01E0": "41E090000410", "01E1": "41E10102", "01E4": "41E410", "01F6": "41F601", "01FC": "41FC0C",
	})
	r, err := c.ReadDiagnostics(t.Context(), DiagnosticPlan{Scope: "toyota"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for cmd, want := range map[string]string{"0181": "12.5", "01B4": "80", "01B6": "80", "01E1": "1", "01E4": "2.048", "01F6": "Incomplete", "01FC": "600"} {
		f := lookupRead(t, r, cmd).Fields
		if len(f) == 0 || f[0].Value != want || !f[0].Candidate {
			t.Errorf("%s %+v", cmd, f)
		}
	}
	if strings.Count(strings.Join(elm.commands, " "), "01A0") != 1 {
		t.Fatal(elm.commands)
	}
}

func TestAllPIDsAndLengths(t *testing.T) {
	for id := 0; id <= 255; id++ {
		for size := 0; size <= 8; size++ {
			data := bytes.Repeat([]byte{0xff}, size)
			var f pidFormat
			r := DiagnosticRead{Status: "ok", Name: pidName(byte(id), f)}
			if err := f.decode(&r, byte(id), data); err == nil && r.Status == "ok" && len(r.Fields)+len(r.Codes) == 0 {
				t.Fatalf("unmarked response %02x / %d", id, size)
			}
		}
	}
}

func TestP3TransmissionRange(t *testing.T) {
	for _, raw := range []int{0, 1, 63750, 63751, 65535} {
		r := DiagnosticRead{Status: "ok"}
		if err := decodeToyota(&r, 0xb4, []byte{byte(raw >> 8), byte(raw)}); err != nil {
			t.Fatal(err)
		}
		if (r.Status == "raw") != (raw > 63750) || (len(r.Fields) == 1) != (raw <= 63750) || (r.Note != "") != (raw == 0 || raw >= 63750) {
			t.Fatal(raw, r)
		}
	}
}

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
