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
