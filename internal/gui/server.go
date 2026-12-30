package gui

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/acheronfail/prado_view/internal/config"
)

//go:embed assets/* assets/assets/*
var assets embed.FS

type Server struct {
	URL        string
	http       *http.Server
	controller *Controller
	listener   net.Listener
}

func Listen(options Options) (*Server, error) {
	c, err := New(options)
	if err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	token := make([]byte, 24)
	if _, err := rand.Read(token); err != nil {
		ln.Close()
		return nil, err
	}
	prefix := "/" + hex.EncodeToString(token) + "/"
	s := &Server{URL: "http://" + ln.Addr().String() + prefix, controller: c, listener: ln}
	s.http = &http.Server{Handler: s.handler(prefix, ln.Addr().String()), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 90 * time.Second}
	go s.http.Serve(ln)
	return s, nil
}

// OpenRecording loads a local path supplied by the desktop or command line.
func (s *Server) OpenRecording(ctx context.Context, path string) (err error) {
	c := s.controller
	name := filepath.Base(path)
	defer func() {
		if err == nil || ctx.Err() != nil {
			return
		}
		err = fmt.Errorf("open recording %q: %w", name, err)
		c.mu.Lock()
		defer c.mu.Unlock()
		c.state.Error = err.Error()
		c.sendLocked("state", c.snapshotLocked(true))
	}()
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("choose a regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return c.loadRecording(ctx, f, name)
}

func (s *Server) Close() {
	s.controller.close(true)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	s.http.Shutdown(ctx)
	s.http.Close()
}

func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func (s *Server) handler(prefix, host string) http.Handler {
	mux := http.NewServeMux()
	c := s.controller
	updateRoutes(mux, c)
	calibrationRoutes(mux, c)
	obdRoutes(mux, c)
	chartPreferenceRoutes(mux, chartPreferencesPath)
	appearanceRoutes(mux, filepath.Join(c.options.DataDir, "appearance.json"))
	mux.HandleFunc("GET /api/ports", func(w http.ResponseWriter, r *http.Request) {
		p, err := c.options.Ports()
		if err != nil {
			fail(w, 500, err)
			return
		}
		if p == nil {
			p = []string{}
		}
		jsonOut(w, p)
	})
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) { jsonOut(w, c.State()) })
	mux.HandleFunc("POST /api/channel", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Session string `json:"session"`
			Channel string `json:"channel"`
			Petrol  *bool  `json:"petrol"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil || body.Channel == "" || body.Petrol == nil {
			fail(w, 400, fmt.Errorf("choose a channel and fuel"))
			return
		}
		if err := c.SetChannelPetrol(r.Context(), body.Session, body.Channel, *body.Petrol); err != nil {
			fail(w, 409, err)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("POST /api/bank", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Session string `json:"session"`
			Bank    int    `json:"bank"`
			Petrol  *bool  `json:"petrol"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil || (body.Bank != 1 && body.Bank != 2) || body.Petrol == nil {
			fail(w, 400, fmt.Errorf("choose a bank and fuel"))
			return
		}
		if err := c.SetBankPetrol(r.Context(), body.Session, body.Bank, *body.Petrol); err != nil {
			fail(w, 409, err)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("POST /api/fuel", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Session string `json:"session"`
			Fuel    string `json:"fuel"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil || (body.Fuel != "gas" && body.Fuel != "petrol") {
			fail(w, 400, fmt.Errorf("choose gas or petrol"))
			return
		}
		if err := c.SetFuel(r.Context(), body.Session, body.Fuel); err != nil {
			fail(w, 409, err)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("POST /api/injector/result", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Session string `json:"session"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
			fail(w, 400, fmt.Errorf("choose a recording"))
			return
		}
		state := c.State()
		if body.Session == "" || body.Session != state.Session {
			fail(w, 409, fmt.Errorf("recording changed"))
			return
		}
		result := InjectorCheckResult(state.History, state.Actions)
		result.Session = state.Session
		result.Simulated = state.Simulated
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/emergency-starts/reset", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Session  string `json:"session"`
			Expected *byte  `json:"expected"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil || body.Expected == nil {
			fail(w, 400, fmt.Errorf("choose a current used-start count"))
			return
		}
		if err := c.ResetEmergencyStarts(r.Context(), body.Session, *body.Expected); err != nil {
			fail(w, 409, err)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("POST /api/faults/clear", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Session string `json:"session"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
			fail(w, 400, fmt.Errorf("choose a live recording"))
			return
		}
		if err := c.ClearFaults(r.Context(), body.Session); err != nil {
			fail(w, 409, err)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("POST /api/injector", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Session   string `json:"session"`
			Channel   string `json:"channel"`
			Operation string `json:"operation"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil || (body.Operation != "start" && body.Operation != "restore") {
			fail(w, 400, fmt.Errorf("choose an injector action"))
			return
		}
		if err := c.InjectorCheck(r.Context(), body.Session, body.Channel, body.Operation == "restore"); err != nil {
			fail(w, 409, err)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("POST /api/compare", func(w http.ResponseWriter, r *http.Request) {
		state := c.State()
		result := CompareFuels(state.History)
		result.Session = state.Session
		result.Simulated = state.Simulated
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/connect", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Source string `json:"source"`
			Device string `json:"device"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
			fail(w, 400, fmt.Errorf("choose a source and adapter"))
			return
		}
		if err := c.Connect(body.Source, body.Device); err != nil {
			fail(w, 409, err)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("POST /api/recording", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Session   string `json:"session"`
			Recording *bool  `json:"recording"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil || body.Recording == nil {
			fail(w, 400, fmt.Errorf("choose a recording action"))
			return
		}
		if err := c.SetRecording(r.Context(), body.Session, *body.Recording); err != nil {
			fail(w, 409, err)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("POST /api/markers", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Session string `json:"session"`
			markerChange
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
			fail(w, 400, fmt.Errorf("choose a marker action"))
			return
		}
		markers, err := c.ChangeMarker(body.Session, body.markerChange)
		if err != nil {
			fail(w, 409, err)
			return
		}
		jsonOut(w, markers)
	})
	mux.HandleFunc("POST /api/start", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Source string `json:"source"`
			Device string `json:"device"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
			fail(w, 400, fmt.Errorf("choose a source and adapter"))
			return
		}
		if err := c.Start(body.Source, body.Device); err != nil {
			fail(w, 409, err)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("POST /api/disconnect", func(w http.ResponseWriter, r *http.Request) {
		if err := c.Disconnect(); err != nil {
			fail(w, 409, err)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("POST /api/stop", func(w http.ResponseWriter, r *http.Request) { c.Stop(); w.WriteHeader(http.StatusAccepted) })
	mux.HandleFunc("POST /api/open", func(w http.ResponseWriter, r *http.Request) {
		name, _ := url.PathUnescape(r.Header.Get("X-Recording-Name"))
		if err := c.loadRecording(r.Context(), r.Body, name); err != nil {
			fail(w, 400, err)
			return
		}
		jsonOut(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /api/recording/window", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		from, fromErr := strconv.ParseInt(query.Get("from"), 10, 64)
		to, toErr := strconv.ParseInt(query.Get("to"), 10, 64)
		if fromErr != nil || toErr != nil {
			fail(w, 400, fmt.Errorf("choose a recording time range"))
			return
		}
		window, err := c.recordingWindow(r.Context(), query.Get("id"), from, to)
		if err != nil {
			fail(w, 400, err)
			return
		}
		jsonOut(w, window)
	})
	mux.HandleFunc("POST /api/configuration/compare", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Heating    *config.HeatingEdit  `json:"heating_edit,omitempty"`
			Strategy   *config.StrategyEdit `json:"strategy_edit,omitempty"`
			LevelRange *config.LevelRange   `json:"level_range,omitempty"`
			Session    string               `json:"session"`
			Current    []byte               `json:"current"`
			Target     []byte               `json:"target"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil || len(body.Target) == 0 {
			fail(w, 400, fmt.Errorf("choose configurations to compare"))
			return
		}
		var result configurationComparison
		var err error
		if body.LevelRange != nil && body.Strategy != nil || body.Heating != nil && (body.LevelRange != nil || body.Strategy != nil) {
			fail(w, 400, fmt.Errorf("choose one configuration operation"))
			return
		}
		if body.Session != "" {
			if len(body.Current) != 0 {
				fail(w, 400, fmt.Errorf("choose either an ECU or a file to compare"))
				return
			}
			if body.Heating != nil {
				result, err = c.CompareHeating(r.Context(), body.Session, body.Target, *body.Heating)
			} else if body.Strategy != nil {
				result, err = c.CompareStrategy(r.Context(), body.Session, body.Target, *body.Strategy)
			} else if body.LevelRange != nil {
				result, err = c.CompareLevelRange(r.Context(), body.Session, body.Target, *body.LevelRange)
			} else {
				result, err = c.CompareConfiguration(r.Context(), body.Session, body.Target)
			}
		} else {
			if body.LevelRange != nil {
				fail(w, 400, fmt.Errorf("connect to the ECU to calibrate levels"))
				return
			}
			if body.Heating != nil {
				result, err = compareHeatingFiles(body.Current, body.Target, nil, *body.Heating)
			} else if body.Strategy != nil {
				result, err = compareStrategyFiles(body.Current, body.Target, nil, *body.Strategy)
			} else {
				result, err = compareConfigurationFiles(body.Current, body.Target)
			}
		}
		if err != nil {
			fail(w, 409, err)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/restore", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Heating    *config.HeatingEdit  `json:"heating_edit,omitempty"`
			Strategy   *config.StrategyEdit `json:"strategy_edit,omitempty"`
			LevelRange *config.LevelRange   `json:"level_range,omitempty"`
			Session    string               `json:"session"`
			Expected   []byte               `json:"expected"`
			Target     []byte               `json:"target"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil || len(body.Expected) == 0 || len(body.Target) == 0 {
			fail(w, 400, fmt.Errorf("compare the file with the ECU before loading"))
			return
		}
		var result changeoverApplied
		var err error
		if body.LevelRange != nil && body.Strategy != nil || body.Heating != nil && (body.LevelRange != nil || body.Strategy != nil) {
			fail(w, 400, fmt.Errorf("choose one configuration operation"))
			return
		}
		if body.Heating != nil {
			result, err = c.RestoreHeating(r.Context(), body.Session, body.Expected, body.Target, *body.Heating)
		} else if body.Strategy != nil {
			result, err = c.RestoreStrategy(r.Context(), body.Session, body.Expected, body.Target, *body.Strategy)
		} else if body.LevelRange != nil {
			result, err = c.RestoreLevelRange(r.Context(), body.Session, body.Expected, body.Target, *body.LevelRange)
		} else {
			result, err = c.RestoreConfiguration(r.Context(), body.Session, body.Expected, body.Target)
		}
		if err != nil {
			fail(w, 409, err)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/apply", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Session  string             `json:"session"`
			Expected *config.Changeover `json:"expected"`
			Desired  *config.Changeover `json:"desired"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil || body.Expected == nil || body.Desired == nil {
			fail(w, 400, fmt.Errorf("choose the changeover settings to apply"))
			return
		}
		if err := body.Desired.Validate(); err != nil {
			fail(w, 400, err)
			return
		}
		result, err := c.ApplyChangeover(r.Context(), body.Session, *body.Expected, *body.Desired)
		if err != nil {
			fail(w, 409, err)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/inspect", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Session string `json:"session"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
			fail(w, 400, fmt.Errorf("choose a live connection"))
			return
		}
		result, err := c.InspectConfiguration(r.Context(), body.Session)
		if err != nil {
			fail(w, 409, err)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/injector", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data []byte `json:"data"`
			Code *int   `json:"code"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if e := decoder.Decode(&body); e != nil || body.Code == nil {
			fail(w, 400, fmt.Errorf("choose a valid injector type"))
			return
		}
		data, e := config.EditInjectorPreset(body.Data, *body.Code)
		if e != nil {
			fail(w, 400, e)
			return
		}
		result, e := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if e != nil {
			fail(w, 400, e)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/corrections", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data            []byte `json:"data"`
			Kind            string `json:"kind"`
			TemperatureAxes []struct {
				Index   *int `json:"index"`
				Celsius *int `json:"celsius"`
			} `json:"temperature_axes"`
			Axes []struct {
				Index *int `json:"index"`
				Mbar  *int `json:"mbar"`
			} `json:"axes"`
			Edits []struct {
				Index *int     `json:"index"`
				Value *float64 `json:"value"`
			} `json:"edits"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if e := decoder.Decode(&body); e != nil {
			fail(w, 400, fmt.Errorf("choose valid correction changes"))
			return
		}
		edits := make([]config.CorrectionEdit, 0, len(body.Edits))
		for _, edit := range body.Edits {
			if edit.Index == nil || edit.Value == nil {
				fail(w, 400, fmt.Errorf("choose a correction point and value"))
				return
			}
			edits = append(edits, config.CorrectionEdit{Index: *edit.Index, Value: *edit.Value})
		}
		axes := make([]config.PressureAxisEdit, 0, len(body.Axes))
		for _, axis := range body.Axes {
			if axis.Index == nil || axis.Mbar == nil {
				fail(w, 400, fmt.Errorf("choose a pressure point and value"))
				return
			}
			axes = append(axes, config.PressureAxisEdit{Index: *axis.Index, Mbar: *axis.Mbar})
		}
		temperatureAxes := make([]config.TemperatureAxisEdit, 0, len(body.TemperatureAxes))
		for _, axis := range body.TemperatureAxes {
			if axis.Index == nil || axis.Celsius == nil {
				fail(w, 400, fmt.Errorf("choose a numeric temperature point and value"))
				return
			}
			temperatureAxes = append(temperatureAxes, config.TemperatureAxisEdit{Index: *axis.Index, Celsius: *axis.Celsius})
		}
		data, e := config.EditCorrectionTable(body.Data, body.Kind, edits, axes, temperatureAxes)
		if e != nil {
			fail(w, 400, e)
			return
		}
		result, e := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if e != nil {
			fail(w, 400, e)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/sensors", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte             `json:"data"`
			Desired *config.SensorEdit `json:"desired"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if e := decoder.Decode(&body); e != nil || body.Desired == nil {
			fail(w, 400, fmt.Errorf("choose valid sensor settings"))
			return
		}
		data, e := config.EditSensors(body.Data, *body.Desired)
		if e != nil {
			fail(w, 400, e)
			return
		}
		result, e := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if e != nil {
			fail(w, 400, e)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/changeover", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte                 `json:"data"`
			Desired *config.ChangeoverEdit `json:"desired"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if e := decoder.Decode(&body); e != nil || body.Desired == nil {
			fail(w, 400, fmt.Errorf("choose valid changeover settings"))
			return
		}
		data, e := config.EditChangeoverSetup(body.Data, *body.Desired)
		if e != nil {
			fail(w, 400, e)
			return
		}
		result, e := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if e != nil {
			fail(w, 400, e)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/temperature", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte                  `json:"data"`
			Desired *config.TemperatureEdit `json:"desired"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if e := decoder.Decode(&body); e != nil || body.Desired == nil {
			fail(w, 400, fmt.Errorf("choose valid temperature settings"))
			return
		}
		data, e := config.EditTemperatureSetup(body.Data, *body.Desired)
		if e != nil {
			fail(w, 400, e)
			return
		}
		result, e := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if e != nil {
			fail(w, 400, e)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/petrol-operation", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte                      `json:"data"`
			Desired *config.PetrolOperationEdit `json:"desired"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil || body.Desired == nil {
			fail(w, 400, fmt.Errorf("choose valid petrol operation settings"))
			return
		}
		data, err := config.EditPetrolOperation(body.Data, *body.Desired)
		if err != nil {
			fail(w, 400, err)
			return
		}
		result, err := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if err != nil {
			fail(w, 400, err)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/injector-heating", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte              `json:"data"`
			Edit    *config.HeatingEdit `json:"desired,omitempty"`
			Desired *bool               `json:"enabled"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil || (body.Desired == nil && body.Edit == nil) || (body.Desired != nil && body.Edit != nil) {
			fail(w, 400, fmt.Errorf("choose valid injector-heating state"))
			return
		}
		var data []byte
		var err error
		if body.Edit != nil {
			data, err = config.EditHeatingSettings(body.Data, *body.Edit)
		} else {
			data, err = config.EditInjectorHeating(body.Data, *body.Desired)
		}
		if err != nil {
			fail(w, 400, err)
			return
		}
		result, err := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if err != nil {
			fail(w, 400, err)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/level-capture", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Session    string             `json:"session"`
			Expected   []byte             `json:"expected"`
			References *config.LevelRange `json:"references"`
			Operation  string             `json:"operation"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20))
		dec.DisallowUnknownFields()
		if e := dec.Decode(&body); e != nil || body.References == nil || len(body.Expected) == 0 {
			fail(w, 400, fmt.Errorf("read the ECU before capturing a level"))
			return
		}
		result, e := c.CaptureLevelRange(r.Context(), body.Session, body.Expected, *body.References, body.Operation)
		if e != nil {
			fail(w, 409, e)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/strategy", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte               `json:"data"`
			Desired *config.StrategyEdit `json:"desired"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20))
		dec.DisallowUnknownFields()
		if e := dec.Decode(&body); e != nil {
			fail(w, 400, e)
			return
		}
		result, e := strategyDraft(body.Data, body.Desired)
		if e != nil {
			fail(w, 400, e)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/level-sensor", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte                  `json:"data"`
			Desired *config.LevelSensorEdit `json:"desired"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil || body.Desired == nil {
			fail(w, 400, fmt.Errorf("choose valid level-sensor settings"))
			return
		}
		data, err := config.EditLevelSensor(body.Data, *body.Desired)
		if err != nil {
			fail(w, 400, err)
			return
		}
		result, err := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if err != nil {
			fail(w, 400, err)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/engine-options", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte                    `json:"data"`
			Desired *config.EngineOptionsEdit `json:"desired"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil || body.Desired == nil {
			fail(w, 400, fmt.Errorf("choose valid engine-option settings"))
			return
		}
		data, err := config.EditEngineOptions(body.Data, *body.Desired)
		if err != nil {
			fail(w, 400, err)
			return
		}
		result, err := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if err != nil {
			fail(w, 400, err)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/valve-preactivation", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte `json:"data"`
			Desired *bool  `json:"desired"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil || body.Desired == nil {
			fail(w, 400, fmt.Errorf("choose valid valve-preactivation setting"))
			return
		}
		data, err := config.EditValvePreactivation(body.Data, *body.Desired)
		if err != nil {
			fail(w, 400, err)
			return
		}
		result, err := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if err != nil {
			fail(w, 400, err)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/extra-injections", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte                     `json:"data"`
			Desired *config.ExtraInjectionEdit `json:"desired"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil || body.Desired == nil {
			fail(w, 400, fmt.Errorf("choose valid extra-injection settings"))
			return
		}
		data, err := config.EditExtraInjectionSetup(body.Data, *body.Desired)
		if err != nil {
			fail(w, 400, err)
			return
		}
		result, err := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if err != nil {
			fail(w, 400, err)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/transients", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte                `json:"data"`
			Desired *config.TransientEdit `json:"desired"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if e := decoder.Decode(&body); e != nil || body.Desired == nil {
			fail(w, 400, fmt.Errorf("choose valid transient settings"))
			return
		}
		data, e := config.EditTransientSetup(body.Data, *body.Desired)
		if e != nil {
			fail(w, 400, e)
			return
		}
		result, e := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if e != nil {
			fail(w, 400, e)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/diagnostics", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte `json:"data"`
			Startup *bool  `json:"startup"`
			Enabled *bool  `json:"enabled"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if e := decoder.Decode(&body); e != nil || body.Startup == nil && body.Enabled == nil {
			fail(w, 400, fmt.Errorf("choose valid diagnostic settings"))
			return
		}
		data, e := config.EditDiagnosticSettings(body.Data, config.DiagnosticEdit{Startup: body.Startup, Enabled: body.Enabled})
		if e != nil {
			fail(w, 400, e)
			return
		}
		result, e := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if e != nil {
			fail(w, 400, e)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/pressure-sensor", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte                     `json:"data"`
			Desired *config.PressureSensorEdit `json:"desired,omitempty"`
			Code    *int                       `json:"code"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil || (body.Code == nil && body.Desired == nil) || (body.Code != nil && body.Desired != nil) {
			fail(w, 400, fmt.Errorf("choose a supported pressure sensor"))
			return
		}
		var data []byte
		var err error
		if body.Desired != nil {
			data, err = config.EditPressureSensorSettings(body.Data, *body.Desired)
		} else {
			data, err = config.EditPressureSensor(body.Data, *body.Code)
		}
		if err != nil {
			fail(w, 400, err)
			return
		}
		result, err := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if err != nil {
			fail(w, 400, err)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/pressure", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte `json:"data"`
			Low     *int   `json:"low_mbar"`
			Working *int   `json:"working_mbar"`
			MAP     *bool  `json:"map_present"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if e := decoder.Decode(&body); e != nil || body.Low == nil && body.Working == nil && body.MAP == nil {
			fail(w, 400, fmt.Errorf("choose valid pressure settings"))
			return
		}
		data, e := config.EditPressureSettings(body.Data, config.PressureEdit{Low: body.Low, Working: body.Working, MAP: body.MAP})
		if e != nil {
			fail(w, 400, e)
			return
		}
		result, e := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if e != nil {
			fail(w, 400, e)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/map-axes", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte                 `json:"data"`
			Desired *config.MapAxisChanges `json:"desired"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if e := decoder.Decode(&body); e != nil || body.Desired == nil {
			fail(w, 400, fmt.Errorf("choose map axes"))
			return
		}
		data, e := config.EditMapAxes(body.Data, *body.Desired)
		if e != nil {
			fail(w, 400, e)
			return
		}
		result, e := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if e != nil {
			fail(w, 400, e)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/correction-map", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte                     `json:"data"`
			Desired config.CorrectionMapValues `json:"desired"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if e := decoder.Decode(&body); e != nil {
			fail(w, 400, e)
			return
		}
		data, e := config.EditCorrectionMap(body.Data, body.Desired)
		if e != nil {
			fail(w, 400, e)
			return
		}
		result, e := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if e != nil {
			fail(w, 400, e)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/map-factor", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte `json:"data"`
			Desired *int   `json:"desired"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if e := decoder.Decode(&body); e != nil || body.Desired == nil {
			fail(w, 400, fmt.Errorf("choose map K"))
			return
		}
		data, e := config.EditMapFactor(body.Data, *body.Desired)
		if e != nil {
			fail(w, 400, e)
			return
		}
		result, e := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if e != nil {
			fail(w, 400, e)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/manual-corrections", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte                       `json:"data"`
			Desired *config.ManualCorrectionEdit `json:"desired"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if e := decoder.Decode(&body); e != nil || body.Desired == nil {
			fail(w, 400, fmt.Errorf("choose manual corrections"))
			return
		}
		data, e := config.EditManualCorrections(body.Data, *body.Desired)
		if e != nil {
			fail(w, 400, e)
			return
		}
		result, e := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if e != nil {
			fail(w, 400, e)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/calibration-settings", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte                             `json:"data"`
			Desired *config.CalibrationSettingsChanges `json:"desired"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if e := decoder.Decode(&body); e != nil || body.Desired == nil {
			fail(w, 400, fmt.Errorf("choose calibration settings"))
			return
		}
		data, e := config.EditCalibrationSettings(body.Data, *body.Desired)
		if e != nil {
			fail(w, 400, e)
			return
		}
		result, e := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if e != nil {
			fail(w, 400, e)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/injection-filter", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte                         `json:"data"`
			Desired *config.InjectionFilterChanges `json:"desired"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil || body.Desired == nil {
			fail(w, 400, fmt.Errorf("choose injection filter changes"))
			return
		}
		data, err := config.EditInjectionFilter(body.Data, *body.Desired)
		if err != nil {
			fail(w, 400, err)
			return
		}
		result, err := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if err != nil {
			fail(w, 400, err)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/bank-correction", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data  []byte `json:"data"`
			Level *int   `json:"level"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil || body.Level == nil {
			fail(w, 400, fmt.Errorf("choose a bank correction"))
			return
		}
		data, err := config.EditBankCorrection(body.Data, *body.Level)
		if err != nil {
			fail(w, 400, err)
			return
		}
		result, err := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if err != nil {
			fail(w, 400, err)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/engine", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data    []byte `json:"data"`
			Desired *struct {
				Cylinders *int    `json:"cylinders"`
				RPMInput  *string `json:"rpm_input"`
				Weak      *bool   `json:"weak"`
			} `json:"desired"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil || body.Desired == nil || body.Desired.Cylinders == nil || body.Desired.RPMInput == nil || body.Desired.Weak == nil {
			fail(w, 400, fmt.Errorf("choose valid engine settings"))
			return
		}
		data, err := config.EditEngineSetup(body.Data, config.EngineSetup{Cylinders: *body.Desired.Cylinders, RPMInput: *body.Desired.RPMInput, Weak: *body.Desired.Weak})
		if err != nil {
			fail(w, 400, err)
			return
		}
		result, err := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if err != nil {
			fail(w, 400, err)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/map", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data  []byte               `json:"data"`
			Cells []config.MapCellEdit `json:"cells"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil {
			fail(w, 400, fmt.Errorf("choose valid calibration map changes"))
			return
		}
		data, err := config.EditCalibrationMap(body.Data, body.Cells)
		if err != nil {
			fail(w, 400, err)
			return
		}
		result, err := projectConfiguration(data, "Edited configuration.ml8", "file", "", nil)
		if err != nil {
			fail(w, 400, err)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/open", func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			fail(w, 400, fmt.Errorf("choose a configuration smaller than 1 MB"))
			return
		}
		name, _ := url.PathUnescape(r.Header.Get("X-Configuration-Name"))
		result, err := projectConfiguration(data, filepath.Base(name), "file", "", nil)
		if err != nil {
			fail(w, 400, err)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("POST /api/configuration/copy", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Data []byte `json:"data"`
			Demo bool   `json:"demo"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&body); err != nil {
			fail(w, 400, fmt.Errorf("choose a configuration"))
			return
		}
		path, err := c.SaveConfigurationCopy(body.Data, body.Demo)
		if err != nil {
			fail(w, 400, err)
			return
		}
		jsonOut(w, map[string]string{"name": filepath.Base(path), "folder": c.options.ExportDir})
	})
	mux.HandleFunc("POST /api/configuration", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Session string `json:"session"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
			fail(w, 400, fmt.Errorf("choose a live recording"))
			return
		}
		path, err := c.SaveConfiguration(r.Context(), body.Session)
		if err != nil {
			fail(w, 409, err)
			return
		}
		jsonOut(w, map[string]string{"name": filepath.Base(path), "folder": c.options.ExportDir})
	})
	mux.HandleFunc("POST /api/export", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Format string `json:"format"`
			Label  string `json:"label"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
			fail(w, 400, err)
			return
		}
		path, err := c.export(body.Format, body.Label)
		if err != nil {
			fail(w, 409, err)
			return
		}
		jsonOut(w, map[string]string{"name": filepath.Base(path), "folder": c.options.ExportDir})
	})
	mux.HandleFunc("GET /api/events", func(w http.ResponseWriter, r *http.Request) {
		f, ok := w.(http.Flusher)
		if !ok {
			fail(w, 500, fmt.Errorf("streaming unavailable"))
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Accel-Buffering", "no")
		state, ch := c.Subscribe()
		defer c.Unsubscribe(ch)
		b, _ := json.Marshal(state)
		fmt.Fprintf(w, "event: state\ndata: %s\n\n", b)
		f.Flush()
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-r.Context().Done():
				return
			case e, ok := <-ch:
				if !ok {
					return
				}
				if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e.kind, e.data); err != nil {
					return
				}
				f.Flush()
			case <-ticker.C:
				if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
					return
				}
				f.Flush()
			}
		}
	})
	sub, _ := fs.Sub(assets, "assets")
	mux.Handle("GET /", http.FileServer(http.FS(sub)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host || !strings.HasPrefix(r.URL.Path, prefix) {
			http.NotFound(w, r)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+host {
			http.Error(w, "Origin rejected", http.StatusForbidden)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'self'")
		w.Header().Set("Cache-Control", "no-store")
		http.StripPrefix(strings.TrimSuffix(prefix, "/"), mux).ServeHTTP(w, r)
	})
}
