package device

import (
	"sync"
	"sync/atomic"

	"gvisor.dev/gvisor/pkg/tcpip/stack"

	"github.com/xjasonlyu/tun2socks/v2/log"
)

// Device is the interface that implemented by network layer devices (e.g. tun),
// and easy to use as stack.LinkEndpoint.
type Device interface {
	stack.LinkEndpoint

	// Name returns the current name of the device.
	Name() string

	// Type returns the driver type of the device.
	Type() string
}

// ErrorHandlerSetter is implemented by devices that can report an I/O error
// that terminates their read loop. It is optional: use a type assertion
// instead of relying on it being present.
type ErrorHandlerSetter interface {
	// SetErrorHandler registers fn, which is called at most once when the read
	// loop terminates because of an I/O error. fn runs on the reading goroutine
	// and must not block. A nil fn disables the callback; the failure is still
	// logged.
	SetErrorHandler(fn func(error))
}

// ErrorSource reports a device's terminating I/O error to an optional handler,
// at most once, and stays silent for errors caused by closing the device.
// Devices that can report read loop failures embed it.
type ErrorSource struct {
	handler atomic.Pointer[func(error)]
	closed  atomic.Bool
	once    sync.Once
}

// SetErrorHandler implements ErrorHandlerSetter.
func (s *ErrorSource) SetErrorHandler(fn func(error)) {
	if fn == nil {
		s.handler.Store(nil)
		return
	}
	s.handler.Store(&fn)
}

// MarkClosed disables reporting. Devices must call it before closing their
// underlying I/O, so that the error caused by their own close is not reported
// as a device failure.
func (s *ErrorSource) MarkClosed() {
	s.closed.Store(true)
}

// Report reports err to the registered handler, or logs it when no handler is
// registered. It ignores a nil err, does nothing after MarkClosed, and reports
// at most once.
func (s *ErrorSource) Report(err error) {
	if err == nil || s.closed.Load() {
		return
	}
	s.once.Do(func() {
		if fn := s.handler.Load(); fn != nil {
			(*fn)(err)
			return
		}
		log.Errorf("[DEVICE] %v", err)
	})
}
