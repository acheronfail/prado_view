package obd

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func srsFrame(payload ...byte) string {
	raw := append([]byte{0x80 + byte(len(payload)), 0xf0, 0x58}, payload...)
	var check byte
	for _, v := range raw {
		check += v
	}
	return fmt.Sprintf("%X", append(raw, check))
}

// Replay ELM replies without touching hardware. The exact outgoing transcript is a safety
// invariant, including on failure and when BLE splits every byte.
func testSRS(t *testing.T, commands, replies []string) (SRSReport, error) {
	t.Helper()
	setup := []string{"ATZ", "ATE0", "ATL0", "ATH1", "ATM0", "ATIB96", "ATIIA58", "ATSH8158F0", "ATTP4", "ATAL"}
	rx := "ATZ\rELM327 v1.5\r>ATE0\rOK\r>" + strings.Repeat("OK\r>", len(setup)-2)
	for _, reply := range replies {
		rx += reply + "\r>"
	}
	var tx bytes.Buffer
	port := struct {
		io.Reader
		io.Writer
	}{iotest.OneByteReader(strings.NewReader(rx + "OK\r>")), &tx}
	result, err := ReadPradoSRS(t.Context(), port)
	want := strings.Join(append(append(setup, commands...), "ATPC"), "\r") + "\r"
	if tx.String() != want {
		t.Fatalf("sent %q, want %q, error %v", tx.String(), want, err)
	}
	return result, err
}

func TestReadSRS(t *testing.T) {
	report, err := testSRS(t, []string{"21E1", "21E2", "13"}, []string{
		"BUS INIT: ...OK\r84 F0 58 61 E1 00 00 0E", srsFrame(0x7f, 0x21, 0x12),
		srsFrame(0x53, 1, 0x91, 0x53)})
	if err != nil || report.Adapter != "ELM327 V1.5" || len(report.Reads) != 3 || report.Reads[1].Negative != "12" || strings.Join(report.Reads[2].Candidates, ",") != "B1153" {
		t.Fatalf("%+v, %v", report, err)
	}
}

