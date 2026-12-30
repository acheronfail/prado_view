package gui

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func calibrationRoutes(mux *http.ServeMux, c *Controller) {
	mux.HandleFunc("POST /api/calibration/start", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Session  string `json:"session"`
			Expected []byte `json:"expected"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil || len(body.Expected) == 0 {
			fail(w, 400, fmt.Errorf("read the ECU configuration before calibrating"))
			return
		}
		if err := c.StartCalibration(body.Session, body.Expected); err != nil {
			fail(w, 409, err)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		jsonOut(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/calibration/stop", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Session string `json:"session"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil {
			fail(w, 400, err)
			return
		}
		if err := c.StopCalibration(body.Session); err != nil {
			fail(w, 409, err)
			return
		}
		jsonOut(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /api/calibration/result", func(w http.ResponseWriter, r *http.Request) {
		result, err := c.CalibrationResult()
		if err != nil {
			fail(w, 409, err)
			return
		}
		jsonOut(w, result)
	})
	mux.HandleFunc("GET /api/calibration/files/{name}", func(w http.ResponseWriter, r *http.Request) {
		path, err := c.CalibrationFile(r.PathValue("name"))
		if err != nil {
			fail(w, 404, err)
			return
		}
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", r.PathValue("name")))
		http.ServeFile(w, r, path)
	})
}
