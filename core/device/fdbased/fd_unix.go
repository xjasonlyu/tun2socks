//go:build unix

package fdbased

import (
	"fmt"
	"os"
	"strconv"

	"go.uber.org/atomic"
	"golang.org/x/sys/unix"
	"gvisor.dev/gvisor/pkg/tcpip"
	"gvisor.dev/gvisor/pkg/tcpip/stack"

	"github.com/xjasonlyu/tun2socks/v2/core/device"
)

const defaultMTU = 1500

type FD struct {
	stack.LinkEndpoint

	fd     int
	file   *os.File // non-nil on darwin/bsd (iobased path); nil on linux
	mtu    uint32
	closed bool

	// handler is used by the Linux termination callback; on darwin/bsd the
	// wrapped iobased endpoint owns it.
	handler atomic.Pointer[func(error)]
}

func Open(name string, mtu uint32, offset int) (device.Device, error) {
	fd, err := strconv.Atoi(name)
	if err != nil {
		return nil, fmt.Errorf("cannot open fd: %s", name)
	}
	if mtu == 0 {
		mtu = defaultMTU
	}
	return open(fd, mtu, offset)
}

func (f *FD) Type() string {
	return Driver
}

func (f *FD) Name() string {
	return strconv.Itoa(f.fd)
}

// SetErrorHandler implements device.ErrorHandlerSetter. On darwin/bsd the
// wrapped iobased endpoint reports the error, so the handler is forwarded
// there; otherwise the fdbased termination callback uses it.
func (f *FD) SetErrorHandler(fn func(error)) {
	if h, ok := f.LinkEndpoint.(device.ErrorHandlerSetter); ok {
		h.SetErrorHandler(fn)
		return
	}
	if fn == nil {
		f.handler.Store(nil)
		return
	}
	f.handler.Store(&fn)
}

// reportClosed implements fdbased.Options.ClosedFunc. A nil error means the
// loop stopped without an error. %s is deliberate: tcpip.Error is a
// fmt.Stringer, not a Go error, so it cannot be wrapped.
func (f *FD) reportClosed(e tcpip.Error) {
	if e == nil {
		return
	}
	if fn := f.handler.Load(); fn != nil {
		(*fn)(fmt.Errorf("read: %s", e))
	}
}

func (f *FD) Close() {
	if !f.closed {
		defer f.LinkEndpoint.Close()
		// On darwin/bsd the iobased endpoint wraps the fd in an *os.File
		// and parks a goroutine in os.File.Read (runtime netpoller).
		// Closing via os.File.Close() triggers runtime_pollUnblock and
		// wakes that goroutine so dispatchLoop can exit and the link
		// endpoint's Wait() can return. A bare unix.Close(fd) does NOT
		// notify the netpoller, leaving the goroutine blocked forever.
		if f.file != nil {
			_ = f.file.Close()
		} else {
			_ = unix.Close(f.fd)
		}
		f.closed = true
	}
}

var (
	_ device.Device             = (*FD)(nil)
	_ device.ErrorHandlerSetter = (*FD)(nil)
)
