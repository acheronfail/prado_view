package gui

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/acheronfail/prado_view/internal/acquisition"
	"github.com/acheronfail/prado_view/internal/config"
	"github.com/acheronfail/prado_view/internal/obd"
	"github.com/acheronfail/prado_view/internal/obdble"
	"github.com/acheronfail/prado_view/internal/serial"
	"github.com/acheronfail/prado_view/internal/telemetry"
)

const maxHistory = 9000

type Channel struct {
	ID     string   `json:"id"`
	Group  int      `json:"group"`
	Name   string   `json:"name"`
	Petrol *float64 `json:"petrol"`
	Gas    *float64 `json:"gas"`
}
type Sample struct {
	EngineOnly     bool        `json:"engine_only,omitempty"`
	Engine         *obd.Sample `json:"engine,omitempty"`
	Level          *byte       `json:"level,omitempty"`
	LevelCapture   bool        `json:"level_capture"`
	PetrolMS       *float64    `json:"petrol_ms,omitempty"`
	Time           time.Time   `json:"time"`
	RPM            uint16      `json:"rpm"`
	Mode           string      `json:"mode"`
	Pressure       float64     `json:"pressure"`
	LowGasPressure *float64    `json:"low_gas_pressure,omitempty"`
	MAP            float64     `json:"map"`
	Channels       []Channel   `json:"channels"`
	Reducer        *float64    `json:"reducer,omitempty"`
	GasTemp        *float64    `json:"gas_temp,omitempty"`
	Battery        *float64    `json:"battery,omitempty"`
	Diagnosis      *CheckData  `json:"diagnosis,omitempty"`
}

type CheckData struct {
	EmergencyStartsUsed *byte             `json:"emergency_starts_used,omitempty"`
	Time                time.Time         `json:"time"`
	Faults              []telemetry.Fault `json:"faults"`
	GasOverrideMask     *uint16           `json:"gas_override_mask,omitempty"`
	GasFaultMask        *byte             `json:"gas_fault_mask,omitempty"`
	PetrolFaultMask     *byte             `json:"petrol_fault_mask,omitempty"`
	GasMinutes          *uint32           `json:"gas_minutes,omitempty"`
	PetrolMinutes       *uint32           `json:"petrol_minutes,omitempty"`
}

func view(s telemetry.Snapshot) Sample {
	if s.EngineOnly {
		return Sample{EngineOnly: true, Engine: s.Engine, Time: s.Time, Mode: "unknown", Channels: []Channel{}}
	}
	v := Sample{Engine: s.Engine, Time: s.Time, RPM: s.Main.RPM, Mode: s.Main.FuelMode, Pressure: s.Main.GasPressureBar, MAP: s.Main.ManifoldPressureBar, Battery: s.Main.BatteryV}
	if s.Context != nil {
		v.LowGasPressure = s.Context.LowGasPressureBar()
	}
	for _, packet := range s.Packets {
		if packet.Record == 1 {
			raw, e := hex.DecodeString(packet.Hex)
			if e == nil && len(raw) >= 20 {
				level := s.Main.LevelRaw
				v.Level = &level
				v.LevelCapture = s.Main.RPM > 0 && s.Main.StatusRaw&16 == 0
			}
			break
		}
	}

	if s.Timebase > 0 && s.Main.PetrolMS > 0 && s.Main.PetrolMS < telemetry.Timing(0xffff, s.Timebase) {
		value := s.Main.PetrolMS
		v.PetrolMS = &value
	}
	if s.Diagnosis != nil {
		v.Diagnosis = &CheckData{Time: s.Diagnosis.Time, Faults: s.Diagnosis.Faults, GasOverrideMask: s.Diagnosis.GasOverrideMask, GasFaultMask: s.Diagnosis.GasFaultMask, PetrolFaultMask: s.Diagnosis.PetrolFaultMask, GasMinutes: s.Diagnosis.GasMinutes, PetrolMinutes: s.Diagnosis.PetrolMinutes, EmergencyStartsUsed: s.Diagnosis.EmergencyStartsUsed}
	}
	if !s.Main.ReducerTemperatureExtrapolated {
		v.Reducer = s.Main.ReducerTemperatureC
	}
	if !s.Main.GasTemperatureExtrapolated {
		v.GasTemp = s.Main.GasTemperatureC
	}
	if s.Main.FuelMode == "inactive" {
		v.Battery = nil
		v.Reducer = nil
		v.GasTemp = nil
	}
	for i, id := range telemetry.Channels {
		ch := Channel{ID: id, Group: telemetry.DisplayGroups[i], Name: telemetry.DisplayChannels[i]}
		for _, c := range s.Petrol {
			if c.Channel == id {
				ch.Petrol = c.Milliseconds
			}
		}
		for _, c := range s.Gas {
			if c.Channel == id {
				ch.Gas = c.Milliseconds
			}
		}
		v.Channels = append(v.Channels, ch)
	}
	return v
}

