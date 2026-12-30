package gui

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func validAppearance(mode string) bool {
	return mode == "system" || mode == "dark" || mode == "light"
}

// Serve the stored choice with the first document. Desktop sessions use
// different loopback ports, so localStorage cannot carry it across launches.
func appearanceRoutes(mux *http.ServeMux, path string) {
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		page, err := assets.ReadFile("assets/index.html")
		if err != nil {
			fail(w, 500, err)
			return
		}
		html := string(page)
		var mode string
		if data, err := os.ReadFile(path); err == nil && json.Unmarshal(data, &mode) == nil && validAppearance(mode) && mode != "system" {
			html = strings.Replace(html, `data-appearance="system"`, `data-appearance="`+mode+`"`, 1)
			html = strings.Replace(html, `content="light dark"`, `content="`+mode+`"`, 1)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, html)
	})
	mux.HandleFunc("POST /api/appearance", func(w http.ResponseWriter, r *http.Request) {
		var mode string
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 128))
		if err != nil || json.Unmarshal(data, &mode) != nil || !validAppearance(mode) {
			fail(w, 400, fmt.Errorf("choose system, light or dark"))
			return
		}
		if err := writePreferences(path, mode); err != nil {
			fail(w, 500, err)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
}
