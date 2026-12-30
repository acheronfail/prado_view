package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestInjectorOverrideWireFrames(t *testing.T) {
	for _, q := range []struct {
		version byte
		mask    uint16
		frame   string
	}{{0, 16, "12ac1000ce"}, {1, 0, "12ac0000be"}, {0, 256, "12ac0001bf"}, {2, 16, "13ac001000cf"}, {2, 0, "13ac000000bf"}} {
		for _, echo := range []Echo{EchoByte, EchoFrame, EchoNone} {
			expected, _ := hex.DecodeString(q.frame)
			// 530053 is the empty write ACK captured repeatedly during the official
			// app's configuration-name writes. Injector-mask writes await car validation.
			reply := []byte{0x53, 0, 0x53}
			if echo != EchoNone {
				reply = append(append([]byte{}, expected...), reply...)
			}
			wire := &fragmented{rx: bytes.NewReader(reply)}
			c := Client{Transport: wire, Echo: echo, Version: q.version}
			if err := c.WriteInjectorOverrideMask(q.mask); err != nil {
				t.Fatal(q, echo, err)
			}
			if !bytes.Equal(wire.tx.Bytes(), expected) {
				t.Fatalf("version%d mask%x: %x != %x", q.version, q.mask, wire.tx.Bytes(), expected)
			}
		}
	}
}

func TestInjectorOverrideRejectsBeforeWriting(t *testing.T) {
	for _, q := range []struct {
		version byte
		mask    uint16
	}{{0, 1024}, {2, 65535}, {3, 1}} {
		wire := &fragmented{rx: bytes.NewReader(nil)}
		c := Client{Transport: wire, Echo: EchoNone, Version: q.version}
		if err := c.WriteInjectorOverrideMask(q.mask); err == nil || wire.tx.Len() != 0 {
			t.Fatal("invalid operation transmitted", q, err, wire.tx.Bytes())
		}
	}
}

func TestInjectorOverrideRequiresValidatedEmptyACK(t *testing.T) {
	for _, reply := range [][]byte{{0x53, 0, 0}, {0xca, 1, 0x10, 0xdb}, {0x53, 1, 0, 0x54}, {0x53}} {
		wire := &fragmented{rx: bytes.NewReader(reply)}
		c := Client{Transport: wire, Echo: EchoNone}
		if err := c.WriteInjectorOverrideMask(1); err == nil {
			t.Fatalf("accepted malformed/rejected ACK %x", reply)
		}
	}
}
