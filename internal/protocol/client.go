// Package protocol implements read operations and narrow injector/fault-clear
// writes recovered from ProtoAeb.dll.
// Record IDs and engineering units are deliberately left to the caller.
package protocol

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

type Echo string

const (
	EchoByte  Echo = "byte"
	EchoFrame Echo = "frame"
	EchoNone  Echo = "none"
)

// StatusError is a checksum-validated negative ECU response. Consuming its
// complete frame is necessary for the legacy version-query fallback.
type StatusError struct {
	Status  byte
	Payload []byte
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("ECU status 0x%02x, payload %x", e.Status, e.Payload)
}

// Client is synchronous; a transport timeout must be supplied by the caller.
// After any transaction error, close the transport rather than reusing a
// potentially misaligned stream. No retries are implemented. Exposed writes are
// limited to injector override and fault clearing. The caller must check ECU
// capabilities, save evidence and manage readback/restoration as appropriate
// while owning the transport.
type Client struct {
	Transport io.ReadWriter
	Echo      Echo
	Version   byte
}

func Sum(b []byte) byte {
	var s byte
	for _, v := range b {
		s += v
	}
	return s
}

func Request(body []byte) []byte {
	frame := append([]byte(nil), body...)
	return append(frame, Sum(body))
}

// DecodeResponse validates one complete ACK/count/payload/checksum frame.
// The checksum covers response bytes only: the DLL resets its accumulator
// after sending the request and checking its echo (VA 0x4176f4).
func DecodeResponse(frame []byte) ([]byte, error) {
	if len(frame) < 3 {
		return nil, fmt.Errorf("response is shorter than ACK/count/checksum")
	}
	if len(frame) != int(frame[1])+3 {
		return nil, fmt.Errorf("length byte %d does not match frame size %d", frame[1], len(frame))
	}
	if got, want := frame[len(frame)-1], Sum(frame[:len(frame)-1]); got != want {
		return nil, fmt.Errorf("response checksum 0x%02x, expected 0x%02x", got, want)
	}
	if frame[0] != 0x53 {
		return nil, &StatusError{Status: frame[0], Payload: append([]byte(nil), frame[2:len(frame)-1]...)}
	}
	return append([]byte(nil), frame[2:len(frame)-1]...), nil
}

func writeAll(w io.Writer, b []byte) error {
	for len(b) > 0 {
		n, err := w.Write(b)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		b = b[n:]
	}
	return nil
}

func (c *Client) checkEcho(want []byte) error {
	got := make([]byte, len(want))
	if _, err := io.ReadFull(c.Transport, got); err != nil {
		return fmt.Errorf("read echo: %w", err)
	}
	if !bytes.Equal(got, want) {
		return fmt.Errorf("echo %x, expected %x", got, want)
	}
	return nil
}

func (c *Client) exchange(body []byte) ([]byte, error) {
	frame := Request(body)
	switch c.Echo {
	case EchoByte:
		for _, v := range frame {
			if err := writeAll(c.Transport, []byte{v}); err != nil {
				return nil, err
			}
			if err := c.checkEcho([]byte{v}); err != nil {
				return nil, err
			}
		}
	case EchoFrame, EchoNone:
		if err := writeAll(c.Transport, frame); err != nil {
			return nil, err
		}
		if c.Echo == EchoFrame {
			if err := c.checkEcho(frame); err != nil {
				return nil, err
			}
		}
	default:
		return nil, fmt.Errorf("unknown echo mode %q", c.Echo)
	}
	// Captured legacy negative replies use the same length/checksum envelope.
	// Consume only established statuses; unknown layouts stop the connection.
	status := make([]byte, 1)
	if _, err := io.ReadFull(c.Transport, status); err != nil {
		return nil, fmt.Errorf("read ACK: %w", err)
	}
	if status[0] != 0x53 && status[0] != 0xca && status[0] != 0x96 {
		return nil, fmt.Errorf("ECU status 0x%02x (expected ACK 0x53)", status[0])
	}
	length := make([]byte, 1)
	if _, err := io.ReadFull(c.Transport, length); err != nil {
		return nil, fmt.Errorf("read length: %w", err)
	}
	tail := make([]byte, int(length[0])+1)
	if _, err := io.ReadFull(c.Transport, tail); err != nil {
		return nil, fmt.Errorf("read payload: %w", err)
	}
	return DecodeResponse(append(append(status, length...), tail...))
}

// Identify follows GetIdentification (VA 0x417c54).
func (c *Client) Identify() ([]byte, error) { return c.exchange([]byte{0, 2}) }

