package gui

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

type chartPreferences struct {
	AllCollapsed bool            `json:"allCollapsed"`
	Charts       map[string]bool `json:"charts"`
}

func chartPreferencesPath() (string, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(UserDataDir(root), "chart-preferences.json"), nil
}

// These preferences belong to the desktop user, independent of the ephemeral
// HTTP port and recording session. The path is never supplied by the browser.
func chartPreferenceRoutes(mux *http.ServeMux, path func() (string, error)) {
	var mu sync.Mutex
	mux.HandleFunc("GET /api/chart-preferences", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		file, err := path()
		if err != nil {
			fail(w, 500, err)
			return
		}
		preferences := chartPreferences{Charts: map[string]bool{}}
		data, err := os.ReadFile(file)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			fail(w, 500, err)
			return
		}
		if err == nil {
			if err = json.Unmarshal(data, &preferences); err != nil {
				fail(w, 500, err)
				return
			}
		}
		if preferences.Charts == nil {
			preferences.Charts = map[string]bool{}
		}
		jsonOut(w, preferences)
	})
	mux.HandleFunc("POST /api/chart-preferences", func(w http.ResponseWriter, r *http.Request) {
		var preferences chartPreferences
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&preferences); err != nil || preferences.Charts == nil {
			fail(w, 400, fmt.Errorf("invalid chart preferences"))
			return
		}
		mu.Lock()
		defer mu.Unlock()
		file, err := path()
		if err == nil {
			err = writeChartPreferences(file, preferences)
		}
		if err != nil {
			fail(w, 500, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func writeChartPreferences(path string, preferences chartPreferences) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.Marshal(preferences)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".chart-preferences-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

// UserDataDir keeps existing GasScope recordings and preferences together.
func UserDataDir(root string) string {
	current := filepath.Join(root, "PradoView")
	legacy := filepath.Join(root, "GasScope")
	if _, err := os.Stat(current); os.IsNotExist(err) {
		if info, err := os.Stat(legacy); err == nil && info.IsDir() {
			return legacy
		}
	}
	return current
}
