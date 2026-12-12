package device

import (
	"gvisor.dev/gvisor/pkg/tcpip/stack"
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

// ErrorHandlerSetter is implemented by devices that can report the termination
// of their read loop. It is optional: callers should use a type assertion
// instead of relying on it being present.
type ErrorHandlerSetter interface {
	// SetErrorHandler registers fn, which is called once when the read loop
	// terminates, whatever the reason; fn receives the termination error. It
	// runs on the reading goroutine and must not block. A nil fn disables the
	// callback.
	SetErrorHandler(fn func(error))
}
