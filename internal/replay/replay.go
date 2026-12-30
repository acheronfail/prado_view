// Package replay imports the device-scoped macOS Wine serial capture format.
package replay

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/acheronfail/prado_view/internal/protocol"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

type Event struct {
	TimeNS int64  `json:"time_ns"`
	Kind   string `json:"kind"`
	Hex    string `json:"hex"`
}
type Transaction struct {
	Time     time.Time `json:"time"`
	Request  string    `json:"request_hex"`
	Response string    `json:"response_hex"`
	Status   byte      `json:"status"`
	Payload  string    `json:"payload_hex"`
}
type Result struct {
	Transactions []Transaction
	Snapshots    []telemetry.Snapshot
	Rejected     int
}

// Import expects the buffered, whole-request writes observed in the captured
// Wine session. It rejects partial writes, missing echoes, checksum failures
// and ambiguous envelopes rather than attempting heuristic resynchronization.
func Import(input io.Reader) (Result, error) {
	var result Result
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 65536), 1024*1024)
	var request, received []byte
	var lastTime int64
	flush := func() {
		if len(request) == 0 {
			return
		}
		if len(request) < 3 || protocol.Sum(request[:len(request)-1]) != request[len(request)-1] || !bytes.HasPrefix(received, request) {
			result.Rejected++
			return
		}
		frame := received[len(request):]
		if len(frame) < 3 || len(frame) != int(frame[1])+3 || protocol.Sum(frame[:len(frame)-1]) != frame[len(frame)-1] {
			result.Rejected++
			return
		}
		result.Transactions = append(result.Transactions, Transaction{Time: time.Unix(0, lastTime).UTC(), Request: hex.EncodeToString(request), Response: hex.EncodeToString(frame), Status: frame[0], Payload: hex.EncodeToString(frame[2 : len(frame)-1])})
	}
	line := 0
	for scanner.Scan() {
		line++
		var event Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return result, fmt.Errorf("event %d: %w", line, err)
		}
		b, err := hex.DecodeString(event.Hex)
		if err != nil {
			return result, fmt.Errorf("event %d: %w", line, err)
		}
		if event.Kind == "tx" && len(b) > 0 {
			flush()
			request = append(request[:0], b...)
			received = nil
			lastTime = event.TimeNS
		} else if event.Kind == "rx" && len(b) > 0 {
			received = append(received, b...)
			lastTime = event.TimeNS
		}
	}
	if err := scanner.Err(); err != nil {
		return result, err
	}
	flush()
	var main, petrol, gas *telemetry.Packet
	var timebase uint16
	var identification, serial string
	parameters := map[uint16]telemetry.Parameter{}
	freshPetrol, freshGas := false, false
	for _, t := range result.Transactions {
		if t.Request == "01003a3b" {
			main = nil
			petrol = nil
			gas = nil
			freshPetrol = false
			freshGas = false
		}
		if t.Status != 0x53 {
			continue
		}
		if t.Request == "000202" {
			if identification != "" && identification != t.Payload {
				timebase = 0
				serial = ""
				parameters = map[uint16]telemetry.Parameter{}
			}
			identification = t.Payload
		}
		if t.Request == "280028" {
			if serial != "" && serial != t.Payload {
				timebase = 0
				parameters = map[uint16]telemetry.Parameter{}
			}
			serial = t.Payload
		}
		request, _ := hex.DecodeString(t.Request)
		if len(request) == 3 && (request[0] == 8 || request[0] == 0x28) {
			record := uint16(request[1])
			vector := request[0] == 0x28
			if record == 134 && !vector || vector && (record == 3 || record == 120 || record == 138 || record == 139 || record == 194) {
				parameters[record] = telemetry.Parameter{Record: record, Vector: vector, Time: t.Time, Hex: t.Payload}
			}
		}
		if t.Request == "087981" || t.Request == "09790082" {
			b, _ := hex.DecodeString(t.Payload)
			words, err := protocol.Words(b)
			if err == nil && len(words) == 1 {
				timebase = words[0]
			}
		}
		if len(t.Request) != 6 || t.Request[:2] != "48" {
			continue
		}
		req, _ := hex.DecodeString(t.Request)
		p := &telemetry.Packet{Time: t.Time, Record: req[1], Hex: t.Payload}
		switch req[1] {
		case 1:
			main = p
		case 4:
			petrol = p
			freshPetrol = true
		case 5:
			gas = p
			freshGas = true
		default:
			continue
		}
		if main == nil || petrol == nil || gas == nil || !freshPetrol || !freshGas || timebase == 0 {
			continue
		}
		latest := main.Time
		if petrol.Time.After(latest) {
			latest = petrol.Time
		}
		if gas.Time.After(latest) {
			latest = gas.Time
		}
		earliest := main.Time
		if petrol.Time.Before(earliest) {
			earliest = petrol.Time
		}
		if gas.Time.Before(earliest) {
			earliest = gas.Time
		}
		if latest.Sub(earliest) > time.Second {
			continue
		}
		s, err := telemetry.DecodePackets([]telemetry.Packet{*main, *petrol, *gas}, timebase, "observed ECU scalar record 121")
		if err != nil {
			return result, err
		}
		if identification != "" && len(parameters) > 0 {
			context := &telemetry.Context{Identification: identification, Source: "captured official-app calibration replies"}
			for _, id := range []uint16{3, 120, 134, 138, 139, 194} {
				if p, ok := parameters[id]; ok {
					context.Parameters = append(context.Parameters, p)
				}
			}
			if err := context.Apply(&s.Main); err != nil {
				return result, err
			}
			s.Context = context
		}
		result.Snapshots = append(result.Snapshots, s)
		freshPetrol = false
		freshGas = false
	}
	return result, nil
}
