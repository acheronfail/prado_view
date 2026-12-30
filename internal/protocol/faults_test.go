package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestEmergencyStartsMetadataFrames(t *testing.T) {
	for _, v := range []byte{0, 1, 2} {
		for _, before := range []byte{0x80, 0xd5, 0xff} {
			body := []byte{0x12, 53, 0, before &^ 128}
			if v == 2 {
				body = []byte{0x13, 53, 0, 0, before &^ 128}
			}
			want := append(body, Sum(body))
			wire := &fragmented{rx: bytes.NewReader([]byte{0x53, 0, 0x53})}
			c := Client{Transport: wire, Echo: EchoNone, Version: v}
			if e := c.MarkUserConfiguration(before); e != nil || !bytes.Equal(wire.tx.Bytes(), want) {
				t.Fatal(v, before, e, wire.tx.Bytes())
			}
		}
	}
	wire := &fragmented{rx: bytes.NewReader(nil)}
	c := Client{Transport: wire, Echo: EchoNone, Version: 3}
	if e := c.MarkUserConfiguration(128); e == nil || wire.tx.Len() != 0 {
		t.Fatal("unsupported protocol wrote")
	}
}

func TestFaultClearFrames(t *testing.T) {
	for _, q := range []struct {
		version byte
		index   byte
		frame   string
		finish  bool
	}{
		{0, 0, "121d00002f", false}, {1, 4, "121d040033", false}, {2, 0, "131d00000030", false}, {2, 4, "131d00040034", false},
		{0, 0, "114e005f", true}, {1, 0, "114e005f", true}, {2, 0, "124e000060", true},
	} {
		for _, echo := range []Echo{EchoByte, EchoFrame, EchoNone} {
			expected, _ := hex.DecodeString(q.frame)
			reply := []byte{0x53, 0, 0x53}
			if echo != EchoNone {
				reply = append(append([]byte(nil), expected...), reply...)
			}
			wire := &fragmented{rx: bytes.NewReader(reply)}
			c := Client{Transport: wire, Echo: echo, Version: q.version}
			var err error
			if q.finish {
				err = c.FinishFaultClear()
			} else {
				err = c.ClearFaultByte(q.index)
			}
			if err != nil || !bytes.Equal(wire.tx.Bytes(), expected) {
				t.Fatal(q, echo, wire.tx.Bytes(), err)
			}
		}
	}
}
func TestFaultClearRefusesInvalidAndMalformed(t *testing.T) {
	for _, q := range []struct {
		version, index byte
		finish         bool
	}{{0, 5, false}, {2, 255, false}, {3, 0, false}, {3, 0, true}} {
		wire := &fragmented{rx: bytes.NewReader(nil)}
		c := Client{Transport: wire, Echo: EchoNone, Version: q.version}
		var err error
		if q.finish {
			err = c.FinishFaultClear()
		} else {
			err = c.ClearFaultByte(q.index)
		}
		if err == nil || wire.tx.Len() != 0 {
			t.Fatal(q, err)
		}
	}
	for _, reply := range [][]byte{{0x53, 0, 0}, {0xca, 1, 0x10, 0xdb}, {0x53, 1, 0, 0x54}, {0x53}} {
		for _, finish := range []bool{false, true} {
			c := Client{Transport: &fragmented{rx: bytes.NewReader(reply)}, Echo: EchoNone}
			var err error
			if finish {
				err = c.FinishFaultClear()
			} else {
				err = c.ClearFaultByte(0)
			}
			if err == nil {
				t.Fatal("accepted invalid ACK", reply, finish)
			}
		}
	}
}
