package engine

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/xjasonlyu/tun2socks/v2/core/device"
)

// fakeDevice records the handler the engine registers on the device.
type fakeDevice struct {
	device.Device
	fire func(error)
}

func (f *fakeDevice) SetErrorHandler(fn func(error)) { f.fire = fn }

// plainDevice does not implement device.ErrorHandlerSetter.
type plainDevice struct{ device.Device }

func TestSetDeviceErrorHandler(t *testing.T) {
	t.Cleanup(func() { SetDeviceErrorHandler(nil) })

	SetDeviceErrorHandler(func(error) {})
	require.NotNil(t, _deviceErrorHandler)

	SetDeviceErrorHandler(nil)
	require.Nil(t, _deviceErrorHandler)
}

func TestWatchDeviceErrors(t *testing.T) {
	_stopped.Store(false)
	t.Cleanup(func() { _stopped.Store(false) })

	delivered := make(chan error, 2)
	dev := &fakeDevice{}
	watchDeviceErrors("fake0", dev, func(err error) { delivered <- err })
	require.NotNil(t, dev.fire)

	dev.fire(errors.New("boom"))
	select {
	case <-delivered:
	case <-time.After(5 * time.Second):
		t.Fatal("handler not called for a running engine")
	}

	// Errors caused by Stop are not reported at all.
	_stopped.Store(true)
	dev.fire(errors.New("during stop"))
	select {
	case <-delivered:
		t.Fatal("handler called while stopped")
	default:
	}
}

func TestWatchDeviceErrorsWithoutHandler(t *testing.T) {
	_stopped.Store(false)
	t.Cleanup(func() { _stopped.Store(false) })

	dev := &fakeDevice{}
	watchDeviceErrors("fake0", dev, nil)
	require.NotNil(t, dev.fire)

	// Without a custom handler the error is only logged.
	require.NotPanics(t, func() { dev.fire(errors.New("boom")) })
}

func TestWatchDeviceErrorsSkipsUnsupportedDevice(t *testing.T) {
	require.NotPanics(t, func() { watchDeviceErrors("plain", plainDevice{}, nil) })
}
