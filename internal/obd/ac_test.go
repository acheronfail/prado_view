package obd

import (
	"bufio"
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func TestPradoCompressorOffOnOff(t *testing.T) {
	var requests bytes.Buffer
	c := &Client{input: bufio.NewReader(strings.NewReader("41E0911205F0\r>41EF204202\r>41EF204A02\r>41EF204202\r>")), output: &requests, singleResponse: make(map[byte]bool)}
	c.SetCompressor(true)
	if err := c.readCompressor(context.Background()); err != nil {
		t.Fatal(err)
	}
	if c.compressorReading != nil || c.compressorUnavailable {
		t.Fatal("capability query produced a state")
	}
	for _, expected := range []bool{false, true, false} {
		previous := c.compressorReading
		if err := c.readCompressor(context.Background()); err != nil {
			t.Fatal(err)
		}
		reading := c.compressorReading
		if reading == nil || reading.On != expected || reading.Time.IsZero() {
			t.Fatal("incorrect clutch state", reading)
		}
		if previous != nil && previous == reading {
			t.Fatal("mutated a recorded reading")
		}
		if c.compressorDue(time.Now()) {
			t.Fatal("repolled before interval")
		}
	}
	if got := requests.String(); got != "01E0\r01EF\r01EF1\r01EF1\r" {
		t.Fatalf("unexpected requests %q", got)
	}
	if _, err := decodeCompressor([]byte{0x42}, time.Now()); err == nil {
		t.Fatal("accepted short status")
	}
}

func TestCompressorUnsupportedIsUnknown(t *testing.T) {
	for _, reply := range []string{"NO DATA\r>", "41E000000000\r>"} {
		c := &Client{input: bufio.NewReader(strings.NewReader(reply)), output: &bytes.Buffer{}}
		c.SetCompressor(true)
		if err := c.readCompressor(context.Background()); err != nil {
			t.Fatal(err)
		}
		if !c.compressorUnavailable || c.compressorReading != nil || c.compressorDue(time.Now()) {
			t.Fatal("unsupported must remain unknown")
		}
	}
}