// Connect follows the initial session sequence at VA 0x417e7c. Parameter
// reads select the legacy or version-2 banked layout from the returned version.
func (c *Client) Connect() (byte, error) {
	if _, err := c.exchange([]byte{1, 0, 0x3a}); err != nil {
		return 0, fmt.Errorf("connect: %w", err)
	}
	version, err := c.exchange([]byte{0, 0x25})
	if err != nil {
		var status *StatusError
		// Captured on the user's ECU: CA 01 10 DB means the version query
		// is unsupported. The official client retains version 0 and continues.
		if errors.As(err, &status) && status.Status == 0xca && len(status.Payload) == 1 && status.Payload[0] == 0x10 {
			c.Version = 0
			return 0, nil
		}
		return 0, fmt.Errorf("protocol version: %w", err)
	}
	if len(version) == 0 {
		return 0, fmt.Errorf("empty protocol version")
	}
	if version[0] > 2 {
		return 0, fmt.Errorf("unsupported protocol version %d", version[0])
	}
	c.Version = version[0]
	return version[0], nil
}

// ReadRecord is the scalar-parameter compatibility API. For streaming
// diagnostic packets, use ReadPacket (command 0x48).
func (c *Client) ReadRecord(id byte) ([]byte, error) {
	return c.ReadParameter(uint16(id), -1, -1, false)
}

// ReadPacket follows DLL VA 0x4195fc (vtable slot 0xac). This is the
// packet read used by the main telemetry refresher and cylinder diagnostics.
// It differs from scalar/vector parameter reads (08/28).
func (c *Client) ReadPacket(id byte) ([]byte, error) { return c.exchange([]byte{0x48, id}) }

// WriteInjectorOverrideMask writes only scalar172 as uint16LE. A set bit selects
// petrol substitution for that wire channel; zero restores normal channel selection.
// DLL419848 (slot b8) emits12/ID/word;419998 (slot15c) emits13/ID/bank/word.
// This primitive does not decide channel availability or verify state readback.
func (c *Client) WriteInjectorOverrideMask(mask uint16) error {
	if mask & ^uint16(0x03ff) != 0 {
		return fmt.Errorf("injector mask contains unknown channel bits")
	}
	if c.Version > 2 {
		return fmt.Errorf("unsupported protocol version %d", c.Version)
	}
	body := []byte{0x12, 172}
	if c.Version == 2 {
		body = []byte{0x13, 172, 0}
	}
	body = append(body, byte(mask), byte(mask>>8))
	payload, err := c.exchange(body)
	if err != nil {
		return fmt.Errorf("write injector override: %w", err)
	}
	if len(payload) != 0 {
		return fmt.Errorf("unexpected injector-write acknowledgement payload %x", payload)
	}
	return nil
}

// ReadParameter implements scalar, vector, vector-element, matrix-row and
// matrix-element reads. SerialCode is the number stored in the app's forms.
// row/column = -1 select the whole value/vector; otherwise they are zero-based.
// Width and signedness control reply interpretation, not request framing.
func (c *Client) ReadParameter(code uint16, row, column int, vector bool) ([]byte, error) {
	if row < -1 || row > 255 || column < -1 || column > 255 || (column >= 0 && row < 0) {
		return nil, fmt.Errorf("invalid row/column")
	}
	command := byte(8)
	if row >= 0 {
		command = 9
	}
	if column >= 0 {
		command = 10
	}
	if vector && column < 0 {
		command |= 0x20
	}
	body := []byte{command}
	if c.Version == 2 {
		body[0]++ // version 2 carries a separate record-bank byte
		body = append(body, byte(code), byte(code>>8))
	} else {
		if code >= 255 {
			if c.Version < 1 || code > 510 {
				return nil, fmt.Errorf("serial code %d requires extended-record support", code)
			}
			// Legacy extended record space: subtract 255, use the default
			// device selector 0xff (DLL object offset 0x288).
			body = append(body, 0xff, byte(code-255))
		} else {
			body = append(body, byte(code))
		}
	}
	if row >= 0 {
		body = append(body, byte(row))
	}
	if column >= 0 {
		body = append(body, byte(column))
	}
	return c.exchange(body)
}

// Disconnect ends the diagnostic session; it does not close the transport.
func (c *Client) Disconnect() error { _, err := c.exchange([]byte{0, 1}); return err }

// Words exposes a possible uint16 little-endian interpretation for analysis.
// An odd trailing byte is not silently discarded.
func Words(payload []byte) ([]uint16, error) {
	if len(payload)%2 != 0 {
		return nil, fmt.Errorf("odd payload length %d", len(payload))
	}
	words := make([]uint16, len(payload)/2)
	for i := range words {
		words[i] = binary.LittleEndian.Uint16(payload[i*2:])
	}
	return words, nil
}
