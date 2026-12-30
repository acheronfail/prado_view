package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestNativeChangeoverFrames(t *testing.T) {
	for _, q := range []struct {
		record, value uint16
		frame         string
	}{{16, 1600, "1210400668"}, {16, 1651, "121073069b"}, {17, 30, "11111e40"}, {15, 113, "110f7191"}, {15, 110, "110f6e8e"}} {
		frame, _ := hex.DecodeString(q.frame)
		for _, echo := range []Echo{EchoNone, EchoByte, EchoFrame} {
			reply := []byte{0x53, 0, 0x53}
			if echo != EchoNone {
				reply = append(append([]byte(nil), frame...), reply...)
			}
			wire := &fragmented{rx: bytes.NewReader(reply)}
			c := Client{Transport: wire, Echo: echo}
			if err := c.WriteChangeover(q.record, q.value); err != nil || !bytes.Equal(wire.tx.Bytes(), frame) {
				t.Fatal(q, echo, err, wire.tx.Bytes())
			}
		}
	}
}
func TestChangeoverRejectsUnverifiedWrites(t *testing.T) {
	for _, q := range []struct {
		record, value uint16
		version       byte
	}{{15, 0, 0}, {15, 248, 0}, {15, 256, 0}, {52, 5, 0}, {16, 0, 0}, {16, 399, 0}, {16, 1602, 0}, {16, 3050, 0}, {17, 251, 0}, {16, 1600, 1}, {17, 30, 2}} {
		wire := &fragmented{rx: bytes.NewReader(nil)}
		c := Client{Transport: wire, Echo: EchoNone, Version: q.version}
		if err := c.WriteChangeover(q.record, q.value); err == nil || wire.tx.Len() != 0 {
			t.Fatal(q, err)
		}
	}
	for _, reply := range [][]byte{{0x53, 0, 0}, {0x53, 1, 0, 0x54}, {0xca, 1, 0x10, 0xdb}, {}} {
		c := Client{Transport: &fragmented{rx: bytes.NewReader(reply)}, Echo: EchoNone}
		if err := c.WriteChangeover(17, 30); err == nil {
			t.Fatal(reply)
		}
	}
}