type State struct {
	CanResetEmergencyStarts bool                       `json:"can_reset_emergency_starts"`
	Calibration             *CalibrationState          `json:"calibration,omitempty"`
	ConfigurationProgress   *config.Progress           `json:"configuration_progress,omitempty"`
	Title                   string                     `json:"title,omitempty"`
	Simulated               bool                       `json:"simulated"`
	Recording               bool                       `json:"recording"`
	HasRecording            bool                       `json:"has_recording"`
	RecordingStarted        time.Time                  `json:"recording_started"`
	RecordingCount          int                        `json:"recording_count"`
	Status                  string                     `json:"status"`
	Source                  string                     `json:"source"`
	Device                  string                     `json:"device,omitempty"`
	Error                   string                     `json:"error,omitempty"`
	Count                   int                        `json:"count"`
	Started                 time.Time                  `json:"started"`
	Session                 string                     `json:"session"`
	History                 []Sample                   `json:"history,omitempty"`
	Timeline                *recordingRange            `json:"timeline,omitempty"`
	Injector                telemetry.InjectorStatus   `json:"injector"`
	CanClearFaults          bool                       `json:"can_clear_faults"`
	CanSaveConfiguration    bool                       `json:"can_save_configuration"`
	CanChangeFuel           bool                       `json:"can_change_fuel"`
	Actions                 []telemetry.InjectorAction `json:"actions,omitempty"`
	Markers                 []recordingMarker          `json:"markers,omitempty"`
}
type event struct {
	kind string
	data []byte
}
type reader interface {
	Next(context.Context) (telemetry.Snapshot, error)
	Close() error
}
type Options struct {
	Updates     *DesktopUpdates
	ScanOBD     func(context.Context, time.Duration) ([]obdble.Device, error)
	OpenOBD     func(context.Context, string) (io.ReadWriteCloser, error)
	DemoHistory time.Duration
	DataDir     string
	ExportDir   string
	Ports       func() ([]string, error)
	Open        func(string) (reader, error)
}
type Controller struct {
	obdScan            sync.Mutex
	obdState           OBDState
	obdCancel          context.CancelFunc
	obdDone            chan struct{}
	srsRequests        chan srsRequest
	diagnosticRequests chan diagnosticRequest
	srsComparisons     map[string]*srsComparison
	calibrationJob     *calibrationJob
	mu                 sync.Mutex
	state              State
	history            []Sample
	historyHead        int
	subscribers        map[chan event]bool
	cancel             context.CancelFunc
	done               chan struct{}
	commands           chan injectorRequest
	file               string
	recording          *recordingFile
	replay             *os.File
	closed             bool
	recordingIndex     recordingIndex
	options            Options
}

