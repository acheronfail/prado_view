package obdble

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// notificationPort turns BLE notifications into a byte stream. Native GATT
// operations run on their owning thread; callbacks only copy into this buffer.
type notificationPort struct {
	mu      sync.Mutex
	input   []byte
	err     error
	wake    chan struct{}
	done    chan struct{}
	writes  chan bleWrite
	timeout time.Duration
}

type bleWrite struct {
	data   []byte
	result chan writeResult
}
type writeResult struct {
	n   int
	err error
}

func newNotificationPort(timeout time.Duration) *notificationPort {
	return &notificationPort{wake: make(chan struct{}, 1), done: make(chan struct{}), writes: make(chan bleWrite), timeout: timeout}
}

func (p *notificationPort) receive(data []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.err != nil {
		return
	}
	// Losing even one packet corrupts the ELM prompt-delimited stream.
	if len(p.input)+len(data) > 64*1024 {
		p.failLocked(fmt.Errorf("OBD Bluetooth receive buffer overflow"))
		return
	}
	p.input = append(p.input, data...)
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

func (p *notificationPort) failLocked(err error) {
	if p.err == nil {
		p.err = err
		close(p.done)
	}
}
func (p *notificationPort) fail(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.failLocked(err)
}
func (p *notificationPort) failure() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.err
}
func (p *notificationPort) Close() error {
	p.fail(os.ErrClosed)
	return nil
}

func (p *notificationPort) Read(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	timer := time.NewTimer(p.timeout)
	defer timer.Stop()
	for {
		p.mu.Lock()
		if p.err != nil {
			err := p.err
			p.mu.Unlock()
			return 0, err
		}
		if len(p.input) > 0 {
			n := copy(b, p.input)
			p.input = p.input[n:]
			p.mu.Unlock()
			return n, nil
		}
		p.mu.Unlock()
		select {
		case <-p.done:
			return 0, p.failure()
		case <-p.wake:
		case <-timer.C:
			return 0, os.ErrDeadlineExceeded
		}
	}
}

func (p *notificationPort) Write(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	if err := p.failure(); err != nil {
		return 0, err
	}
	timer := time.NewTimer(p.timeout)
	defer timer.Stop()
	request := bleWrite{data: append([]byte(nil), b...), result: make(chan writeResult, 1)}
	select {
	case p.writes <- request:
	case <-p.done:
		return 0, p.failure()
	case <-timer.C:
		p.fail(os.ErrDeadlineExceeded)
		return 0, os.ErrDeadlineExceeded
	}
	select {
	case result := <-request.result:
		return result.n, result.err
	case <-p.done:
		return 0, p.failure()
	case <-timer.C:
		// The native write may still complete. Retire the connection so a later
		// command can never consume its reply as a different command's result.
		p.fail(os.ErrDeadlineExceeded)
		return 0, os.ErrDeadlineExceeded
	}
}

// serve runs on the Windows WinRT thread, serializing all native writes.
func (p *notificationPort) serve(write func([]byte) (int, error)) {
	for {
		select {
		case <-p.done:
			return
		case request := <-p.writes:
			if err := p.failure(); err != nil {
				request.result <- writeResult{err: err}
				return
			}
			n, err := write(request.data)
			if err == nil && n != len(request.data) {
				err = io.ErrShortWrite
			}
			request.result <- writeResult{n, err}
			if err != nil {
				p.fail(err)
				return
			}
		}
	}
}
