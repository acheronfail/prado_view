package protocol

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

// A fragmented transport exercises real stream behavior: a read/write need
// not transfer a complete packet, including over a USB serial adapter.
type fragmented struct {
	rx *bytes.Reader
	tx bytes.Buffer
}

func (f *fragmented) Read(b []byte) (int, error) {
	if len(b) > 1 {
		b = b[:1]
	}
	return f.rx.Read(b)
}
func (f *fragmented) Write(b []byte) (int, error) {
	if len(b) > 1 {
		b = b[:1]
	}
	return f.tx.Write(b)
}

func response(payload ...byte) []byte {
	b := append([]byte{0x53, byte(len(payload))}, payload...)
	return append(b, Sum(b))
}

func TestIdentifyEchoModes(t *testing.T) {
	for _, echo := range []Echo{EchoByte, EchoFrame, EchoNone} {
		t.Run(string(echo), func(t *testing.T) {
			rx := []byte{}
			if echo != EchoNone {
				rx = append(rx, 0, 2, 2)
			}
			// Fixed vector: 0x53 + 4 + 1 + 2 + 3 + 4 = 0x61.
			rx = append(rx, 0x53, 4, 1, 2, 3, 4, 0x61)
			wire := &fragmented{rx: bytes.NewReader(rx)}
			client := Client{Transport: wire, Echo: echo}
			got, err := client.Identify()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, []byte{1, 2, 3, 4}) {
				t.Fatalf("payload %x", got)
			}
			if !bytes.Equal(wire.tx.Bytes(), []byte{0, 2, 2}) {
				t.Fatalf("request %x", wire.tx.Bytes())
			}
		})
	}
}

func TestConnectAndReadRecord(t *testing.T) {
	rx := append(response(0), response(1)...)
	rx = append(rx, response(0x34, 0x12, 0xcd, 0xab)...)
	wire := &fragmented{rx: bytes.NewReader(rx)}
	client := Client{Transport: wire, Echo: EchoNone}
	version, err := client.Connect()
	if err != nil || version != 1 {
		t.Fatalf("connect %d: %v", version, err)
	}
	payload, err := client.ReadRecord(0x42)
	if err != nil {
		t.Fatal(err)
	}
	words, err := Words(payload)
	if err != nil || len(words) != 2 || words[0] != 0x1234 || words[1] != 0xabcd {
		t.Fatalf("words %x: %v", words, err)
	}
	want := []byte{1, 0, 0x3a, 0x3b, 0, 0x25, 0x25, 8, 0x42, 0x4a}
	if !bytes.Equal(wire.tx.Bytes(), want) {
		t.Fatalf("request %x, want %x", wire.tx.Bytes(), want)
	}
}

func TestRejectUnsupportedVersion(t *testing.T) {
	wire := &fragmented{rx: bytes.NewReader(append(response(0), response(3)...))}
	client := Client{Transport: wire, Echo: EchoNone}
	if _, err := client.Connect(); err == nil || !strings.Contains(err.Error(), "unsupported protocol") {
		t.Fatalf("error %v", err)
	}
}

func TestMalformedResponses(t *testing.T) {
	for _, frame := range [][]byte{
		nil, {0x53}, {0x53, 0}, {0x96, 0, 0x96},
		{0x53, 2, 1, 0x56}, // incorrect length
		{0x53, 1, 1, 0x54}, // incorrect checksum
	} {
		if _, err := DecodeResponse(frame); err == nil {
			t.Fatalf("accepted %x", frame)
		}
	}
	if got, err := DecodeResponse([]byte{0x53, 2, 0xff, 0xff, 0x53}); err != nil || !bytes.Equal(got, []byte{0xff, 0xff}) {
		t.Fatalf("checksum overflow: %x %v", got, err)
	}
	if _, err := Words([]byte{1}); err == nil {
		t.Fatal("accepted odd word payload")
	}
}

