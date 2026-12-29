package engine

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/xjasonlyu/tun2socks/v2/core/device"
)

// fakeDevice records the handler the engine registers on the device.
type fakeDevice struct {
	device.Device
	fire    func(error)
	onClose func()
}

func (f *fakeDevice) SetErrorHandler(fn func(error)) { f.fire = fn }

func (f *fakeDevice) Close() {
	if f.onClose != nil {
		f.onClose()
	}
}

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

func TestStopRunsPostDownAfterClose(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "post-down")
	previousKey, previousDevice := _defaultKey, _defaultDevice
	t.Cleanup(func() {
		_defaultKey = previousKey
		_defaultDevice = previousDevice
	})

	closed := false
	_defaultKey = &Key{TUNPostDown: "touch " + marker}
	_defaultDevice = &fakeDevice{onClose: func() {
		closed = true
		_, err := os.Stat(marker)
		require.True(t, os.IsNotExist(err), "post-down ran before the device closed")
	}}

	require.NoError(t, Stop())
	require.True(t, closed)
	_, err := os.Stat(marker)
	require.NoError(t, err)
}

func TestStopLogsPostDownFailure(t *testing.T) {
	previousKey := _defaultKey
	t.Cleanup(func() { _defaultKey = previousKey })

	_defaultKey = &Key{TUNPostDown: "false"}
	_defaultDevice = nil

	require.NoError(t, Stop())
}
