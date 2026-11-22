package obd

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

func TestPradoWithFragmentedOBDAUSReplies(t *testing.T) {
	client, adapter := net.Pipe()
	defer client.Close()
	done := make(chan error, 1)
	go func() {
		defer adapter.Close()
		replies := []struct{ command, reply string }{
			{"ATZ", "ATZ\r\rELM327 v1.5\r\r>"},
			{"ATE0", "ATE0\rOK\r\r>"}, {"ATL0", "OK\r\r>"},
			{"ATH0", "OK\r\r>"}, {"ATM0", "OK\r\r>"},
			{"ATIB96", "OK\r\r>"}, {"ATIIA13", "OK\r\r>"},
			{"ATSH8213F0", "OK\r\r>"}, {"ATTP4", "OK\r\r>"},
			{"0100", "BUS INIT: ...OK\r41 00 BF 9F A8 91 \r\r>"},
			{"0103", "41 03 02 02 \r\r>"},
			{"0106", "41 06 72 \r\r>"}, {"0108", "41 08 8A \r\r>"},
			{"010C", "41 0C 0B B8 \r\r>"},
			{"01061", "41 06 73\r>"}, {"01081", "41 08 8B\r>"},
		}
		input := bufio.NewReader(adapter)
		for _, exchange := range replies {
			command, err := input.ReadString('\r')
			if err != nil {
				done <- err
				return
			}
			if command != exchange.command+"\r" {
				done <- io.ErrUnexpectedEOF
				return
			}
			for _, b := range []byte(exchange.reply) {
				if _, err := adapter.Write([]byte{b}); err != nil {
					done <- err
					return
				}
			}
		}
		done <- nil
	}()
	c, err := ConnectPrado(context.Background(), client)
	if err != nil {
		t.Fatal(err)
	}
	sample, err := c.Next(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sample.STFT1 == nil || *sample.STFT1 != -10.9375 || sample.STFT2 == nil || *sample.STFT2 != 7.8125 || sample.RPM == nil || *sample.RPM != 750 || sample.Status != [2]byte{2, 2} {
		t.Fatalf("bad sample: %+v", sample)
	}
	second, err := c.NextTrims(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if second.AuxTime != sample.AuxTime || second.STFT1 == nil || *second.STFT1 != -10.15625 || second.RPM != nil {
		t.Fatal("auxiliary timestamp or refreshed trims wrong", second)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestPIDReplies(t *testing.T) {
	for _, tc := range []struct {
		reply         string
		missing, fail bool
	}{
		{"NO DATA\r>", true, false}, {"7F 01 12\r>", true, false},
		{"41 06 80\r>", false, false}, {"41 08 80\r>", false, true},
		{"BUS INIT: ...ERROR\r>", false, true}, {"41 06 80\r41 06 81\r>", false, true},
		{"41 06 80\rNO DATA\r>", false, true}, {"\r>", false, true},
	} {
		t.Run(tc.reply, func(t *testing.T) {
			c := &Client{input: bufio.NewReader(strings.NewReader(tc.reply)), output: io.Discard}
			data, err := c.readPID(context.Background(), 6, 1)
			if (err != nil) != tc.fail || (err == nil && (data == nil) != tc.missing) {
				t.Fatalf("data=%x error=%v", data, err)
			}
		})
	}
}

func TestResponseCountFallback(t *testing.T) {
	var requests bytes.Buffer
	c := &Client{input: bufio.NewReader(strings.NewReader("410680\r> ?\r>410681\r>410682\r>")), output: &requests, singleResponse: make(map[byte]bool)}
	for range 3 {
		if _, err := c.readPID(context.Background(), 6, 1); err != nil {
			t.Fatal(err)
		}
	}
	if got := requests.String(); got != "0106\r01061\r0106\r0106\r" {
		t.Fatalf("unexpected request sequence %q", got)
	}
}

func TestTrimPriorityOmitsRPMAndTimestampsCachedStatus(t *testing.T) {
	var requests bytes.Buffer
	c := &Client{input: bufio.NewReader(strings.NewReader("41030202\r>410680\r>410881\r>410682\r>410883\r>")), output: &requests, singleResponse: make(map[byte]bool)}
	first, err := c.NextTrims(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	second, err := c.NextTrims(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if first.RPM != nil || second.RPM != nil || first.AuxTime.IsZero() || first.AuxTime != second.AuxTime || second.Status != [2]byte{2, 2} {
		t.Fatal("incorrect cached auxiliary data", first, second)
	}
	if got := requests.String(); got != "0103\r0106\r0108\r01061\r01081\r" {
		t.Fatalf("unexpected polling sequence %q", got)
	}
}

func TestOptionalDiagnosticsSchedulingAndUnsupportedPID(t *testing.T) {
	var requests bytes.Buffer
	c := &Client{input: bufio.NewReader(strings.NewReader("410790\r>410970\r>41057D\r>410D00\r>410791\r>")), output: &requests, singleResponse: make(map[byte]bool)}
	c.SetDiagnostics(true)
	for range 4 {
		if err := c.readDiagnostic(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	first := c.diagnosticReadings[0]
	if first == nil || first.Value != 12.5 || c.diagnosticReadings[1].Value != -12.5 || c.diagnosticReadings[2].Value != 85 || c.diagnosticReadings[3] == nil || c.diagnosticReadings[3].Value != 0 {
		t.Fatal(c.diagnosticReadings)
	}
	if err := c.readDiagnostic(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := requests.String(); got != "0107\r0109\r0105\r010D\r" {
		t.Fatalf("slow values repolled before due: %q", got)
	}
	c.diagnosticAttempt[0] = time.Now().Add(-6 * time.Second)
	if err := c.readDiagnostic(context.Background()); err != nil {
		t.Fatal(err)
	}
	if c.diagnosticReadings[0] == first || first.Value != 12.5 || c.diagnosticReadings[0].Value != 13.28125 {
		t.Fatal("cached readings mutated")
	}
	if !strings.HasSuffix(requests.String(), "01071\r") {
		t.Fatal(requests.String())
	}
	c2 := &Client{input: bufio.NewReader(strings.NewReader("NO DATA\r>410980\r>410578\r>NO DATA\r>")), output: io.Discard}
	for range 5 {
		if err := c2.readDiagnostic(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if !c2.diagnosticUnavailable[0] || c2.diagnosticReadings[0] != nil || !c2.diagnosticUnavailable[3] || c2.diagnosticReadings[3] != nil {
		t.Fatal("unsupported PID manufactured a measurement")
	}
}

func TestTrimPriorityWithVehicleSpeed(t *testing.T) {
	var requests bytes.Buffer
	replies := "41030202\r>410680\r>410881\r>410D32\r>410682\r>410883\r>410684\r>410885\r>"
	c := &Client{input: bufio.NewReader(strings.NewReader(replies)), output: &requests, singleResponse: make(map[byte]bool)}
	c.SetDiagnostics(true)
	for i := range 3 {
		c.diagnosticAttempt[i] = time.Now()
	}
	first, err := c.NextTrims(context.Background())
	if err != nil || first.VehicleSpeed != nil {
		t.Fatalf("vehicle speed should wait for a cycle without status: %+v, %v", first, err)
	}
	second, err := c.NextTrims(context.Background())
	if err != nil || second.VehicleSpeed == nil || second.VehicleSpeed.Value != 50 || second.VehicleSpeed.Time.IsZero() || second.VehicleSpeed.Time.After(second.Time) {
		t.Fatalf("missing or invalid vehicle speed: %+v, %v", second.VehicleSpeed, err)
	}
	third, err := c.NextTrims(context.Background())
	if err != nil || third.VehicleSpeed != second.VehicleSpeed {
		t.Fatalf("cached vehicle speed lost: %+v, %v", third.VehicleSpeed, err)
	}
	if got := requests.String(); got != "0103\r0106\r0108\r010D\r01061\r01081\r01061\r01081\r" {
		t.Fatalf("unexpected polling sequence %q", got)
	}
}