func TestSRSFailClosed(t *testing.T) {
	valid := srsFrame(0x61, 0xe1, 0, 0)
	for _, bad := range []string{"", "NO DATA", "?", "BUS INIT: ...ERROR", "BUS INIT: ...OK", "BUFFER FULL",
		"61E10000", "84F05861E10000FF", "83F05861E100000E",
		"84F01361E100000E", "84F15861E100000E", srsFrame(0x61, 0xe2, 0, 0),
		srsFrame(0x7f, 0x13, 0x12), srsFrame(0x7f, 0x21, 0x78),
		valid + "\rNO DATA", valid + "\r" + srsFrame(0x7f, 0x21, 0x12)} {
		if _, err := testSRS(t, []string{"21E1"}, []string{bad}); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	report, err := testSRS(t, []string{"21E1", "21E2"}, []string{valid, "NO DATA"})
	if err == nil || !strings.Contains(report.Error, "NO DATA") || len(report.Reads) != 1 {
		t.Fatalf("expected partial result, got %+v %v", report, err)
	}
}

func TestPrado2004SRSSnapshot(t *testing.T) {
	// OBD-AUS ELM327 v1.5, 2004 Grande. The lamp independently flashed 25.
	frames := []string{"84F05861E1010110", "84F05861E2010111", "83F05853915302"}
	report, err := testSRS(t, []string{"21E1", "21E2", "13"}, frames)
	if err != nil || len(report.Reads) != 3 {
		t.Fatalf("%+v, %v", report, err)
	}
	for i, r := range report.Reads {
		if len(r.Frames) != 1 || r.Frames[0] != frames[i] {
			t.Fatalf("lost frame: %+v", r)
		}
		if i < 2 {
			if len(r.LocalData) != 1 || r.LocalData[0] != "01 01" || len(r.Candidates) != 0 {
				t.Fatalf("unexpected local data: %+v", r)
			}
		} else if len(r.LocalData) != 0 || len(r.Candidates) != 1 || r.Candidates[0] != "B1153" {
			t.Fatalf("wrong code: %+v", r)
		}
	}
}

func TestSRSNoGuessing(t *testing.T) {
	report, err := testSRS(t, []string{"21E1", "21E2", "13"}, []string{
		srsFrame(0x61, 0xe1, 0x91, 0x53), srsFrame(0x61, 0xe2, 0, 0), srsFrame(0x53, 0x91, 0x54)})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range report.Reads {
		if len(r.Candidates) != 0 || len(r.Frames) != 1 {
			t.Fatalf("wrong interpretation %+v", r)
		}
	}
	for _, frame := range []string{srsFrame(0x53, 1, 0x91), srsFrame(0x53, 2, 0x91, 0x53), srsFrame(0x53, 0x91, 0x53, 0)} {
		r, err := parseSRS("13", []string{frame})
		if err != nil || len(r.Candidates) != 0 || len(r.Frames) != 1 {
			t.Fatalf("unexpected decode %+v, %v", r, err)
		}
	}
	if _, err := parseSRS("13", []string{"83F05853915303"}); err == nil {
		t.Fatal("accepted bad checksum")
	}
	_, err = testSRS(t, []string{"21E1", "21E2", "13"}, []string{
		srsFrame(0x7f, 0x21, 0x11), srsFrame(0x7f, 0x21, 0x31), srsFrame(0x7f, 0x13, 0x11)})
	if err == nil {
		t.Fatal("all requests declined")
	}
}

func TestSRSSetupFailure(t *testing.T) {
	var tx bytes.Buffer
	port := struct {
		io.Reader
		io.Writer
	}{strings.NewReader("ELM327 V1.5\r>?\r>"), &tx}
	if _, err := ReadPradoSRS(t.Context(), port); err == nil || tx.String() != "ATZ\rATE0\r" {
		t.Fatalf("adapter refusal %q %v", tx.String(), err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	tx.Reset()
	if _, err := ReadPradoSRS(ctx, port); err == nil || tx.Len() != 0 {
		t.Fatalf("cancel %q %v", tx.String(), err)
	}
}

func TestConfirmedPradoClear(t *testing.T) {
	frames := []string{"84F05861E1010110", "84F05861E2010111", "83F05853915302"}
	before, err := testSRS(t, []string{"21E1", "21E2", "13"}, frames)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, speed, rpm, dtc, reply string
		attempted, ack               bool
	}{
		{"ack", "410D00", "410C0000", frames[2], srsFrame(0x54), true, true},
		{"moving", "410D01", "410C0000", frames[2], "", false, false},
		{"engine running", "410D00", "410C1000", frames[2], "", false, false},
		{"unknown RPM", "410D00", "NO DATA", frames[2], "", false, false},
		{"changed", "410D00", "410C0000", srsFrame(0x53, 0), "", false, false},
		{"declined", "410D00", "410C0000", frames[2], srsFrame(0x7f, 0x14, 0x11), true, false},
		{"lost", "410D00", "410C0000", frames[2], "NO DATA", true, false},
		{"bad checksum", "410D00", "410C0000", frames[2], "81F0585400", true, false},
		{"wrong response", "410D00", "410C0000", frames[2], srsFrame(0x53), true, false},
		{"ambiguous", "410D00", "410C0000", frames[2], srsFrame(0x54) + "\r" + srsFrame(0x54), true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var tx bytes.Buffer
			engine := &Client{input: bufio.NewReader(strings.NewReader(tc.speed + "\r>" + tc.rpm + "\r>")), output: &tx}
			rx := "ELM327 V1.5\r>" + strings.Repeat("OK\r>", 9) + strings.Join([]string{frames[0], frames[1], tc.dtc, tc.reply, "OK", ""}, "\r>")
			port := struct {
				io.Reader
				io.Writer
			}{strings.NewReader(rx), &tx}
			got, err := engine.ClearPradoSRS(t.Context(), port, before)
			if (err == nil) != tc.ack || got.ClearAttempted != tc.attempted || (tc.ack && got.ClearReply == nil) {
				t.Fatalf("%+v %v", got, err)
			}
			want := 0
			if tc.attempted {
				want = 1
			}
			if strings.Count(tx.String(), "\r14\r") != want || tc.attempted && !strings.HasSuffix(tx.String(), "21E1\r21E2\r13\r14\rATPC\r") {
				t.Fatal(tx.String())
			}
		})
	}
}

func TestPradoSRSAvailability(t *testing.T) {
	for _, tc := range []struct {
		reply string
		bad   bool
	}{
		{srsFrame(0x61, 0, 128, 0, 0, 0), false},
		{srsFrame(0x7f, 0x21, 0x12), false},
		{srsFrame(0x61, 1, 128, 0, 0, 0), true},
		{"NO DATA", true},
	} {
		var tx bytes.Buffer
		rx := "ELM327 V1.5\r>" + strings.Repeat("OK\r>", 9) + tc.reply + "\r>OK\r>"
		report, err := ReadPradoSRSAvailability(t.Context(), struct {
			io.Reader
			io.Writer
		}{strings.NewReader(rx), &tx})
		if (err != nil) != tc.bad || !tc.bad && (len(report.Reads) != 1 || report.Reads[0].Request != "2100") {
			t.Fatal(report, err)
		}
		if tx.String() != "ATZ\rATE0\rATL0\rATH1\rATM0\rATIB96\rATIIA58\rATSH8158F0\rATTP4\rATAL\r2100\rATPC\r" {
			t.Fatal(tx.String())
		}
	}
}
