package obd

import (
	"context"
	"encoding/binary"
	"fmt"
	"time"
)

// ACProbe retains undecoded replies to early Toyota read-only status PIDs.
// A response is not evidence of a validated compressor-state mapping.
type ACProbe struct {
	Time    time.Time `json:"time"`
	Request string    `json:"request"`
	Lines   []string  `json:"lines"`
}

func (c *Client) ProbeCompressor(ctx context.Context) ([]ACProbe, error) {
	var replies []ACProbe
	for _, request := range []string{"01E0", "01EF", "01E8"} {
		reply := ACProbe{Time: time.Now().UTC(), Request: request}
		lines, err := c.command(ctx, request)
		if err != nil {
			return replies, err
		}
		reply.Lines = lines
		replies = append(replies, reply)
	}
	return replies, nil
}

// SwitchReading is an observed ECU-reported state. A nil reading means unknown,
// never off. Time is the read time, not the exact physical switching instant.
type SwitchReading struct {
	Time time.Time `json:"time"`
	On   bool      `json:"on"`
}

func (c *Client) SetCompressor(enabled bool) { c.compressorEnabled = enabled }

func (c *Client) compressorDue(now time.Time) bool {
	return c.compressorEnabled && !c.compressorUnavailable && (c.compressorAttempt.IsZero() || now.Sub(c.compressorAttempt) >= time.Second)
}

// The early Toyota K-Line PID EF mapping was checked on this 2004 Prado:
// 41 EF 20 42 02 (off), 41 EF 20 4A 02 (on), then back to off.
// This is the ECU's clutch-control status, not independent mechanical feedback.
func (c *Client) readCompressor(ctx context.Context) error {
	if !c.compressorChecked {
		mask, err := c.readPID(ctx, 0xe0, 4)
		if err != nil {
			return err
		}
		c.compressorChecked = true
		c.compressorUnavailable = mask == nil || binary.BigEndian.Uint32(mask)&(1<<(32-15)) == 0
		return nil
	}
	now := time.Now().UTC()
	data, err := c.readPID(ctx, 0xef, 3)
	if err != nil {
		return err
	}
	c.compressorAttempt = now
	if data == nil {
		c.compressorUnavailable = true
		c.compressorReading = nil
		return nil
	}
	reading, err := decodeCompressor(data, now)
	if err != nil {
		return err
	}
	c.compressorReading = reading
	return nil
}

func decodeCompressor(data []byte, at time.Time) (*SwitchReading, error) {
	if len(data) != 3 {
		return nil, fmt.Errorf("Toyota 01EF status requires three data bytes")
	}
	return &SwitchReading{Time: at, On: data[1]&0x08 != 0}, nil
}
