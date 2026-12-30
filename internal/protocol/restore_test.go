package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestCapturedRestoreWriteLayouts(t *testing.T) {
	for _, fixture := range []struct {
		write ConfigurationWrite
		frame string
	}{
		{ConfigurationWrite{Record: 148, Row: 1, Column: -1, Data: []byte{22}}, "12940116bd"},
		{ConfigurationWrite{Record: 148, Row: 0, Column: -1, Data: []byte{22}}, "12940016bc"},
		// AEB attempted this word write during bulk load; the captured ECU
		// rejected the unavailable component. ACK/echo handling below is simulated.
		{ConfigurationWrite{Record: 241, Row: 11, Column: -1, Data: []byte{141, 0}}, "13f10b8d009c"},
		{ConfigurationWrite{Record: 52, Row: -1, Column: -1, Data: []byte{5}}, "1134054a"},
		{ConfigurationWrite{Record: 3, Row: -1, Column: -1, Vector: true, Data: []byte{0x80, 0x24, 0x89, 0}}, "34038024890064"},
		{ConfigurationWrite{Record: 27, Row: 0, Column: -1, Data: []byte{0}}, "121b00002d"},
		{ConfigurationWrite{Record: 204, Row: 0, Column: 0, Data: []byte{0, 0}}, "14cc00000000e0"},
		{ConfigurationWrite{Record: 31, Row: 0, Column: -1, Vector: true, Data: []byte{255, 0, 0, 0x52, 0x52}}, "361f00ff00005252f8"},
		{ConfigurationWrite{Record: 84, Row: 0, Column: -1, Vector: true, Data: []byte{77, 77, 77, 77, 77, 77, 78, 79, 79, 79, 79, 79}}, "37540e004d4d4d4d4d4d4e4f4f4f4f4f40"},
	} {
		body, e := ConfigurationWriteBody(fixture.write)
		if e != nil {
			t.Fatal(e)
		}
		frame := Request(body)
		if hex.EncodeToString(frame) != fixture.frame {
			t.Fatalf("record %d: got %x", fixture.write.Record, frame)
		}
		for _, echo := range []Echo{EchoNone, EchoFrame, EchoByte} {
			response := []byte{83, 0, 83}
			if echo != EchoNone {
				response = append(append([]byte(nil), frame...), response...)
			}
			wire := &fragmented{rx: bytes.NewReader(response)}
			client := Client{Transport: wire, Echo: echo}
			if e := client.WriteConfiguration(fixture.write); e != nil || !bytes.Equal(wire.tx.Bytes(), frame) {
				t.Fatal(e, echo)
			}
		}
	}
}
func TestCapturedRestoreFinalisationAndReconnect(t *testing.T) {
	responses := []byte{83, 0, 83, 150, 0, 150, 83, 0, 83, 202, 1, 16, 219}
	wire := &fragmented{rx: bytes.NewReader(responses)}
	client := Client{Transport: wire, Echo: EchoNone}
	if e := client.FinalizeConfiguration(); e != nil {
		t.Fatal(e)
	}
	if e := client.ReconnectConfiguration(); e != nil {
		t.Fatal(e)
	}
	if got := hex.EncodeToString(wire.tx.Bytes()); got != "0112001300010101003a3b002525" {
		t.Fatal(got)
	}
	for _, bad := range [][]byte{{}, {83, 0, 0}, {202, 1, 16, 219}, {83, 1, 0, 84}, {83, 0, 83, 83, 0, 83}} {
		wire := &fragmented{rx: bytes.NewReader(bad)}
		client := Client{Transport: wire, Echo: EchoNone}
		e := client.FinalizeConfiguration()
		if e == nil {
			e = client.ReconnectConfiguration()
		}
		if e == nil {
			t.Fatal("accepted incomplete/invalid lifecycle")
		}
	}
}
func TestRestoreFramingRejectsInvalidPlans(t *testing.T) {
	for _, w := range []ConfigurationWrite{
		{Record: 255, Row: -1, Column: -1, Data: []byte{1}},
		{Record: 52, Row: -1, Column: 0, Data: []byte{1}},
		{Record: 52, Row: 256, Column: -1, Data: []byte{1}},
		{Record: 52, Row: 0, Column: 0, Vector: true, Data: []byte{1}},
		{Record: 52, Row: -1, Column: -1},
		{Record: 52, Row: -1, Column: -1, Data: make([]byte, 254)},
	} {
		if _, e := ConfigurationWriteBody(w); e == nil {
			t.Fatal("accepted invalid write")
		}
	}
	wire := &fragmented{rx: bytes.NewReader(nil)}
	client := Client{Transport: wire, Echo: EchoNone, Version: 1}
	if e := client.WriteConfiguration(ConfigurationWrite{Record: 52, Row: -1, Column: -1, Data: []byte{5}}); e == nil || wire.tx.Len() != 0 {
		t.Fatal(e)
	}
	if e := client.FinalizeConfiguration(); e == nil || wire.tx.Len() != 0 {
		t.Fatal(e)
	}
}
