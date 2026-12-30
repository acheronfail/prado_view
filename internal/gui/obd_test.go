package gui

import (
	"bufio"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"github.com/acheronfail/prado_view/internal/obdble"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/acheronfail/prado_view/internal/obd"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

func TestOBDConnectionAndCancellation(t *testing.T) {
	c := testController(t)
	srsStarted := make(chan struct{})
	release := make(chan struct{})
	reads := 0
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
				case "2100":
					reply = "86F058610080000000AF\r>"
				case "21E1":
					reads++
					if reads == 2 {
						close(srsStarted)
						select {
						case <-release:
						case <-ctx.Done():
							return
						}
					}
					reply = "84F05861E100000E\r>"
					if reads == 3 {
						reply = "NO DATA\r>"
					}
				case "21E2":
					reply = "84F05861E200000F\r>"
				case "13":
					reply = "84F0585301915304\r>"
					if reads >= 6 {
						reply = "82F05853001D\r>"
					}
				case "0100":
					reply = "BUS INIT: ...OK\r4100BF9FA891\r>"
				case "0103":
					reply = "41030202\r>"
				case "0106":
					reply = "410672\r>"
				case "0108":
					time.Sleep(10 * time.Millisecond)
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
				case "010D":
					reply = "410D00\r>"
				case "010C":
					reply = "410C0000\r>"
				case "14":
					reply = "81F058541D\r>"
				}
				if _, err = io.WriteString(peer, reply); err != nil {
					return
				}
			}
		}()
		return client, nil
	}
	if err := c.ConnectOBD("OBD-AUS"); err != nil {
		t.Fatal(err)
	}
	if err := c.ConnectOBD("OBD-AUS"); err == nil {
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
	waitFor(t, func() bool {
		sample := c.OBD().Sample
		return sample != nil && sample.VehicleSpeed != nil && sample.VehicleSpeed.Value == 0 &&
			sample.LTFT1 != nil && sample.LTFT2 != nil && sample.Coolant != nil && sample.ACCompressor != nil
	})
	recording := c.State()
	if !recording.Recording || recording.RecordingCount == 0 || recording.Timeline == nil || !recording.History[0].EngineOnly {
		t.Fatal("OBD did not automatically begin recording", recording.RecordingCount)
	}
	if err := c.SetRecording(context.Background(), recording.Session, false); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return c.State().Count > recording.Count })
	if c.State().Recording || c.OBD().Status != "connected" {
		t.Fatal("stopping recording changed the OBD connection")
	}
	csvPath, err := c.Export("csv")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(csvPath)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(bytes.NewReader(raw)).ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatal("export did not include OBD readings", err)
	}
	for i, name := range rows[0] {
		switch name {
		case "rpm", "gas_pressure_bar", "petrol_group1_A_ms", "manifold_pressure_bar":
			if rows[1][i] != "" {
				t.Fatalf("OBD-only row has a gas ECU reading in %s: %q", name, rows[1][i])
			}
		case "stft_bank1_pct":
			if rows[1][i] != "-10.9375" {
				t.Fatalf("wrong saved trim: %q", rows[1][i])
			}
		}
	}
	if err := c.SetRecording(context.Background(), recording.Session, true); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return c.State().RecordingCount > 0 })
	timeline := c.State().Timeline.ID
	c.options.Open = func(string) (reader, error) { return newDemo(), nil }
	if err := c.Connect("serial", "test-port"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		state := c.State()
		return state.Status == "recording" && !state.History[len(state.History)-1].EngineOnly
	})
	if state := c.State(); state.Timeline.ID != timeline {
		t.Fatal("connecting the gas ECU replaced the ongoing recording")
	}
	// The original port must handle the SRS exchange and resume engine
	// polling without replacing the combined recording.
	before := c.OBD().Sample.Time
	report, err := c.ReadSRS(t.Context(), "OBD-AUS")
	if err != nil || len(report.Reads) != 3 {
		t.Fatalf("SRS: %+v, %v", report, err)
	}
	resumed := func() bool {
		state := c.OBD()
		return state.Status == "connected" && state.Sample.Time.After(before)
	}
	waitFor(t, resumed)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	result := make(chan error, 1)
	go func() { _, err := c.ReadSRS(ctx, "OBD-AUS"); result <- err }()
	select {
	case <-srsStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("no SRS request")
	}
	before = c.OBD().Sample.Time
	if c.OBD().Status != "srs" {
		t.Fatal("engine polling did not pause")
	}
	count := c.State().Count
	waitFor(t, func() bool { return c.State().Count > count })
	cancel()
	if err := <-result; err != context.Canceled {
		t.Fatalf("cancel: %v", err)
	}
	close(release)
	waitFor(t, resumed)
	before = c.OBD().Sample.Time
	if _, err := c.ReadSRS(t.Context(), "OBD-AUS"); err == nil {
		t.Fatal("missing SRS error")
	}
	waitFor(t, resumed)
	if state := c.State(); state.Status != "recording" || state.Timeline.ID != timeline {
		t.Fatal("SRS interrupted LPG recording")
	}
	before = c.OBD().Sample.Time
	snapshot, err := c.ReadSRS(t.Context(), "OBD-AUS")
	if err != nil || snapshot.SnapshotID == "" {
		t.Fatal(snapshot, err)
	}
	data, err := os.ReadFile(filepath.Join(c.options.DataDir, "sessions", snapshot.SnapshotID))
	if err != nil || !bytes.Contains(data, []byte("84F0585301915304")) {
		t.Fatal("missing original reply", err)
	}
	waitFor(t, resumed)
	before = c.OBD().Sample.Time
	clear, err := c.srsSession(t.Context(), "OBD-AUS", snapshot.SnapshotID)
	if err != nil || !clear.ClearAttempted || clear.ClearReply == nil {
		t.Fatal(clear, err)
	}
	waitFor(t, resumed)
	before = c.OBD().Sample.Time
	if _, err = c.srsSession(t.Context(), "OBD-AUS", snapshot.SnapshotID); err == nil {
		t.Fatal("reused confirmation")
	}
	waitFor(t, resumed)
	after, err := c.runSRSSession(t.Context(), "OBD-AUS", srsRequest{label: "Trial B"})
	if err != nil || after.SnapshotID != "" || after.LogFile == "" || after.LogFile != clear.LogFile || clear.ClearRaw != "81F058541D\r>" {
		t.Fatal(after, clear, err)
	}
	verifySRSJournal(t, c.options.DataDir, timeline, snapshot, clear, after)
	waitFor(t, resumed)
	before = c.OBD().Sample.Time
	available, err := c.runSRSSession(t.Context(), "OBD-AUS", srsRequest{availability: true})
	if err != nil || available.SnapshotID != "" || available.LogFile != clear.LogFile || len(available.Reads) != 1 || available.Reads[0].Request != "2100" {
		t.Fatal(available, err)
	}
	waitFor(t, resumed)
	c.Stop()
	waitFor(t, func() bool {
		state := c.State()
		return state.Status == "stopped" && state.History[len(state.History)-1].EngineOnly
	})
	if state := c.State(); !state.Recording || state.Timeline.ID != timeline {
		t.Fatal("disconnecting the gas ECU stopped the OBD capture")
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
	if c.State().Recording {
		t.Fatal("recording did not stop when the last source disconnected")
	}
	path, err := c.Export("jsonl")
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	replay := testController(t)
	defer replay.Close()
	if err := replay.Load(file); err != nil {
		t.Fatal(err)
	}
	if state := replay.State(); !state.History[0].EngineOnly || state.Count != c.State().RecordingCount {
		t.Fatal("replay lost OBD samples", state.Count)
	}
	if _, err := replay.Export("csv"); err != nil {
		t.Fatal(err)
	}
	if err := c.Connect("serial", "test-port"); err != nil {
		t.Fatal(err)
	}
	gas := stopInitialRecording(t, c)
	if err := c.ConnectOBD("OBD-AUS"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		s := c.State()
		return s.Recording && s.RecordingCount > 0 && s.History[len(s.History)-1].Engine != nil
	})
	if state := c.State(); state.Session != gas.Session || state.Timeline.ID == gas.Timeline.ID {
		t.Fatal("OBD did not restart recording on the existing gas ECU connection")
	}
	c.DisconnectOBD()
	waitFor(t, func() bool { return c.OBD().Status == "disconnected" })
	if !c.State().Recording {
		t.Fatal("disconnecting OBD stopped the gas ECU capture")
	}
	c.close(true)
	if err := c.ConnectOBD("OBD-AUS"); err == nil {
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
	engine := &obd.Sample{Time: s.Time.Add(-time.Second), STFT1: &trim1, STFT2: &trim2, RPM: &rpm, Status: [2]byte{2, 2}, ACCompressor: &obd.SwitchReading{Time: s.Time.Add(-time.Second), On: false}, LTFT1: &obd.Reading{Time: s.Time.Add(-time.Second), Value: 12.5}, Coolant: &obd.Reading{Time: s.Time.Add(-2 * time.Second), Value: 85}, VehicleSpeed: &obd.Reading{Time: s.Time.Add(-3 * time.Second), Value: 0}}
	c.state.Source = "serial"
	c.obdState = OBDState{Status: "connected", Sample: engine}
	if err := c.beginRecordingLocked(s.Time); err != nil {
		t.Fatal(err)
	}
	if err := c.captureSample(s, false); err != nil {
		t.Fatal(err)
	}
	if err := c.finishRecordingLocked(); err != nil {
		t.Fatal(err)
	}
	recorded, err := os.ReadFile(c.file)
	if err != nil {
		t.Fatal(err)
	}
	var saved telemetry.Snapshot
	if err := json.Unmarshal(recorded, &saved); err != nil {
		t.Fatal(err)
	}
	replay, err := recompute(saved)
	if err != nil {
		t.Fatal(err)
	}
	if got := view(replay).Engine; got == nil || got.Time != engine.Time || got.STFT1 == nil || *got.STFT1 != trim1 {
		t.Fatal("OBD reading lost in replay", got)
	}
	if got := view(replay).Engine.VehicleSpeed; got == nil || got.Value != 0 || !got.Time.Equal(engine.VehicleSpeed.Time) {
		t.Fatal("vehicle speed lost in replay", got)
	}
	var output bytes.Buffer
	if err := exportCSV(&output, bytes.NewReader(recorded)); err != nil {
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
	if columns["vehicle_speed_kmh"] != "0" || columns["vehicle_speed_time"] != engine.VehicleSpeed.Time.Format(time.RFC3339Nano) {
		t.Fatal("vehicle speed lost in CSV", columns)
	}
	if columns["ltft_bank1_pct"] != "12.5" || columns["coolant_c"] != "85" {
		t.Fatal("diagnostic CSV values lost", columns)
	}
	if columns["stft_bank1_pct"] != "-10.9375" || columns["stft_bank2_pct"] != "0" || columns["fuel_system1_status_hex"] != "02" || columns["obd_time"] != engine.Time.Format(time.RFC3339Nano) {
		t.Fatal(columns)
	}
	for _, status := range []string{"connected", "disconnected"} {
		c.obdState.Status = status
		s.Time = s.Time.Add(6 * time.Second)
		if err := c.captureSample(s, false); err != nil {
			t.Fatal(err)
		}
		history := c.State().History
		if history[len(history)-1].Engine != nil {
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
