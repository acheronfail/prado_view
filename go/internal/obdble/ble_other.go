//go:build (!darwin && !windows) || (darwin && !cgo)

package obdble

import (
	"context"
	"fmt"
	"io"
	"time"
)

func Open(context.Context, string, time.Duration) (io.ReadWriteCloser, error) {
	return nil, fmt.Errorf("OBD BLE transport requires Windows or macOS with cgo; use --device for a serial adapter")
}

func Scan(context.Context, time.Duration) ([]Device, error) {
	return nil, fmt.Errorf("OBD Bluetooth discovery requires Windows or macOS with cgo")
}
