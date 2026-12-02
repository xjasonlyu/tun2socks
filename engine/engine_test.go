package engine

import (
	"errors"
	"testing"
	"time"

	"github.com/xjasonlyu/tun2socks/v2/core/device"
)

// fakeDevice records the handler the engine registers on the device.
type fakeDevice struct {
	device.Device
	fire func(error)
}

func (f *fakeDevice) SetErrorHandler(fn func(error)) { f.fire = fn }

func TestWatchDeviceErrors(t *testing.T) {
	delivered := make(chan error, 4)
	SetDeviceErrorHandler(func(err error) { delivered <- err })

	_stopping.Store(false)
	_generation.Store(1)
	t.Cleanup(func() {
		SetDeviceErrorHandler(nil)
		_stopping.Store(false)
		_generation.Store(0)
	})

	dev := &fakeDevice{}
	watchDeviceErrors("fake0", dev, _deviceErrorHandler)
	if dev.fire == nil {
		t.Fatal("engine did not register a device error handler")
	}

	dev.fire(errors.New("boom"))
	select {
	case <-delivered:
	case <-time.After(5 * time.Second):
		t.Fatal("handler not called for the current Start")
	}

	// A device from a previous Start must not reach the handler.
	_generation.Store(2)
	dev.fire(errors.New("stale"))
	select {
	case <-delivered:
		t.Fatal("handler called for a device of a previous Start")
	default:
	}

	// Errors caused by Stop are not reported at all.
	_generation.Store(1)
	_stopping.Store(true)
	dev.fire(errors.New("during stop"))
	select {
	case <-delivered:
		t.Fatal("handler called while stopping")
	default:
	}
}
