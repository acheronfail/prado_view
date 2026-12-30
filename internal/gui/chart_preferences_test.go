package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChartPreferencesSurviveServerRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "PradoView", "chart-preferences.json")
	newServer := func() *http.ServeMux {
		mux := http.NewServeMux()
		chartPreferenceRoutes(mux, func() (string, error) { return path, nil })
		return mux
	}
	read := func(mux *http.ServeMux) chartPreferences {
		t.Helper()
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest("GET", "/api/chart-preferences", nil))
		if response.Code != 200 {
			t.Fatalf("read: %d %s", response.Code, response.Body.String())
		}
		var result chartPreferences
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	mux := newServer()
	if got := read(mux); got.AllCollapsed || len(got.Charts) != 0 {
		t.Fatalf("defaults: %+v", got)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest("POST", "/api/chart-preferences", strings.NewReader(`{"allCollapsed":false,"charts":{"gas:Petrol":true,"obd:Short-term fuel trim":false}}`)))
	if response.Code != 204 {
		t.Fatalf("save: %d %s", response.Code, response.Body.String())
	}
	if got := read(newServer()); got.AllCollapsed || !got.Charts["gas:Petrol"] || got.Charts["obd:Short-term fuel trim"] || len(got.Charts) != 2 {
		t.Fatalf("reopened: %+v", got)
	}
	for _, body := range []string{`{"charts":{"gas:Petrol":"closed"}}`, `{"charts":null}`, `{"charts":{},"path":"elsewhere"}`} {
		response = httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest("POST", "/api/chart-preferences", strings.NewReader(body)))
		if response.Code != 400 {
			t.Fatalf("invalid preferences accepted: %s", body)
		}
	}
	if got := read(newServer()); !got.Charts["gas:Petrol"] {
		t.Fatal("invalid save replaced preferences")
	}
}

func TestUserDataDir(t *testing.T) {
	root := t.TempDir()
	current, legacy := filepath.Join(root, "PradoView"), filepath.Join(root, "GasScope")
	check := func(want string) {
		t.Helper()
		if got := UserDataDir(root); got != want {
			t.Fatalf("got %s, want %s", got, want)
		}
	}
	check(current)
	if err := os.Mkdir(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	check(legacy)
	if err := os.Mkdir(current, 0700); err != nil {
		t.Fatal(err)
	}
	check(current)
}
