package obdble

import (
	"context"
	"errors"
	"fmt"
	"io"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/go-ole/go-ole"
	"github.com/saltosystems/winrt-go"
	winble "github.com/saltosystems/winrt-go/windows/devices/bluetooth"
	"github.com/saltosystems/winrt-go/windows/devices/bluetooth/advertisement"
	"github.com/saltosystems/winrt-go/windows/foundation"
	"golang.org/x/sys/windows"
	"tinygo.org/x/bluetooth"
)

var windowsBluetooth sync.Mutex
var roUninitialize = windows.NewLazySystemDLL("combase.dll").NewProc("RoUninitialize")

// Every WinRT call, including cleanup, stays in a multithreaded COM apartment
// on one dedicated OS thread. In particular, this must not initialize COM on
// the desktop's webview/UI thread, which uses a different apartment model.
func bluetoothThread(run func() error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	err := ole.RoInitialize(1)
	var oleErr *ole.OleError
	if err != nil && !(errors.As(err, &oleErr) && oleErr.Code() == 1) {
		return fmt.Errorf("initializing Windows Bluetooth: %w", err)
	}
	defer roUninitialize.Call()
	return run()
}

func Scan(ctx context.Context, duration time.Duration) ([]Device, error) {
	if duration <= 0 || duration > 15*time.Second {
		return nil, fmt.Errorf("BLE scan duration must be between 0 and 15 seconds")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !windowsBluetooth.TryLock() {
		return nil, fmt.Errorf("OBD Bluetooth is busy; disconnect before scanning")
	}
	type result struct {
		devices []Device
		err     error
	}
	done := make(chan result, 1)
	go func() {
		var devices []Device
		err := bluetoothThread(func() error { var err error; devices, err = scanWindows(ctx, duration); return err })
		windowsBluetooth.Unlock()
		done <- result{devices, err}
	}()
	select {
	case r := <-done:
		return r.devices, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func Open(ctx context.Context, name string, timeout time.Duration) (io.ReadWriteCloser, error) {
	if name == "" || timeout <= 0 {
		return nil, fmt.Errorf("BLE device name or address and positive timeout are required")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !windowsBluetooth.TryLock() {
		return nil, fmt.Errorf("OBD Bluetooth is busy; wait for the previous connection or scan to finish")
	}
	p := newNotificationPort(timeout)
	setup, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	ready := make(chan error, 1)
	stop := context.AfterFunc(ctx, func() { p.fail(ctx.Err()) })
	go func() {
		defer windowsBluetooth.Unlock()
		defer stop()
		defer cancel()
		err := bluetoothThread(func() error {
			adapter := &bluetooth.Adapter{}
			adapter.SetConnectionStateHandler(func(_ bluetooth.Device, state bluetooth.ConnectionState) {
				if !state.Connected {
					p.fail(fmt.Errorf("OBD Bluetooth disconnected: %w", io.EOF))
				}
			})
			address, err := windowsAddress(setup, name)
			if err != nil {
				return err
			}
			if err := setup.Err(); err != nil {
				return err
			}
			device, err := adapter.Connect(address, bluetooth.ConnectionParams{ConnectionTimeout: bluetooth.NewDuration(min(timeout, 40*time.Second))})
			if err != nil {
				return fmt.Errorf("connecting to OBD Bluetooth: %w", err)
			}
			defer device.Disconnect()
			if err := setup.Err(); err != nil {
				return err
			}
			if err := p.failure(); err != nil {
				return err
			}
			services, err := device.DiscoverServices([]bluetooth.UUID{bluetooth.New16BitUUID(0xfff0)})
			if err != nil {
				return fmt.Errorf("discovering OBD serial service FFF0: %w", err)
			}
			chars, err := services[0].DiscoverCharacteristics([]bluetooth.UUID{bluetooth.New16BitUUID(0xfff1), bluetooth.New16BitUUID(0xfff2)})
			if err != nil {
				return fmt.Errorf("discovering OBD serial characteristics: %w", err)
			}
			if err := chars[0].EnableNotifications(p.receive); err != nil {
				return fmt.Errorf("subscribing to OBD replies: %w", err)
			}
			defer chars[0].EnableNotifications(nil)
			if err := setup.Err(); err != nil {
				return err
			}
			if err := p.failure(); err != nil {
				return err
			}
			ready <- nil
			p.serve(func(data []byte) (int, error) {
				// Twenty bytes fits the minimum BLE ATT payload. Commands are
				// normally shorter, but keep arbitrary io.Writer calls valid.
				total := 0
				for len(data) > 0 {
					if err := p.failure(); err != nil {
						return total, err
					}
					chunk := data[:min(20, len(data))]
					n, err := chars[1].Write(chunk)
					total += n
					if err != nil {
						return total, err
					}
					if n != len(chunk) {
						return total, io.ErrShortWrite
					}
					data = data[n:]
				}
				return total, nil
			})
			return nil
		})
		if err != nil {
			p.fail(err)
			select {
			case ready <- err:
			default:
			}
		}
	}()
	select {
	case err := <-ready:
		if err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			p.fail(err)
			return nil, err
		}
		if err := p.failure(); err != nil {
			return nil, err
		}
		return p, nil
	case <-setup.Done():
		p.fail(setup.Err())
		return nil, fmt.Errorf("connecting to BLE device %q: %w", name, setup.Err())
	case <-p.done:
		return nil, p.failure()
	}
}

func windowsAddress(ctx context.Context, name string) (bluetooth.Address, error) {
	if mac, err := bluetooth.ParseMAC(name); err == nil {
		return bluetooth.Address{MACAddress: bluetooth.MACAddress{MAC: mac}}, nil
	}
	devices, err := scanWindows(ctx, 5*time.Second)
	if err != nil {
		return bluetooth.Address{}, err
	}
	var matches []Device
	for _, device := range devices {
		if strings.EqualFold(device.Name, name) {
			matches = append(matches, device)
		}
	}
	if len(matches) == 0 {
		return bluetooth.Address{}, fmt.Errorf("OBD Bluetooth device %q not found; check its power and close other connected apps", name)
	}
	if len(matches) > 1 {
		return bluetooth.Address{}, fmt.Errorf("multiple Bluetooth devices named %q; select an address from the scan", name)
	}
	mac, err := bluetooth.ParseMAC(matches[0].ID)
	return bluetooth.Address{MACAddress: bluetooth.MACAddress{MAC: mac}}, err
}

// Use an owned WinRT watcher so cancellation can stop even a completely quiet
// scan, with all watcher calls on the same thread and no StopScan/start race.
func scanWindows(ctx context.Context, duration time.Duration) ([]Device, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	watcher, err := advertisement.NewBluetoothLEAdvertisementWatcher()
	if err != nil {
		return nil, fmt.Errorf("starting Bluetooth discovery: %w", err)
	}
	defer watcher.Release()
	if err := watcher.SetScanningMode(advertisement.BluetoothLEScanningModeActive); err != nil {
		return nil, err
	}
	type observation struct {
		device    Device
		supported bool
	}
	var mu sync.Mutex
	seen := map[uint64]observation{}
	receivedGUID := winrt.ParameterizedInstanceGUID(foundation.GUIDTypedEventHandler, advertisement.SignatureBluetoothLEAdvertisementWatcher, advertisement.SignatureBluetoothLEAdvertisementReceivedEventArgs)
	received := foundation.NewTypedEventHandler(ole.NewGUID(receivedGUID), func(_ *foundation.TypedEventHandler, _, arg unsafe.Pointer) {
		args := (*advertisement.BluetoothLEAdvertisementReceivedEventArgs)(arg)
		address, err := args.GetBluetoothAddress()
		if err != nil {
			return
		}
		ad, err := args.GetAdvertisement()
		if err != nil {
			return
		}
		defer ad.Release()
		name, _ := ad.GetLocalName()
		rssi, _ := args.GetRawSignalStrengthInDBm()
		supported := advertisesSerial(ad)
		mu.Lock()
		defer mu.Unlock()
		previous := seen[address]
		if len(seen) >= 256 && previous.device.ID == "" {
			return
		}
		previous.device.ID = windowsDeviceID(address)
		if name != "" {
			previous.device.Name = name
		}
		previous.device.RSSI = int(rssi)
		previous.supported = previous.supported || supported
		seen[address] = previous
	})
	defer received.Release()
	receivedToken, err := watcher.AddReceived(received)
	if err != nil {
		return nil, err
	}
	defer watcher.RemoveReceived(receivedToken)
	stopped := make(chan error, 1)
	stoppedGUID := winrt.ParameterizedInstanceGUID(foundation.GUIDTypedEventHandler, advertisement.SignatureBluetoothLEAdvertisementWatcher, advertisement.SignatureBluetoothLEAdvertisementWatcherStoppedEventArgs)
	stoppedHandler := foundation.NewTypedEventHandler(ole.NewGUID(stoppedGUID), func(_ *foundation.TypedEventHandler, _, arg unsafe.Pointer) {
		args := (*advertisement.BluetoothLEAdvertisementWatcherStoppedEventArgs)(arg)
		code, err := args.GetError()
		if err == nil && code != winble.BluetoothErrorSuccess {
			err = fmt.Errorf("Bluetooth discovery stopped (code %d); check Bluetooth power and permission", code)
		}
		select {
		case stopped <- err:
		default:
		}
	})
	defer stoppedHandler.Release()
	stoppedToken, err := watcher.AddStopped(stoppedHandler)
	if err != nil {
		return nil, err
	}
	defer watcher.RemoveStopped(stoppedToken)
	if err := watcher.Start(); err != nil {
		return nil, err
	}
	defer watcher.Stop()
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case err := <-stopped:
		if err == nil {
			err = fmt.Errorf("Bluetooth discovery stopped before completion")
		}
		return nil, err
	case <-timer.C:
	}
	mu.Lock()
	defer mu.Unlock()
	devices := []Device{}
	for _, entry := range seen {
		if entry.supported {
			device := entry.device
			if device.Name == "" {
				device.Name = "OBD BLE adapter"
			}
			devices = append(devices, device)
		}
	}
	sort.Slice(devices, func(i, j int) bool {
		if devices[i].Name != devices[j].Name {
			return devices[i].Name < devices[j].Name
		}
		return devices[i].ID < devices[j].ID
	})
	return devices, nil
}

func windowsDeviceID(address uint64) string {
	return fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X", byte(address>>40), byte(address>>32), byte(address>>24), byte(address>>16), byte(address>>8), byte(address))
}

func advertisesSerial(ad *advertisement.BluetoothLEAdvertisement) bool {
	vector, err := ad.GetServiceUuids()
	if err != nil || vector == nil {
		return false
	}
	defer vector.Release()
	size, err := vector.GetSize()
	if err != nil {
		return false
	}
	for i := uint32(0); i < size; i++ {
		// IVector<GUID>.GetAt writes a full 16-byte GUID, not a pointer.
		var guid syscall.GUID
		hr, _, _ := syscall.SyscallN(vector.VTable().GetAt, uintptr(unsafe.Pointer(vector)), uintptr(i), uintptr(unsafe.Pointer(&guid)))
		if hr == 0 && bluetooth.GUIDToUUID(guid) == bluetooth.New16BitUUID(0xfff0) {
			return true
		}
	}
	return false
}
