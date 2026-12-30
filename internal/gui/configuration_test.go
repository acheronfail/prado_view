package gui

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type configReader struct {
	*demo
	data    []byte
	err     error
	wait    bool
	entered chan struct{}
}

func (r *configReader) CanSaveConfiguration() bool { return true }
func (r *configReader) ExportConfiguration(ctx context.Context, name string) ([]byte, error) {
	if filepath.Ext(name) != ".ml8" {
		return nil, errors.New("wrong extension")
	}
	if r.entered != nil {
		close(r.entered)
	}
	if r.wait {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return r.data, r.err
}
func TestConfigurationSaveOwnerAndFailures(t *testing.T) {
	for _, kind := range []string{"success", "failure", "stop"} {
		t.Run(kind, func(t *testing.T) {
			c := testController(t)
			r := &configReader{demo: newDemo(), data: []byte("complete encoded config"), entered: make(chan struct{})}
			if kind == "failure" {
				r.err = errors.New("invalid reply")
			}
			r.wait = kind == "stop"
			c.options.Open = func(string) (reader, error) { return r, nil }
			if err := c.Start("serial", "test-port"); err != nil {
				t.Fatal(err)
			}
			state := waitRecording(t, c)
			if !state.CanSaveConfiguration {
				t.Fatal("missing save capability")
			}
			if _, err := c.SaveConfiguration(context.Background(), "stale"); err == nil {
				t.Fatal("stale accepted")
			}
			done := make(chan error, 1)
			go func() {
				req := httptest.NewRequest("POST", "http://127.0.0.1:1234/token/api/configuration", strings.NewReader(`{"session":"`+state.Session+`"}`))
				w := httptest.NewRecorder()
				(&Server{controller: c}).handler("/token/", "127.0.0.1:1234").ServeHTTP(w, req)
				want := 200
				if kind != "success" {
					want = 409
				}
				if w.Code != want {
					done <- errors.New(w.Body.String())
					return
				}
				done <- nil
			}()
			<-r.entered
			if kind == "stop" {
				c.Stop()
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			c.Close()
			files, _ := filepath.Glob(filepath.Join(c.options.ExportDir, "*.ml8"))
			if kind != "success" {
				if len(files) != 0 {
					t.Fatal("partial file saved")
				}
				return
			}
			if len(files) != 1 {
				t.Fatal(files)
			}
			data, err := os.ReadFile(files[0])
			if err != nil || !bytes.Equal(data, r.data) {
				t.Fatal(err)
			}
			info, _ := os.Stat(files[0])
			// Windows exposes the read-only attribute, not Unix permission bits.
			if runtime.GOOS != "windows" && info.Mode().Perm() != fs.FileMode(0600) {
				t.Fatal(info.Mode())
			}
		})
	}
}
