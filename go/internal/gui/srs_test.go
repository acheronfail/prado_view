package gui

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type srsPort struct {
	io.Reader
	tx     bytes.Buffer
	closed bool
}

func (p *srsPort) Write(b []byte) (int, error) { return p.tx.Write(b) }
func (p *srsPort) Close() error                { p.closed = true; return nil }

func TestSRSRoute(t *testing.T) {
	c := testController(t)
	mux := http.NewServeMux()
	obdRoutes(mux, c)
	post := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("POST", "/api/obd/"+path, strings.NewReader(`{"device":"OBD-AUS"}`)))
		return w
	}
	p := &srsPort{Reader: strings.NewReader("ELM327 v1.5\r>" + strings.Repeat("OK\r>", 9) + "84F05861E100000E\r>84F05861E200000F\r>84F0585301915304\r>OK\r>")}
	c.options.OpenOBD = func(ctx context.Context, name string) (io.ReadWriteCloser, error) {
		if name != "OBD-AUS" || c.OBD().Status != "srs" {
			t.Fatal("missing reservation")
		}
		for _, other := range []string{"connect", "srs", "scan"} {
			if w := post(other); w.Code != 409 {
				t.Errorf("overlap %s got %d", other, w.Code)
			}
		}
		return p, nil
	}
	w := post("srs")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "B1153") {
		t.Fatal(w.Code, w.Body.String())
	}
	if !p.closed || c.OBD().Status != "disconnected" || c.recording != nil || c.obdCancel != nil {
		t.Fatal("left a live session")
	}
	if !strings.HasSuffix(p.tx.String(), "21E1\r21E2\r13\rATPC\r") {
		t.Fatal(p.tx.String())
	}
}

func TestSRSBusy(t *testing.T) {
	c := testController(t)
	c.mu.Lock()
	c.obdCancel = func() {}
	c.mu.Unlock()
	defer func() { c.obdCancel = nil }()
	c.options.OpenOBD = func(context.Context, string) (io.ReadWriteCloser, error) {
		t.Fatal("adapter already in use")
		return nil, nil
	}
	if _, err := c.ReadSRS(t.Context(), "OBD-AUS"); err == nil {
		t.Fatal("expected busy")
	}
}
