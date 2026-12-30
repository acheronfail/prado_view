package protocol

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestCapturedFuelFlagFrames(t *testing.T) {
	for _, q := range []struct{ before, after, frame string }{{"80248900", "802c8900", "3403802c89006c"}, {"802c8900", "803c8900", "3403803c89007c"}, {"803c8900", "80348900", "34038034890074"}} {
		before, _ := hex.DecodeString(q.before)
		after, _ := hex.DecodeString(q.after)
		frame, _ := hex.DecodeString(q.frame)
		for _, echo := range []Echo{EchoNone, EchoByte, EchoFrame} {
			reply := []byte{0x53, 0, 0x53}
			if echo != EchoNone {
				reply = append(append([]byte(nil), frame...), reply...)
			}
			w := &fragmented{rx: bytes.NewReader(reply)}
			c := Client{Transport: w, Echo: echo}
			if err := c.WriteFuelControlFlags(before, after); err != nil || !bytes.Equal(w.tx.Bytes(), frame) {
				t.Fatal(q, echo, err, w.tx.Bytes())
			}
		}
	}
}
func TestFuelFlagsRejectUnrelatedChanges(t *testing.T) {
	for _, q := range []struct {
		before, after []byte
		version       byte
	}{{[]byte{128, 36, 137, 0}, []byte{129, 36, 137, 0}, 0}, {[]byte{128, 36, 137, 0}, []byte{128, 44, 138, 0}, 0}, {[]byte{128}, []byte{128}, 0}, {[]byte{128, 36, 137, 0}, []byte{128, 44, 137, 0}, 2}} {
		w := &fragmented{rx: bytes.NewReader(nil)}
		c := Client{Transport: w, Echo: EchoNone, Version: q.version}
		if err := c.WriteFuelControlFlags(q.before, q.after); err == nil || w.tx.Len() != 0 {
			t.Fatal(err, w.tx.Bytes())
		}
	}
}
