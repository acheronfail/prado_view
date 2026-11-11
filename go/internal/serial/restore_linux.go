package serial

import (
	"errors"

	"golang.org/x/sys/unix"
)

// The cross-platform driver changes termios but does not restore it on close.
// Retain a descriptor before it configures or exclusively locks the device so
// cleanup can restore the original settings while the driver's lock is held.
func preparePortRestore(path string) (func() error, error) {
	fd, err := unix.Open(path, unix.O_RDWR|unix.O_NOCTTY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	original, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	if err != nil {
		return nil, errors.Join(err, unix.Close(fd))
	}
	return func() error {
		return errors.Join(unix.IoctlSetTermios(fd, unix.TCSETS, original), unix.Close(fd))
	}, nil
}