func New(options Options) (*Controller, error) {
	if options.DemoHistory < 0 || options.DemoHistory > 30*time.Minute {
		return nil, fmt.Errorf("demo history must be between 0 and 30m")
	}
	if options.Ports == nil {
		options.Ports = serial.Ports
	}
	if options.Open == nil {
		options.Open = func(path string) (reader, error) { return acquisition.Open(path) }
	}
	if options.DataDir == "" {
		return nil, fmt.Errorf("capture directory is required")
	}
	if options.ExportDir == "" {
		options.ExportDir = filepath.Join(options.DataDir, "exports")
	}
	if err := os.MkdirAll(filepath.Join(options.DataDir, "sessions"), 0700); err != nil {
		return nil, err
	}
	return &Controller{state: State{Status: "ready"}, subscribers: map[chan event]bool{}, options: options}, nil
}
func active(status string) bool {
	return status == "live" || status == "connecting" || status == "recording" || status == "stopping"
}
func (c *Controller) historyLocked() []Sample {
	if len(c.history) < maxHistory || c.historyHead == 0 {
		return append([]Sample(nil), c.history...)
	}
	r := make([]Sample, 0, len(c.history))
	r = append(r, c.history[c.historyHead:]...)
	return append(r, c.history[:c.historyHead]...)
}
func (c *Controller) snapshotLocked(history bool) State {
	s := c.state
	s.Actions = append([]telemetry.InjectorAction(nil), s.Actions...)
	s.Markers = append([]recordingMarker(nil), s.Markers...)
	if history {
		s.History = c.historyLocked()
	}
	return s
}
func (c *Controller) State() State { c.mu.Lock(); defer c.mu.Unlock(); return c.snapshotLocked(true) }
func (c *Controller) sendLocked(kind string, data any) {
	b, _ := json.Marshal(data)
	for ch := range c.subscribers {
		select {
		case ch <- event{kind, b}:
		default:
			close(ch)
			delete(c.subscribers, ch)
		}
	}
}
func (c *Controller) Subscribe() (State, chan event) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ch := make(chan event, 64)
	c.subscribers[ch] = true
	return c.snapshotLocked(true), ch
}
func (c *Controller) Unsubscribe(ch chan event) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.subscribers[ch] {
		delete(c.subscribers, ch)
		close(ch)
	}
}
func (c *Controller) addLocked(v Sample) {
	if len(c.history) < maxHistory {
		c.history = append(c.history, v)
	} else {
		c.history[c.historyHead] = v
		c.historyHead = (c.historyHead + 1) % maxHistory
	}
	c.state.Count++
}

// Start preserves the original API for connecting and recording.
func (c *Controller) Start(source, device string) error { return c.connect(source, device, true) }

func (c *Controller) Connect(source, device string) error {
	return c.connect(source, device, source == "serial")
}

