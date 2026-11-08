//go:build !darwin || !cgo

package serial

import (
	"fmt"
	goserial "go.bug.st/serial"
	"io"
	"os"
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
	p, err := goserial.Open(path, &goserial.Mode{BaudRate: baud, DataBits: 8, Parity: goserial.NoParity, StopBits: goserial.OneStopBit})
	if err != nil {
		return nil, fmt.Errorf("open serial port: %w", err)
	}
	if err := p.SetReadTimeout(timeout); err != nil {
		p.Close()
		return nil, err
	}
	return &deadlinePort{Port: p}, nil
}

// The cross-platform driver represents a read timeout as (0,nil). io.ReadFull
// would retry that forever; normalize it to the same deadline error as macOS.
type deadlinePort struct{ goserial.Port }

func (p *deadlinePort) Read(b []byte) (int, error) {
	n, err := p.Port.Read(b)
	if n == 0 && len(b) > 0 && err == nil {
		err = os.ErrDeadlineExceeded
	}
	return n, err
}
