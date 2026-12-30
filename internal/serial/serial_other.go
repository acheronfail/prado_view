//go:build !darwin || !cgo

package serial

import (
	"errors"
	"fmt"
	goserial "go.bug.st/serial"
	"io"
	"os"
	"sync"
	"time"
)

func Open(path string, baud int, timeout time.Duration) (io.ReadWriteCloser, error) {
	if timeout < time.Millisecond || timeout > time.Minute {
		return nil, fmt.Errorf("timeout must be between 1ms and 1m")
	}
	switch baud {
	case 1200, 2400, 4800, 9600, 19200, 38400, 57600, 115200:
	default:
		return nil, fmt.Errorf("unsupported baud %d", baud)
	}
	restore, err := preparePortRestore(path)
	if err != nil {
		return nil, fmt.Errorf("save serial port settings: %w", err)
	}
	p, err := goserial.Open(path, &goserial.Mode{BaudRate: baud, DataBits: 8, Parity: goserial.NoParity, StopBits: goserial.OneStopBit})
	if err != nil {
		return nil, errors.Join(fmt.Errorf("open serial port: %w", err), restore())
	}
	port := &deadlinePort{Port: p, restore: restore}
	if err := p.SetReadTimeout(timeout); err != nil {
		return nil, errors.Join(err, port.Close())
	}
	return port, nil
}

// The cross-platform driver represents a read timeout as (0,nil). io.ReadFull
// would retry that forever; normalize it to the same deadline error as macOS.
type deadlinePort struct {
	goserial.Port
	restore   func() error
	closeOnce sync.Once
	closeErr  error
}

func (p *deadlinePort) Close() error {
	p.closeOnce.Do(func() {
		var restoreErr error
		if p.restore != nil {
			restoreErr = p.restore()
		}
		p.closeErr = errors.Join(restoreErr, p.Port.Close())
	})
	return p.closeErr
}

func (p *deadlinePort) Read(b []byte) (int, error) {
	n, err := p.Port.Read(b)
	if n == 0 && len(b) > 0 && err == nil {
		err = os.ErrDeadlineExceeded
	}
	return n, err
}
