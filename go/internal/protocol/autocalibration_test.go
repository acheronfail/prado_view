package protocol

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"testing"
)

func calibrationCall(c *Client, action string) ([]byte, error) {
	switch action {
	case "start":
		return c.RequestCalibrationStart()
	case "poll":
		return c.ReadCalibrationStatus()
	case "stop":
		return c.RequestCalibrationStop()
	case "finalise":
		return c.RequestCalibrationFinalise()
	default:
		panic(action)
	}
}

func TestCalibrationNativeWireEvidence(t *testing.T) {
	b, err := os.ReadFile("../../research/autocal_runtime_evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var evidence struct {
		SHA   string `json:"protocol_dll_sha256"`
		Cases []struct {
			Action string `json:"action"`
			Frame  string `json:"frame"`
		} `json:"wire_cases"`
	}
	if err := json.Unmarshal(b, &evidence); err != nil {
		t.Fatal(err)
	}
	if evidence.SHA != "6bb0792f5b0e97ef6a8ad7dbdaad86b208a59bfa34bcc9234da0b0fe7354f55b" || len(evidence.Cases) != 4 {
		t.Fatal("missing native serializer evidence")
	}
	for _, tc := range evidence.Cases {
		for _, echo := range []Echo{EchoNone, EchoByte, EchoFrame} {
			t.Run(tc.Action+"/"+string(echo), func(t *testing.T) {
				frame, err := hex.DecodeString(tc.Frame)
				if err != nil {
					t.Fatal(err)
				}
				payload := []byte{0xa5, 0x5a}
				if tc.Action == "poll" {
					payload = []byte{12, 0, 0x81, 0x55, 0xaa}
				}
				rx := []byte{}
				if echo != EchoNone {
					rx = append(rx, frame...)
				}
				rx = append(rx, response(payload...)...)
				wire := &fragmented{rx: bytes.NewReader(rx)}
				c := &Client{Transport: wire, Echo: echo}
				got, err := calibrationCall(c, tc.Action)
				if err != nil || !bytes.Equal(got, payload) || !bytes.Equal(wire.tx.Bytes(), frame) {
					t.Fatalf("reply %x, request %x: %v", got, wire.tx.Bytes(), err)
				}
			})
		}
	}
}

func TestCalibrationReplyBoundsAndNoRetries(t *testing.T) {
	for _, action := range []string{"start", "poll", "stop", "finalise"} {
		for size := 0; size <= 6; size++ {
			wire := &fragmented{rx: bytes.NewReader(response(make([]byte, size)...))}
			c := &Client{Transport: wire, Echo: EchoNone}
			got, err := calibrationCall(c, action)
			valid := size <= 2
			if action == "poll" {
				valid = size == 5
			}
			if (err == nil) != valid || valid && len(got) != size {
				t.Fatalf("%s length %d: %x, %v", action, size, got, err)
			}
			wantLength := 3
			if action == "finalise" {
				wantLength = 4
			}
			if wire.tx.Len() != wantLength {
				t.Fatal("unexpected retry")
			}
		}
		wire := &fragmented{rx: bytes.NewReader(nil)}
		if _, err := calibrationCall(&Client{Transport: wire, Version: 2}, action); err == nil || wire.tx.Len() != 0 {
			t.Fatal("unsupported protocol performed I/O")
		}
	}
}

func TestCalibrationTransportErrors(t *testing.T) {
	negative := []byte{0x96, 0, 0x96}
	corrupt := response(0, 0)
	corrupt[len(corrupt)-1]++
	for _, action := range []string{"start", "poll", "stop", "finalise"} {
		for _, rx := range [][]byte{nil, negative, corrupt} {
			wire := &fragmented{rx: bytes.NewReader(rx)}
			_, err := calibrationCall(&Client{Transport: wire, Echo: EchoNone}, action)
			if err == nil {
				t.Fatal("accepted failed transaction")
			}
			var status *StatusError
			if bytes.Equal(rx, negative) && (!errors.As(err, &status) || status.Status != 0x96) {
				t.Fatalf("lost negative ECU status: %v", err)
			}
		}
	}
}
