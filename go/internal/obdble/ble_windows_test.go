package obdble

import (
	"context"
	"errors"
	"testing"
	"time"

	"tinygo.org/x/bluetooth"
)

func TestWindowsAddressRoundTrip(t *testing.T) {
	id := windowsDeviceID(0xaabbccddeeff)
	address, err := windowsAddress(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if address.String() != "AA:BB:CC:DD:EE:FF" {
		t.Fatal(address)
	}
	var decoded uint64
	for i, b := range address.MAC {
		decoded |= uint64(b) << (8 * i)
	}
	if decoded != 0xaabbccddeeff {
		t.Fatalf("Windows address byte order reversed: %x", decoded)
	}
	if bluetooth.New16BitUUID(0xfff0).String() != "0000fff0-0000-1000-8000-00805f9b34fb" {
		t.Fatal("invalid serial service UUID")
	}
}

func TestWindowsCanceledOperationsDoNotStartBluetooth(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Scan(ctx, time.Second); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := Open(ctx, "OBD-AUS", time.Second); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if !windowsBluetooth.TryLock() {
		t.Fatal("canceled operation retained Bluetooth lock")
	}
	windowsBluetooth.Unlock()
}