func TestTransportErrorsStopTransaction(t *testing.T) {
	for _, tc := range []struct {
		name      string
		echo      Echo
		rx        []byte
		errorText string
	}{
		{"bad echo", EchoByte, []byte{0xff}, "echo"},
		{"error status", EchoNone, []byte{0xf0}, "status"},
		{"truncated", EchoNone, []byte{0x53, 2, 1}, "payload"},
		{"bad checksum", EchoNone, []byte{0x53, 1, 1, 0}, "checksum"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wire := &fragmented{rx: bytes.NewReader(tc.rx)}
			client := Client{Transport: wire, Echo: tc.echo}
			if _, err := client.Identify(); err == nil || !strings.Contains(err.Error(), tc.errorText) {
				t.Fatalf("error %v", err)
			}
			if wire.tx.Len() > 3 {
				t.Fatalf("unexpected retry: %x", wire.tx.Bytes())
			}
		})
	}
}

type zeroWriter struct{}

func (zeroWriter) Write([]byte) (int, error) { return 0, nil }
func TestZeroLengthWrite(t *testing.T) {
	if err := writeAll(zeroWriter{}, []byte{1}); err != io.ErrShortWrite {
		t.Fatalf("error %v", err)
	}
}

func TestPacketAndParameterReadWireVectors(t *testing.T) {
	for _, tc := range []struct {
		name        string
		version     byte
		code        uint16
		row, column int
		vector      bool
		want        []byte
	}{
		{"legacy scalar", 1, 121, -1, -1, false, []byte{8, 0x79, 0x81}},
		{"legacy vector", 1, 20, -1, -1, true, []byte{0x28, 20, 0x3c}},
		{"legacy element", 1, 20, 3, -1, false, []byte{9, 20, 3, 0x20}},
		{"legacy row", 1, 20, 3, -1, true, []byte{0x29, 20, 3, 0x40}},
		{"legacy matrix element", 1, 20, 3, 4, false, []byte{0xa, 20, 3, 4, 0x25}},
		{"legacy extended", 1, 300, -1, -1, false, []byte{8, 0xff, 45, 0x34}},
		{"v2 scalar", 2, 300, -1, -1, false, []byte{9, 44, 1, 0x36}},
		{"v2 vector", 2, 300, -1, -1, true, []byte{0x29, 44, 1, 0x56}},
		{"v2 matrix", 2, 300, 3, 4, false, []byte{0xb, 44, 1, 3, 4, 0x3f}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wire := &fragmented{rx: bytes.NewReader(response(1, 2))}
			c := Client{Transport: wire, Echo: EchoNone, Version: tc.version}
			if _, err := c.ReadParameter(tc.code, tc.row, tc.column, tc.vector); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(wire.tx.Bytes(), tc.want) {
				t.Fatalf("request %x, want %x", wire.tx.Bytes(), tc.want)
			}
		})
	}
	wire := &fragmented{rx: bytes.NewReader(response(1, 2))}
	c := Client{Transport: wire, Echo: EchoNone}
	if _, err := c.ReadPacket(4); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(wire.tx.Bytes(), []byte{0x48, 4, 0x4c}) {
		t.Fatalf("packet request %x", wire.tx.Bytes())
	}
}

// Real, non-identifying wire vectors from the user's engine-off ECU session.
func TestCapturedLegacyConnectUnsupportedVersionQuery(t *testing.T) {
	rx := []byte{0x53, 0, 0x53, 0xca, 1, 0x10, 0xdb, 0x53, 2, 0, 0x0a, 0x5f}
	wire := &fragmented{rx: bytes.NewReader(rx)}
	c := Client{Transport: wire, Echo: EchoNone}
	version, err := c.Connect()
	if err != nil || version != 0 {
		t.Fatalf("legacy connect %d: %v", version, err)
	}
	raw, err := c.ReadParameter(121, -1, -1, false)
	if err != nil || !bytes.Equal(raw, []byte{0, 10}) {
		t.Fatalf("timebase %x: %v", raw, err)
	}
	if !bytes.Equal(wire.tx.Bytes(), []byte{1, 0, 0x3a, 0x3b, 0, 0x25, 0x25, 8, 0x79, 0x81}) {
		t.Fatalf("wire %x", wire.tx.Bytes())
	}
}
