package gui

import (
	"aeb.local/client/internal/obdble"
	"bufio"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"aeb.local/client/internal/obd"
	"aeb.local/client/internal/telemetry"
)

func TestOBDConnectionAndCancellation(t *testing.T) {
	c := testController(t)
	c.options.OpenOBD = func(ctx context.Context, name string) (io.ReadWriteCloser, error) {
		client, peer := net.Pipe()
		go func() {
			defer peer.Close()
			input := bufio.NewReader(peer)
			for {
				request, err := input.ReadString('\r')
				if err != nil {
					return
				}
				reply := "OK\r>"
				command := strings.TrimSpace(request)
				if len(command) == 5 && strings.HasPrefix(command, "01") {
					command = command[:4]
				}
				switch command {
				case "ATZ":
					reply = "ELM327 v1.5\r>"
				case "0100":
					reply = "BUS INIT: ...OK\r4100BF9FA891\r>"
				case "0103":
					reply = "41030202\r>"
				case "0106":
					reply = "410672\r>"
				case "0108":
					reply = "41088A\r>"
				case "01E0":
					reply = "41E0911205F0\r>"
				case "01EF":
					reply = "41EF204202\r>"
				case "0107":
					reply = "410790\r>"
				case "0109":
					reply = "410970\r>"
				case "0105":
					reply = "41057D\r>"
				case "010C":
					reply = "410C0BB8\r>"
				}
				if _, err = io.WriteString(peer, reply); err != nil {
					return
				}
			}
		}()
		return client, nil
	}
	if err := c.ConnectOBD("OBD-AUS", true, true); err != nil {
		t.Fatal(err)
	}
	if err := c.ConnectOBD("OBD-AUS", true, true); err == nil {
		t.Fatal("duplicate connection accepted")
	}
	deadline := time.After(2 * time.Second)
	for c.OBD().Status != "connected" {
		select {
		case <-deadline:
			t.Fatal("connection did not complete", c.OBD())
		default:
			time.Sleep(time.Millisecond)
		}
	}
	state := c.OBD()
	if state.Sample == nil || state.Sample.STFT1 == nil || *state.Sample.STFT1 != -10.9375 || state.Sample.STFT2 == nil || *state.Sample.STFT2 != 7.8125 {
		t.Fatalf("wrong trim data: %+v", state.Sample)
	}
	c.DisconnectOBD()
	select {
	case <-c.obdDone:
	case <-time.After(time.Second):
		t.Fatal("cancel did not unblock OBD transport")
	}
	if state := c.OBD(); state.Status != "disconnected" || state.Error != "" {
		t.Fatal(state)
	}
	c.close(true)
	if err := c.ConnectOBD("OBD-AUS", true, true); err == nil {
		t.Fatal("connected after shutdown")
	}
}

func TestOBDRecordingReplayAndCSV(t *testing.T) {
	c := testController(t)
	s, err := newDemo().Next(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	trim1, trim2, rpm := -10.9375, 0.0, 750.0
	engine := &obd.Sample{Time: s.Time.Add(-time.Second), STFT1: &trim1, STFT2: &trim2, RPM: &rpm, Status: [2]byte{2, 2}, ACCompressor: &obd.SwitchReading{Time: s.Time.Add(-time.Second), On: false}, LTFT1: &obd.Reading{Time: s.Time.Add(-time.Second), Value: 12.5}, Coolant: &obd.Reading{Time: s.Time.Add(-2 * time.Second), Value: 85}}
	c.state.Source = "serial"
	c.obdState = OBDState{Status: "connected", Sample: engine}
	var recorded bytes.Buffer
	if err := c.captureSample(s, &liveWriter{}, json.NewEncoder(&recorded), false); err != nil {
		t.Fatal(err)
	}
	var saved telemetry.Snapshot
	if err := json.Unmarshal(recorded.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	replay, err := recompute(saved)
	if err != nil {
		t.Fatal(err)
	}
	if got := view(replay).Engine; got == nil || got.Time != engine.Time || got.STFT1 == nil || *got.STFT1 != trim1 {
		t.Fatal("OBD reading lost in replay", got)
	}
	var output bytes.Buffer
	if err := exportCSV(&output, bytes.NewReader(recorded.Bytes())); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&output).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	columns := map[string]string{}
	for i, name := range rows[0] {
		columns[name] = rows[1][i]
	}
	if columns["ac_compressor_on"] != "false" || columns["ac_compressor_time"] == "" {
		t.Fatal("off state lost in CSV", columns)
	}
	if columns["ltft_bank1_pct"] != "12.5" || columns["coolant_c"] != "85" {
		t.Fatal("diagnostic CSV values lost", columns)
	}
	if columns["stft_bank1_pct"] != "-10.9375" || columns["stft_bank2_pct"] != "0" || columns["fuel_system1_status_hex"] != "02" || columns["obd_time"] != engine.Time.Format(time.RFC3339Nano) {
		t.Fatal(columns)
	}
	for _, status := range []string{"connected", "disconnected"} {
		c.obdState.Status = status
		engine.Time = s.Time.Add(-6 * time.Second)
		var out bytes.Buffer
		if err := c.captureSample(s, &liveWriter{}, json.NewEncoder(&out), false); err != nil {
			t.Fatal(err)
		}
		var stale telemetry.Snapshot
		if err := json.Unmarshal(out.Bytes(), &stale); err != nil {
			t.Fatal(err)
		}
		if stale.Engine != nil {
			t.Fatal("stale OBD reading attached")
		}
	}
}

func TestOBDDiscovery(t *testing.T) {
	c := testController(t)
	calls := 0
	c.options.ScanOBD = func(ctx context.Context, d time.Duration) ([]obdble.Device, error) {
		calls++
		return []obdble.Device{{ID: "found-uuid", Name: "OBD-AUS", RSSI: -60}}, nil
	}
	mux := http.NewServeMux()
	obdRoutes(mux, c)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest("POST", "/api/obd/scan", nil))
	if response.Code != 200 || !strings.Contains(response.Body.String(), "found-uuid") || calls != 1 {
		t.Fatal(response.Code, response.Body.String())
	}
	c.obdState.Status = "connected"
	response = httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest("POST", "/api/obd/scan", nil))
	if response.Code != 409 || calls != 1 {
		t.Fatal("scan started during connection", response.Code, calls)
	}
}