func (c *Controller) connect(source, device string, record bool) error {
	if source != "demo" && source != "serial" {
		return fmt.Errorf("choose a vehicle or demonstration")
	}
	if source == "serial" {
		ports, err := c.options.Ports()
		if err != nil {
			return err
		}
		found := false
		for _, p := range ports {
			if p == device {
				found = true
			}
		}
		if !found {
			return fmt.Errorf("the selected adapter is no longer connected")
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return fmt.Errorf("Prado View is closing")
	}
	if active(c.state.Status) || c.obdState.Status == "srs" || c.obdState.Status == "module" || c.obdState.Status == "stopping" {
		return fmt.Errorf("disconnect the current session first")
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	c.done = make(chan struct{})
	c.commands = make(chan injectorRequest, 1)
	started := time.Now().UTC()
	var demoHistory time.Duration
	if source == "demo" && c.recording == nil {
		demoHistory = c.options.DemoHistory
		started = started.Add(-demoHistory)
	}
	next := State{Status: "connecting", Source: source, Simulated: source == "demo", Device: device, Started: started, Session: fmt.Sprintf("live-%d", time.Now().UnixNano())}
	if c.recording != nil {
		next.Started = c.state.Started
		next.Count = c.state.Count
		next.Recording = true
		next.HasRecording = true
		next.RecordingStarted = c.state.RecordingStarted
		next.RecordingCount = c.state.RecordingCount
		next.Timeline = c.state.Timeline
		next.Markers = c.state.Markers
	} else {
		c.resetRecordingLocked()
	}
	c.state = next
	c.sendLocked("state", c.snapshotLocked(true))
	go c.run(ctx, source, device, started, demoHistory, record, c.done, c.commands)
	return nil
}
func (c *Controller) run(ctx context.Context, source, device string, started time.Time, demoHistory time.Duration, record bool, done chan struct{}, commands chan injectorRequest) {
	var failure error
	defer func() {
		c.mu.Lock()
		c.cancel()
		c.cancel = nil
		c.state.Status = "stopped"
		if c.recording != nil && !c.obdLiveLocked() {
			failure = errors.Join(failure, c.finishRecordingLocked())
		}
		if failure != nil {
			c.state.Status = "error"
			c.state.Error = friendlyError(failure)
		}
		c.sendLocked("state", c.state)
		close(done)
		c.mu.Unlock()
	}()
	var r reader
	if source == "demo" {
		d := newDemo()
		d.started = started
		r = d
	} else {
		r, failure = c.options.Open(device)
	}
	if failure != nil {
		if ctx.Err() != nil {
			failure = nil
		}
		return
	}
	w := &liveWriter{c: c}
	enc := json.NewEncoder(w)
	defer func() { failure = errors.Join(failure, r.Close(), c.saveInjector(r, enc), w.Close()) }()
	c.mu.Lock()
	if ctx.Err() == nil && record && c.recording == nil {
		failure = c.beginRecordingLocked(started)
	}
	c.mu.Unlock()
	if failure != nil || ctx.Err() != nil {
		return
	}
	if err := c.saveInjector(r, enc); err != nil {
		failure = err
		return
	}
	if d, ok := r.(*demo); ok {
		for offset := time.Duration(0); offset < demoHistory; offset += 200 * time.Millisecond {
			if ctx.Err() != nil {
				return
			}
			s, err := d.at(ctx, started.Add(offset))
			if err != nil {
				failure = err
				return
			}
			if err := c.captureSample(s, false); err != nil {
				failure = err
				return
			}
		}
	}
	c.mu.Lock()
	if c.state.Status != "stopping" {
		c.state.Status = "live"
		if c.state.Recording {
			c.state.Status = "recording"
		}
		c.sendLocked("state", c.snapshotLocked(demoHistory > 0))
	}
	c.mu.Unlock()
	for ctx.Err() == nil {
		select {
		case q := <-commands:
			if failure = c.runCommand(ctx, q, r, w, enc); failure != nil {
				return
			}
		default:
		}
		s, err := r.Next(ctx)
		persistErr := c.saveInjector(r, enc)
		if persistErr != nil {
			failure = errors.Join(err, persistErr)
			return
		}
		if err != nil {
			if ctx.Err() == nil {
				failure = err
			}
			return
		}
		if err := c.captureSample(s, true); err != nil {
			failure = fmt.Errorf("save recording: %w", err)
			return
		}
		timer := time.NewTimer(200 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case q := <-commands:
			timer.Stop()
			if failure = c.runCommand(ctx, q, r, w, enc); failure != nil {
				return
			}
		case <-timer.C:
		}
	}
}
func friendlyError(err error) string {
	if errors.Is(err, acquisition.ErrFuelPulseUnverified) {
		return "Fuel-switch release could not be verified. Check the fuel selection in AEB before continuing."
	}
	if errors.Is(err, acquisition.ErrRestorationUnverified) {
		return "Injector restoration could not be verified. The selected channel may still be running on petrol. Check it in AEB before continuing."
	}
	s := err.Error()
	if strings.Contains(s, "deadline") || strings.Contains(s, "timeout") {
		return "No response from the ECU. Check its power and the cable, then try again."
	}
	if strings.Contains(s, "permission") || strings.Contains(s, "access is denied") {
		return "The serial adapter could not be opened. Close AEB or any other app using it, then try again."
	}
	if strings.Contains(s, "checksum") {
		return "The ECU sent invalid data. Check the cable and try again. Any saved recording has been kept."
	}
	if strings.Contains(s, "busy") {
		return "The adapter is in use. Close AEB or any other ECU app, then try again."
	}
	return "Connection stopped: " + s
}
func (c *Controller) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopLocked()
}
func (c *Controller) stopLocked() {
	if c.cancel != nil && c.state.Status != "stopping" {
		c.state.Status = "stopping"
		c.cancel()
		c.sendLocked("state", c.state)
	}
}
func (c *Controller) Close() {
	c.close(false)
}
func (c *Controller) close(shutdown bool) {
	c.mu.Lock()
	c.closed = c.closed || shutdown
	c.discardReplayLocked()
	c.disconnectLocked()
}

// Disconnect waits for both acquisition owners to finish recording and release
// their devices. Keep replay files and the last recording available for review.
func (c *Controller) Disconnect() error {
	c.mu.Lock()
	if c.state.ConfigurationProgress != nil || (c.state.Calibration != nil && c.state.Calibration.Active) {
		c.mu.Unlock()
		return fmt.Errorf("finish the current ECU operation before switching screens")
	}
	c.disconnectLocked()
	return nil
}

// Called with mu held. Release it before waiting for the owners' deferred cleanup.
func (c *Controller) disconnectLocked() {
	if c.obdCancel != nil {
		c.obdCancel()
	}
	c.stopLocked()
	done := c.done
	obdDone := c.obdDone
	c.mu.Unlock()
	if done != nil {
		<-done
	}
	if obdDone != nil {
		<-obdDone
	}
}

func (c *Controller) discardReplayLocked() {
	if c.replay != nil {
		c.replay.Close()
		os.Remove(c.replay.Name())
		c.replay = nil
	}
}

func recompute(s telemetry.Snapshot) (telemetry.Snapshot, error) {
	if s.EngineOnly {
		if s.Engine == nil || s.Engine.Time.IsZero() || !s.Time.Equal(s.Engine.Time) || len(s.Packets) != 0 || s.Simulated {
			return telemetry.Snapshot{}, fmt.Errorf("invalid OBD sample")
		}
		return telemetry.Snapshot{EngineOnly: true, Engine: s.Engine, Time: s.Time}, nil
	}
	v, err := telemetry.DecodePackets(s.Packets, s.Timebase, s.TimebaseSource)
	if err != nil {
		return v, err
	}
	if s.Context != nil {
		err = s.Context.Apply(&v.Main)
		v.Context = s.Context
	}
	if err == nil && s.Diagnosis != nil {
		v.Diagnosis, err = telemetry.DecodeDiagnosis(s.Diagnosis.Parameters)
	}
	v.Engine = s.Engine
	v.Simulated = s.Simulated || strings.Contains(s.TimebaseSource, "SIMULATED")
	return v, err
}

func (c *Controller) Load(input io.Reader) (err error) {
	return c.LoadNamed(input, "")
}
func (c *Controller) LoadNamed(input io.Reader, name string) (err error) {
	return c.loadRecording(context.Background(), input, name)
}
func (c *Controller) loadRecording(ctx context.Context, input io.Reader, name string) error {
	c.mu.Lock()
	closed := c.closed
	busy := active(c.state.Status) || c.obdCancel != nil
	session := c.state.Session
	c.mu.Unlock()
	if closed {
		return fmt.Errorf("Prado View is closing")
	}
	if busy {
		return fmt.Errorf("disconnect before opening a file")
	}
	// The file picker supplies a stream. Stage decoded records so replay can
	// seek and export the whole recording while retaining bounded chart history.
	f, err := os.CreateTemp("", "pradoview-replay-*.jsonl")
	if err != nil {
		return err
	}
	keep := false
	defer func() {
		if !keep {
			f.Close()
			os.Remove(f.Name())
		}
	}()
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 65536), 1024*1024)
	var history []Sample
	head, count := 0, 0
	var first, last time.Time
	simulated := false
	var actions []telemetry.InjectorAction
	var markers []recordingMarker
	archive := &recordingFile{File: f}
	enc := json.NewEncoder(archive)
	var index recordingIndex
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}
		var markerLine struct {
			Kind    string            `json:"kind"`
			Markers []recordingMarker `json:"markers"`
		}
		if e := json.Unmarshal(scanner.Bytes(), &markerLine); e == nil && markerLine.Kind == "markers" {
			markers = markerLine.Markers
			continue
		}
		action, e := telemetry.RecordingAction(scanner.Bytes())
		if e != nil {
			return e
		}
		if action != nil {
			if e = enc.Encode(action); e != nil {
				return e
			}
			actions = append(actions, *action)
			index.addAction(*action)
			if len(actions) > 256 {
				actions = actions[1:]
			}
			simulated = simulated || action.Simulated
			continue
		}
		var raw telemetry.Snapshot
		if err := json.Unmarshal(scanner.Bytes(), &raw); err != nil {
			return fmt.Errorf("this is not a Prado View JSONL recording (line %d)", count+1)
		}
		s, err := recompute(raw)
		if err != nil {
			return fmt.Errorf("recording line %d: %w", count+1, err)
		}
		if s.Time.IsZero() || (!last.IsZero() && !s.Time.After(last)) {
			return fmt.Errorf("recording timestamps must increase")
		}
		if count == 0 {
			first = s.Time
		}
		last = s.Time
		simulated = simulated || s.Simulated
		count++
		offset := archive.offset
		if err := enc.Encode(s); err != nil {
			return err
		}
		index.addSample(s.Time, offset, archive.offset)
		v := view(s)
		if len(history) < maxHistory {
			history = append(history, v)
		} else {
			history[head] = v
			head = (head + 1) % maxHistory
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if count == 0 && len(actions) == 0 {
		return fmt.Errorf("the recording is empty")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if c.closed {
		return fmt.Errorf("Prado View is closing")
	}
	if active(c.state.Status) || c.obdCancel != nil || c.state.Session != session {
		return fmt.Errorf("the session changed while opening the recording")
	}
	c.history = history
	c.historyHead = head
	c.discardReplayLocked()
	c.file = ""
	c.replay = f
	c.recordingIndex = index
	c.done = nil
	name = strings.ReplaceAll(strings.ReplaceAll(name, "\r", " "), "\n", " ")
	if runes := []rune(name); len(runes) > 200 {
		name = string(runes[:200])
	}
	c.state = State{Status: "replay", Source: "replay", Title: name, HasRecording: true, Actions: actions, Markers: markers, Simulated: simulated, Started: first, Session: filepath.Base(f.Name()), Count: count}
	if count > 0 {
		c.state.Timeline = &recordingRange{ID: c.state.Session, Start: first, End: last}
	}
	keep = true
	c.sendLocked("state", c.snapshotLocked(true))
	return nil
}

func (c *Controller) Export(format string) (string, error) {
	return c.export(format, "")
}

func recordingFilenameLabel(label string) string {
	label = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(`<>:"/\|?*`, r) {
			return ' '
		}
		return r
	}, label)
	label = strings.Trim(strings.Join(strings.Fields(label), "-"), ".-")
	// Leave room for the timestamp, extension and duplicate number even with four-byte runes.
	if runes := []rune(label); len(runes) > 48 {
		label = strings.TrimRight(string(runes[:48]), ".-")
	}
	return label
}

