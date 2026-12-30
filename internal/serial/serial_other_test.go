//go:build !darwin || !cgo

package serial

import (
	"errors"
	goserial "go.bug.st/serial"
	"os"
	"testing"
)

type timeoutDriver struct{ goserial.Port }

func (timeoutDriver) Read([]byte) (int, error) { return 0, nil }
func TestDriverTimeoutTerminatesProtocolReads(t *testing.T) {
	p := &deadlinePort{Port: timeoutDriver{}}
	if _, err := p.Read(make([]byte, 1)); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("timeout remained a silent short read: %v", err)
	}
	if _, err := p.Read(nil); err != nil {
		t.Fatal("empty read should remain valid")
	}
}

type closeDriver struct {
	goserial.Port
	close func() error
}

func (d closeDriver) Close() error { return d.close() }

func TestCloseRestoresSettingsAndClosesDriverOnce(t *testing.T) {
	restoreErr := errors.New("restore failed")
	closeErr := errors.New("close failed")
	restored, closed := 0, 0
	p := &deadlinePort{
		restore: func() error { restored++; return restoreErr },
		Port: closeDriver{close: func() error {
			if restored != 1 {
				t.Fatal("settings must be restored before releasing the driver's lock")
			}
			closed++
			return closeErr
		}},
	}
	for range 2 {
		if err := p.Close(); !errors.Is(err, restoreErr) || !errors.Is(err, closeErr) {
			t.Fatalf("cleanup errors lost: %v", err)
		}
	}
	if restored != 1 || closed != 1 {
		t.Fatalf("cleanup repeated: restore=%d close=%d", restored, closed)
	}
}
