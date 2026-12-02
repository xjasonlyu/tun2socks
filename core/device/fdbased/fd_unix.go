//go:build unix

package fdbased

import (
	"fmt"
	"os"
	"strconv"
	"sync/atomic"

	"golang.org/x/sys/unix"
	"gvisor.dev/gvisor/pkg/tcpip"
	"gvisor.dev/gvisor/pkg/tcpip/stack"

	"github.com/xjasonlyu/tun2socks/v2/core/device"
)

const defaultMTU = 1500

type FD struct {
	stack.LinkEndpoint

	// ErrorSource is only used on Linux. On darwin/bsd the wrapped iobased
	// endpoint owns this state: SetErrorHandler forwards to it, and MarkClosed
	// below is a no-op in practice.
	device.ErrorSource

	fd     int
	file   *os.File // non-nil on darwin/bsd (iobased path); nil on linux
	mtu    uint32
	closed atomic.Bool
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
// wrapped iobased endpoint reports the failure, so the handler is forwarded
// there; otherwise it is consumed by the fdbased termination callback.
func (f *FD) SetErrorHandler(fn func(error)) {
	if h, ok := f.LinkEndpoint.(device.ErrorHandlerSetter); ok {
		h.SetErrorHandler(fn)
		return
	}
	f.ErrorSource.SetErrorHandler(fn)
}

func (f *FD) Close() {
	if f.closed.Swap(true) {
		return
	}
	// From here on, read errors caused by our own close are not reported.
	f.MarkClosed()

	if f.file != nil {
		// On darwin/bsd the iobased endpoint wraps the fd in an *os.File
		// and parks a goroutine in os.File.Read (runtime netpoller).
		// Close the endpoint first so the read error caused by our own close
		// is suppressed, then close the file, which triggers
		// runtime_pollUnblock and wakes that goroutine so dispatchLoop can
		// exit and the link endpoint's Wait() can return. A bare unix.Close(fd)
		// does NOT notify the netpoller, leaving the goroutine blocked forever.
		f.LinkEndpoint.Close()
		_ = f.file.Close()
		return
	}

	_ = unix.Close(f.fd)
	f.LinkEndpoint.Close()
}

// reportClosed implements fdbased.Options.ClosedFunc. gvisor passes a non-nil
// error for every termination, including a graceful stop: TranslateErrno maps
// even errno 0 to ErrInvalidEndpointState. "We closed on purpose" is therefore
// decided by MarkClosed, and the nil check is only defensive.
func (f *FD) reportClosed(e tcpip.Error) {
	if e == nil {
		return
	}
	f.Report(fmt.Errorf("read: %s", e))
}

var (
	_ device.Device             = (*FD)(nil)
	_ device.ErrorHandlerSetter = (*FD)(nil)
)