func (c *Controller) export(format, label string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Recording {
		return "", fmt.Errorf("stop recording before saving a copy")
	}
	if (c.state.Count == 0 && len(c.state.Actions) == 0) || (c.file == "" && c.replay == nil) {
		return "", fmt.Errorf("no recording to save")
	}
	in := c.replay
	if in == nil {
		f, err := os.Open(c.file)
		if err != nil {
			return "", err
		}
		defer f.Close()
		in = f
	}
	info, err := in.Stat()
	if err != nil {
		return "", err
	}
	if info.Size() == 0 {
		return "", fmt.Errorf("no recorded data to save")
	}
	if format != "jsonl" && format != "csv" {
		return "", fmt.Errorf("choose recording or CSV")
	}
	if err := os.MkdirAll(c.options.ExportDir, 0700); err != nil {
		return "", err
	}
	base := "PradoView-"
	if c.state.Simulated {
		base += "demo-"
	}
	base += time.Now().Format("2006-01-02_15-04-05")
	if label := recordingFilenameLabel(label); label != "" {
		base += "-" + label
	}
	var path string
	var out *os.File
	for n := 0; n < 1000; n++ {
		name := base
		if n > 0 {
			name += fmt.Sprintf("-%d", n+1)
		}
		path = filepath.Join(c.options.ExportDir, name+"."+format)
		out, err = os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if !os.IsExist(err) {
			break
		}
	}
	if err != nil {
		return "", err
	}
	complete := false
	defer func() {
		out.Close()
		if !complete {
			os.Remove(path)
		}
	}()
	recording := io.NewSectionReader(in, 0, info.Size())
	if format == "jsonl" {
		err = exportRecordingJSONL(out, recording, c.state.Markers)
	} else {
		err = exportCSV(out, recording)
	}
	if err != nil {
		return "", err
	}
	if err := out.Close(); err != nil {
		return "", err
	}
	complete = true
	return path, nil
}

