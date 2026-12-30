// Package obd reads Toyota engine data through an ELM327-compatible adapter.
package obd

import (
	"bufio"
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
	"time"
)

type Client struct {
	input                  *bufio.Reader
	output                 io.Writer
	singleResponse         map[byte]bool
	singleResponseDisabled map[byte]bool
	auxiliary              Sample
	compressorEnabled      bool
	compressorChecked      bool
	compressorUnavailable  bool
	compressorAttempt      time.Time
	compressorReading      *SwitchReading
	diagnostics            bool
	diagnosticReadings     [4]*Reading
	diagnosticAttempt      [4]time.Time
	diagnosticUnavailable  [4]bool
	// Only validated Mode 01 replies on this link may be watched.
	watchable [256]bool
	format    pidFormat
}

type Reading struct {
	Time  time.Time `json:"time"`
	Value float64   `json:"value"`
}

type Sample struct {
	ACCompressor *SwitchReading `json:"ac_compressor,omitempty"`
	LTFT1        *Reading       `json:"ltft_bank1,omitempty"`
	LTFT2        *Reading       `json:"ltft_bank2,omitempty"`
	Coolant      *Reading       `json:"coolant,omitempty"`
	VehicleSpeed *Reading       `json:"vehicle_speed,omitempty"` // km/h
	Time         time.Time      `json:"time"`
	AuxTime      time.Time      `json:"aux_time,omitempty"`
	RPM          *float64       `json:"rpm,omitempty"`
	STFT1        *float64       `json:"stft_bank1_pct,omitempty"`
	STFT2        *float64       `json:"stft_bank2_pct,omitempty"`
	Status       [2]byte        `json:"fuel_system_status"`
}

func ConnectPrado(ctx context.Context, transport io.ReadWriter) (*Client, error) {
	client := &Client{input: bufio.NewReader(transport), output: transport, singleResponse: make(map[byte]bool)}
	if _, err := client.command(ctx, "ATZ"); err != nil {
		return nil, err
	}
	// OBD2 Australia's published sequence for early Prado models uses KWP
	// slow initialization at address 0x13 and a 9600 baud vehicle link.
	// With memory disabled, Try Protocol selects protocol 4 for this session.
	for _, command := range []string{"ATE0", "ATL0", "ATH0", "ATM0", "ATIB96", "ATIIA13", "ATSH8213F0", "ATTP4"} {
		reply, err := client.command(ctx, command)
		if err != nil {
			return nil, err
		}
		if len(reply) != 1 || reply[0] != "OK" {
			return nil, fmt.Errorf("adapter rejected %s: %q", command, reply)
		}
	}
	if data, err := client.readPID(ctx, 0, 4); err != nil {
		return nil, err
	} else if data == nil {
		return nil, fmt.Errorf("Prado ECU did not respond to the supported-PID query (0100)")
	}
	return client, nil
}

// ResumePrado restores the normal profile on the same open adapter after a
// temporary change of target. Keep validated PID choices, not cached readings.
func (c *Client) ResumePrado(ctx context.Context, transport io.ReadWriter) error {
	next, err := ConnectPrado(ctx, transport)
	if err != nil {
		return err
	}
	next.SetCompressor(c.compressorEnabled)
	next.SetDiagnostics(c.diagnostics)
	next.watchable, next.format = c.watchable, c.format
	*c = *next
	return nil
}

// SetDiagnostics enables slower LTFT, coolant and vehicle speed reads. Configure before polling.
func (c *Client) SetDiagnostics(enabled bool) { c.diagnostics = enabled }

// readDiagnostic limits each cycle to one extra request, with separate actual
// measurement timestamps. Unsupported optional PIDs stay absent for this link.
func (c *Client) readDiagnostic(ctx context.Context) error {
	now := time.Now().UTC()
	for i, field := range []struct {
		pid      byte
		interval time.Duration
	}{{0x07, 5 * time.Second}, {0x09, 5 * time.Second}, {0x05, 10 * time.Second}, {0x0d, 5 * time.Second}} {
		if c.diagnosticUnavailable[i] || (!c.diagnosticAttempt[i].IsZero() && now.Sub(c.diagnosticAttempt[i]) < field.interval) {
			continue
		}
		data, err := c.readPID(ctx, field.pid, 1)
		if err != nil {
			return err
		}
		c.diagnosticAttempt[i] = now
		if data == nil {
			c.diagnosticUnavailable[i] = true
			return nil
		}
		value := float64(data[0])
		switch field.pid {
		case 0x07, 0x09:
			value = (value - 128) * 100 / 128
		case 0x05:
			value -= 40
		}
		c.diagnosticReadings[i] = &Reading{Time: now, Value: value}
		return nil
	}
	return nil
}

func (c *Client) Next(ctx context.Context) (Sample, error) { return c.next(ctx, true, true) }

// NextTrims prioritizes both trim PIDs, refreshing loop status every
// two seconds. RPM is supplied by the gas ECU; use Next for standalone RPM.
// AuxTime preserves when the slower loop-status fields were actually read.
func (c *Client) NextTrims(ctx context.Context) (Sample, error) {
	return c.next(ctx, c.auxiliary.AuxTime.IsZero() || time.Since(c.auxiliary.AuxTime) >= 2*time.Second, false)
}

