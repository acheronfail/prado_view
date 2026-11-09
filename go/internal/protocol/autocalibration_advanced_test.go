package protocol

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"testing"
)

func advancedCalibrationCall(c *Client, action string) ([]byte, error) {
	switch action {
	case "reset":
		return c.RequestAdvancedCalibrationReset()
	case "restart":
		return c.RequestAdvancedCalibrationRestart()
	case "force_finish":
		return c.RequestAdvancedCalibrationForceFinish()
	default:
		panic(action)
	}
}
func TestAdvancedCalibrationNativeWireAndEcho(t *testing.T) {
	data, err := os.ReadFile("../../research/autocal_advanced_lifecycle_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		SHA   string `json:"protocol_dll_sha256"`
		Cases []struct {
			Action, Frame string
			Subcommand    int
			Capacity      int `json:"reply_capacity"`
		} `json:"wire_cases"`
	}
	if err = json.Unmarshal(data, &evidence); err != nil || evidence.SHA != "6bb0792f5b0e97ef6a8ad7dbdaad86b208a59bfa34bcc9234da0b0fe7354f55b" || len(evidence.Cases) != 3 {
		t.Fatal("native serializer evidence", err)
	}
	for _, tc := range evidence.Cases {
		frame, err := hex.DecodeString(tc.Frame)
		if err != nil || tc.Capacity != 1 {
			t.Fatal("native frame", err)
		}
		for _, echo := range []Echo{EchoNone, EchoByte, EchoFrame} {
			rx := []byte{}
			if echo != EchoNone {
				rx = append(rx, frame...)
			}
			rx = append(rx, response(1)...)
			wire := &fragmented{rx: bytes.NewReader(rx)}
			reply, err := advancedCalibrationCall(&Client{Transport: wire, Echo: echo}, tc.Action)
			if err != nil || !bytes.Equal(reply, []byte{1}) || !bytes.Equal(wire.tx.Bytes(), frame) {
				t.Fatal("native advanced request/reply", tc.Action, echo, err, wire.tx.Bytes())
			}
		}
	}
}
func TestAdvancedCalibrationExactReplyShapeOpaqueValuesAndNoRetries(t *testing.T) {
	for _, action := range []string{"reset", "restart", "force_finish"} {
		for value := 0; value < 256; value++ {
			wire := &fragmented{rx: bytes.NewReader(response(byte(value)))}
			reply, err := advancedCalibrationCall(&Client{Transport: wire, Echo: EchoNone}, action)
			if err != nil || !bytes.Equal(reply, []byte{byte(value)}) || wire.tx.Len() != 4 {
				t.Fatal("raw response changed or speculative extra command", action, value, err)
			}
		}
		for _, length := range []int{0, 2, 3} {
			wire := &fragmented{rx: bytes.NewReader(response(make([]byte, length)...))}
			if _, err := advancedCalibrationCall(&Client{Transport: wire, Echo: EchoNone}, action); err == nil || wire.tx.Len() != 4 {
				t.Fatal("bad reply accepted or retried", action, length, err)
			}
		}
		for _, rx := range [][]byte{nil, {83, 1, 1, 0}, {0xca, 1, 0x10, 0xdb}} {
			wire := &fragmented{rx: bytes.NewReader(rx)}
			if _, err := advancedCalibrationCall(&Client{Transport: wire, Echo: EchoNone}, action); err == nil || wire.tx.Len() != 4 {
				t.Fatal("transport failure accepted or retried", action, err)
			}
		}
		wire := &fragmented{rx: bytes.NewReader(nil)}
		if _, err := advancedCalibrationCall(&Client{Transport: wire, Version: 2}, action); err == nil || wire.tx.Len() != 0 {
			t.Fatal("unsupported protocol performed I/O", action)
		}
		wire = &fragmented{rx: bytes.NewReader([]byte{0xca, 1, 0x10, 0xdb})}
		_, err := advancedCalibrationCall(&Client{Transport: wire, Echo: EchoNone}, action)
		var status *StatusError
		if !errors.As(err, &status) || status.Status != 0xca || !bytes.Equal(status.Payload, []byte{0x10}) {
			t.Fatal("negative status lost", action, err)
		}
	}
}

func TestAdvancedCalibrationParameterReadExactShapeAndNoWrites(t *testing.T) {
	frame := []byte{0x28, 233, 0x11}
	payload := []byte{201, 202, 203, 204, 205, 206, 207, 208, 209, 210}
	for _, echo := range []Echo{EchoNone, EchoByte, EchoFrame} {
		rx := []byte{}
		if echo != EchoNone {
			rx = append(rx, frame...)
		}
		rx = append(rx, response(payload...)...)
		wire := &fragmented{rx: bytes.NewReader(rx)}
		got, err := (&Client{Transport: wire, Echo: echo}).ReadAdvancedCalibrationParameters()
		if err != nil || !bytes.Equal(got, payload) || !bytes.Equal(wire.tx.Bytes(), frame) {
			t.Fatal("read-only parameter snapshot", echo, err)
		}
	}
	for _, length := range []int{0, 1, 9, 11, 20} {
		wire := &fragmented{rx: bytes.NewReader(response(make([]byte, length)...))}
		if _, err := (&Client{Transport: wire, Echo: EchoNone}).ReadAdvancedCalibrationParameters(); err == nil || !bytes.Equal(wire.tx.Bytes(), frame) {
			t.Fatal("malformed reply accepted or additional request", length, err)
		}
	}
	for _, version := range []byte{1, 2} {
		wire := &fragmented{rx: bytes.NewReader(nil)}
		if _, err := (&Client{Transport: wire, Version: version}).ReadAdvancedCalibrationParameters(); err == nil || wire.tx.Len() != 0 {
			t.Fatal("unverified protocol performed I/O")
		}
	}
	wire := &fragmented{rx: bytes.NewReader([]byte{0xca, 1, 0x10, 0xdb})}
	_, err := (&Client{Transport: wire, Echo: EchoNone}).ReadAdvancedCalibrationParameters()
	var status *StatusError
	if !errors.As(err, &status) || status.Status != 0xca || !bytes.Equal(status.Payload, []byte{0x10}) || !bytes.Equal(wire.tx.Bytes(), frame) {
		t.Fatal("missing parameter invented data or retried", err)
	}
}