func exportCSV(out io.Writer, in io.Reader) error {
	w := csv.NewWriter(out)
	header := []string{"time", "fuel_mode", "simulated", "rpm", "gas_pressure_bar"}
	for i := range telemetry.Channels {
		name := fmt.Sprintf("group%d_%s", telemetry.DisplayGroups[i], telemetry.DisplayChannels[i])
		header = append(header, "petrol_"+name+"_ms", "gas_"+name+"_ms")
	}
	header = append(header, "manifold_pressure_bar", "reducer_temperature_c", "gas_temperature_c", "battery_v", "obd_time", "obd_rpm", "stft_bank1_pct", "stft_bank2_pct", "fuel_system1_status_hex", "fuel_system2_status_hex", "obd_aux_time", "ltft_bank1_pct", "ltft_bank1_time", "ltft_bank2_pct", "ltft_bank2_time", "coolant_c", "coolant_time", "ac_compressor_on", "ac_compressor_time", "vehicle_speed_kmh", "vehicle_speed_time")
	if err := w.Write(header); err != nil {
		return err
	}
	scan := bufio.NewScanner(in)
	scan.Buffer(make([]byte, 65536), 1024*1024)
	for scan.Scan() {
		var tag struct {
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(scan.Bytes(), &tag); err != nil {
			return err
		}
		if tag.Kind == "markers" {
			continue
		}
		a, e := telemetry.RecordingAction(scan.Bytes())
		if e != nil {
			return e
		}
		if a != nil {
			continue
		}
		var s telemetry.Snapshot
		if err := json.Unmarshal(scan.Bytes(), &s); err != nil {
			return err
		}
		var err error
		s, err = recompute(s)
		if err != nil {
			return err
		}
		v := view(s)
		row := []string{v.Time.Format(time.RFC3339Nano), v.Mode, fmt.Sprint(s.Simulated), fmt.Sprint(v.RPM), fmt.Sprint(v.Pressure)}
		if s.EngineOnly {
			row[1], row[3], row[4] = "", "", ""
			row = append(row, make([]string, 2*len(telemetry.Channels))...)
		}
		for _, ch := range v.Channels {
			for _, n := range []*float64{ch.Petrol, ch.Gas} {
				if n == nil {
					row = append(row, "")
				} else {
					row = append(row, fmt.Sprint(*n))
				}
			}
		}
		var manifold *float64
		if !s.EngineOnly && v.Mode != "inactive" {
			manifold = &v.MAP
		}
		for _, n := range []*float64{manifold, v.Reducer, v.GasTemp, v.Battery} {
			if n == nil {
				row = append(row, "")
			} else {
				row = append(row, fmt.Sprint(*n))
			}
		}

		engine := v.Engine
		if engine != nil && !s.Time.Before(engine.Time) && s.Time.Sub(engine.Time) <= 5*time.Second {
			row = append(row, engine.Time.Format(time.RFC3339Nano))
			for _, n := range []*float64{engine.RPM, engine.STFT1, engine.STFT2} {
				if n == nil {
					row = append(row, "")
				} else {
					row = append(row, fmt.Sprint(*n))
				}
			}
			for _, status := range engine.Status {
				if status == 0 {
					row = append(row, "")
				} else {
					row = append(row, fmt.Sprintf("%02X", status))
				}
			}
			if engine.AuxTime.IsZero() {
				row = append(row, "")
			} else {
				row = append(row, engine.AuxTime.Format(time.RFC3339Nano))
			}
		} else {
			row = append(row, "", "", "", "", "", "", "")
		}
		appendReading := func(reading *obd.Reading, maxAge time.Duration) {
			if reading == nil || s.Time.Before(reading.Time) || s.Time.Sub(reading.Time) > maxAge {
				row = append(row, "", "")
			} else {
				row = append(row, fmt.Sprint(reading.Value), reading.Time.Format(time.RFC3339Nano))
			}
		}
		var compressor *obd.SwitchReading
		var vehicleSpeed *obd.Reading
		if engine != nil {
			appendReading(engine.LTFT1, 15*time.Second)
			appendReading(engine.LTFT2, 15*time.Second)
			appendReading(engine.Coolant, 30*time.Second)
			compressor = engine.ACCompressor
			vehicleSpeed = engine.VehicleSpeed
		} else {
			row = append(row, "", "", "", "", "", "")
		}
		if compressor == nil || s.Time.Before(compressor.Time) || s.Time.Sub(compressor.Time) > 5*time.Second {
			row = append(row, "", "")
		} else {
			row = append(row, strconv.FormatBool(compressor.On), compressor.Time.Format(time.RFC3339Nano))
		}
		appendReading(vehicleSpeed, 15*time.Second)
		if err := w.Write(row); err != nil {
			return err
		}
	}
	w.Flush()
	return errors.Join(scan.Err(), w.Error())
}