func (c *Client) next(ctx context.Context, refreshAux bool, readRPM bool) (Sample, error) {
	sample := Sample{Time: time.Now().UTC()}
	var data []byte
	var err error
	if refreshAux {
		data, err = c.readPID(ctx, 0x03, 2)
		if err != nil {
			return sample, err
		}
		copy(sample.Status[:], data)
		sample.AuxTime = sample.Time
	} else {
		sample.Status = c.auxiliary.Status
		if readRPM {
			sample.RPM = c.auxiliary.RPM
		}
		sample.AuxTime = c.auxiliary.AuxTime
	}
	// Status already consumes this cycle's extra-query budget. Spread the
	// optional fields over other cycles instead of delaying one frame by all of them.
	if !refreshAux || readRPM {
		if c.compressorDue(time.Now()) {
			if err := c.readCompressor(ctx); err != nil {
				return sample, err
			}
		} else if c.diagnostics {
			if err := c.readDiagnostic(ctx); err != nil {
				return sample, err
			}
		}
	}
	sample.Time = time.Now().UTC()
	if c.compressorEnabled {
		sample.ACCompressor = c.compressorReading
	}
	if c.diagnostics {
		sample.LTFT1 = c.diagnosticReadings[0]
		sample.LTFT2 = c.diagnosticReadings[1]
		sample.Coolant = c.diagnosticReadings[2]
		sample.VehicleSpeed = c.diagnosticReadings[3]
	}
	for _, reading := range []struct {
		pid  byte
		dest **float64
	}{{0x06, &sample.STFT1}, {0x08, &sample.STFT2}} {
		data, err := c.readPID(ctx, reading.pid, 1)
		if err != nil {
			return sample, err
		}
		if data != nil {
			trim := (float64(data[0]) - 128) * 100 / 128
			*reading.dest = &trim
		}
	}
	if refreshAux {
		if readRPM {
			data, err = c.readPID(ctx, 0x0c, 2)
			if err == nil && data != nil {
				rpm := float64(int(data[0])*256+int(data[1])) / 4
				sample.RPM = &rpm
			}
		}
		if err == nil {
			c.auxiliary = sample
		}
	}
	return sample, err
}

func (c *Client) command(ctx context.Context, command string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	request := command + "\r"
	n, err := io.WriteString(c.output, request)
	if err == nil && n != len(request) {
		err = io.ErrShortWrite
	}
	if err != nil {
		return nil, fmt.Errorf("write %s: %w", command, err)
	}
	var response strings.Builder
	for response.Len() < 4096 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		b, err := c.input.ReadByte()
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", command, err)
		}
		if b == '>' {
			var lines []string
			for _, line := range strings.FieldsFunc(response.String(), func(r rune) bool { return r == '\r' || r == '\n' }) {
				line = strings.ToUpper(strings.TrimSpace(line))
				if line != "" && strings.Join(strings.Fields(line), "") != command {
					lines = append(lines, line)
				}
			}
			return lines, nil
		}
		response.WriteByte(b)
	}
	return nil, fmt.Errorf("adapter reply to %s exceeded 4096 bytes", command)
}

// Keep the shared reader at an ELM prompt even if a diagnostic HTTP request
// is cancelled. The adapter has a finite read timeout and disconnecting
// closes the port. Cancellation is honoured before the next command.
func (c *Client) diagnosticCommand(ctx context.Context, command string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return c.command(context.WithoutCancel(ctx), command)
}

func (c *Client) readPID(ctx context.Context, pid byte, size int) ([]byte, error) {
	command := fmt.Sprintf("01%02X", pid)
	// Only shorten the adapter's final wait after an unrestricted query has
	// established that this addressed ECU returns exactly one response.
	limited := c.singleResponse[pid]
	if limited {
		command += "1"
	}
	lines, err := c.command(ctx, command)
	if err == nil && limited && len(lines) == 1 && lines[0] == "?" {
		delete(c.singleResponse, pid)
		if c.singleResponseDisabled == nil {
			c.singleResponseDisabled = make(map[byte]bool)
		}
		c.singleResponseDisabled[pid] = true
		command = fmt.Sprintf("01%02X", pid)
		lines, err = c.command(ctx, command)
	}
	if err != nil {
		return nil, err
	}
	var result []byte
	unavailable := false
	for _, line := range lines {
		line = strings.TrimSpace(strings.TrimPrefix(line, "SEARCHING..."))
		if after, found := strings.CutPrefix(line, "BUS INIT:"); found {
			init := strings.TrimLeft(after, " .")
			if !strings.HasPrefix(init, "OK") {
				return nil, fmt.Errorf("bus initialization failed for %s: %q", command, line)
			}
			line = strings.TrimSpace(init[2:])
		}
		if line == "" {
			continue
		}
		if line == "NO DATA" || strings.Join(strings.Fields(line), "") == "7F0112" {
			unavailable = true
			continue
		}
		data, err := hex.DecodeString(strings.Join(strings.Fields(line), ""))
		if err != nil || len(data) != size+2 || data[0] != 0x41 || data[1] != pid || result != nil {
			return nil, fmt.Errorf("unexpected reply to %s: %q", command, lines)
		}
		result = data[2:]
	}
	if result == nil && !unavailable || result != nil && unavailable {
		return nil, fmt.Errorf("ambiguous or empty reply to %s: %q", command, lines)
	}
	if result != nil && c.singleResponse != nil && !c.singleResponseDisabled[pid] {
		c.singleResponse[pid] = true
	}
	return result, nil
}
