package gui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppearanceOnFirstPaint(t *testing.T) {
	path := filepath.Join(t.TempDir(), "appearance.json")
	request := func(method, target, body string) *httptest.ResponseRecorder {
		t.Helper()
		// Recreate the handler for every request to simulate app restarts.
		mux := http.NewServeMux()
		appearanceRoutes(mux, path)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, target, strings.NewReader(body)))
		return rec
	}
	check := func(mode, scheme string) {
		t.Helper()
		res := request("GET", "/", "")
		if res.Code != 200 || !strings.Contains(res.Body.String(), `data-appearance="`+mode+`"`) || !strings.Contains(res.Body.String(), `name="color-scheme" content="`+scheme+`"`) {
			t.Fatal(res.Code, res.Body.String())
		}
	}
	check("system", "light dark")
	for _, mode := range []string{"dark", "light", "system"} {
		if res := request("POST", "/api/appearance", `"`+mode+`"`); res.Code != 202 {
			t.Fatal(res.Code, res.Body.String())
		}
		for _, body := range []string{`"auto"`, `"dark" "light"`, `null`, `{}`} {
			if res := request("POST", "/api/appearance", body); res.Code != 400 {
				t.Fatal(body, res.Code)
			}
		}
		if mode == "system" {
			check(mode, "light dark")
		} else {
			check(mode, mode)
		}
	}
	if err := os.WriteFile(path, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	check("system", "light dark")
}
