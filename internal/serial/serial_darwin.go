//go:build darwin && cgo

package serial

/*
#include <errno.h>
#include <fcntl.h>
#include <poll.h>
#include <stdlib.h>
#include <termios.h>
#include <sys/ioctl.h>
#include <unistd.h>

static int aeb_open(const char *path, int baud, struct termios *original) {
    int fd = open(path, O_RDWR | O_NOCTTY | O_NONBLOCK);
    if (fd < 0) return -1;
    if (ioctl(fd, TIOCEXCL) < 0 || tcgetattr(fd, original) < 0) goto fail;
    struct termios t = *original;
    cfmakeraw(&t);
    t.c_cflag &= ~(CSIZE | PARENB | CSTOPB | CRTSCTS);
    t.c_cflag |= CS8 | CLOCAL | CREAD;
    t.c_cc[VMIN] = 0;
    t.c_cc[VTIME] = 0;
    if (cfsetispeed(&t, baud) < 0 || cfsetospeed(&t, baud) < 0 ||
        tcsetattr(fd, TCSANOW, &t) < 0) goto fail;
    return fd;
fail:;
    int saved = errno;
    close(fd);
    errno = saved;
    return -1;
}

static int aeb_wait(int fd, int write_mode, int timeout) {
    struct pollfd p = {fd, write_mode ? POLLOUT : POLLIN, 0};
    int result;
    do { result = poll(&p, 1, timeout); } while (result < 0 && errno == EINTR);
    if (result <= 0) return result;
    if (p.revents & (POLLERR | POLLHUP | POLLNVAL)) { errno = EIO; return -1; }
    return 1;
}
*/
import "C"

import (
	"fmt"
	"os"
	"time"
	"unsafe"
)

type Port struct {
	fd       C.int
	original C.struct_termios
	timeout  C.int
}

func Open(path string, baud int, timeout time.Duration) (*Port, error) {
	if timeout < time.Millisecond || timeout > 60*time.Second {
		return nil, fmt.Errorf("timeout must be between 1ms and 1m")
	}
	switch baud {
	case 1200, 2400, 4800, 9600, 19200, 38400, 57600, 115200:
	default:
		return nil, fmt.Errorf("unsupported baud %d", baud)
	}
	p := &Port{timeout: C.int(timeout.Milliseconds())}
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	fd, err := C.aeb_open(cpath, C.int(baud), &p.original)
	if fd < 0 {
		return nil, fmt.Errorf("open serial port: %w", err)
	}
	p.fd = fd
	return p, nil
}

func (p *Port) transfer(b []byte, writing bool) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	mode := C.int(0)
	if writing {
		mode = 1
	}
	r, err := C.aeb_wait(p.fd, mode, p.timeout)
	if r == 0 {
		return 0, os.ErrDeadlineExceeded
	}
	if r < 0 {
		return 0, err
	}
	var n C.ssize_t
	if writing {
		n, err = C.write(p.fd, unsafe.Pointer(&b[0]), C.size_t(len(b)))
	} else {
		n, err = C.read(p.fd, unsafe.Pointer(&b[0]), C.size_t(len(b)))
	}
	if n < 0 {
		return 0, err
	}
	if n == 0 {
		return 0, fmt.Errorf("serial port returned no data")
	}
	return int(n), nil
}

func (p *Port) Read(b []byte) (int, error)  { return p.transfer(b, false) }
func (p *Port) Write(b []byte) (int, error) { return p.transfer(b, true) }
func (p *Port) Close() error {
	if p.fd < 0 {
		return nil
	}
	restored, restoreErr := C.tcsetattr(p.fd, C.TCSANOW, &p.original)
	closed, closeErr := C.close(p.fd)
	p.fd = -1
	if restored < 0 {
		return restoreErr
	}
	if closed < 0 {
		return closeErr
	}
	return nil
}
