//go:build darwin && cgo

// Package obdble connects to the OBD-AUS BLE serial service.
package obdble

/*
#cgo LDFLAGS: -framework Foundation -framework CoreBluetooth
#include <stdlib.h>
char *obd_ble_devices(void *handle);
void *obd_ble_start(const char *name);
int obd_ble_ready(void *handle);
int obd_ble_read(void *handle, void *buffer, int length);
int obd_ble_write(void *handle, const void *buffer, int length);
void obd_ble_error(void *handle, char *buffer, int length);
void obd_ble_close(void *handle);
*/
import "C"

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"sync"
	"time"
	"unsafe"
)

type Port struct {
	mu      sync.Mutex
	handle  unsafe.Pointer
	timeout time.Duration
}

func Open(ctx context.Context, name string, timeout time.Duration) (io.ReadWriteCloser, error) {
	if name == "" || timeout <= 0 {
		return nil, fmt.Errorf("BLE device name and positive timeout are required")
	}
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	p := &Port{handle: C.obd_ble_start(cname), timeout: timeout}
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		state := C.obd_ble_ready(p.handle)
		if state == 1 {
			return p, nil
		}
		if state < 0 {
			err := p.failure()
			p.Close()
			return nil, err
		}
		select {
		case <-ctx.Done():
			p.Close()
			return nil, ctx.Err()
		case <-deadline.C:
			p.Close()
			return nil, fmt.Errorf("connecting to BLE device %q: %w", name, os.ErrDeadlineExceeded)
		case <-ticker.C:
		}
	}
}

func (p *Port) failure() error {
	var buffer [512]C.char
	C.obd_ble_error(p.handle, &buffer[0], C.int(len(buffer)))
	return fmt.Errorf("OBD Bluetooth: %s", C.GoString(&buffer[0]))
}

func (p *Port) Read(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	deadline := time.Now().Add(p.timeout)
	for {
		p.mu.Lock()
		if p.handle == nil {
			p.mu.Unlock()
			return 0, os.ErrClosed
		}
		n := int(C.obd_ble_read(p.handle, unsafe.Pointer(&b[0]), C.int(len(b))))
		var err error
		if n < 0 {
			err = p.failure()
		}
		p.mu.Unlock()
		if err != nil {
			return 0, err
		}
		if n > 0 {
			return n, nil
		}
		if time.Now().After(deadline) {
			return 0, os.ErrDeadlineExceeded
		}
	}
}

func (p *Port) Write(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.handle == nil {
		return 0, os.ErrClosed
	}
	n := int(C.obd_ble_write(p.handle, unsafe.Pointer(&b[0]), C.int(len(b))))
	if n < 0 {
		return 0, p.failure()
	}
	return n, nil
}

func (p *Port) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.handle != nil {
		C.obd_ble_close(p.handle)
		p.handle = nil
	}
	return nil
}

// Scan lists nearby peripherals advertising the supported FFF0 serial service.
// It does not connect to them or send vehicle commands.
func Scan(ctx context.Context, duration time.Duration) ([]Device, error) {
	if duration <= 0 || duration > 15*time.Second {
		return nil, fmt.Errorf("BLE scan duration must be between 0 and 15 seconds")
	}
	p := &Port{handle: C.obd_ble_start(nil)}
	defer p.Close()
	timer := time.NewTimer(duration)
	defer timer.Stop()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		state := C.obd_ble_ready(p.handle)
		if state < 0 {
			return nil, p.failure()
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-timer.C:
			if state != 1 {
				return nil, fmt.Errorf("Bluetooth did not become ready for scanning")
			}
			data := C.obd_ble_devices(p.handle)
			defer C.free(unsafe.Pointer(data))
			devices := []Device{}
			if err := json.Unmarshal([]byte(C.GoString(data)), &devices); err != nil {
				return nil, err
			}
			sort.Slice(devices, func(i, j int) bool {
				if devices[i].Name != devices[j].Name {
					return devices[i].Name < devices[j].Name
				}
				return devices[i].ID < devices[j].ID
			})
			return devices, nil
		case <-ticker.C:
		}
	}
}
