//go:build linux

package tun

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gvisor.dev/gvisor/pkg/tcpip"
)

func TestReportClosed(t *testing.T) {
	t.Run("nil error", func(t *testing.T) {
		dev := &TUN{}

		var got error
		dev.SetErrorHandler(func(err error) { got = err })

		// A nil error must not be formatted into a failure.
		dev.reportClosed(nil)
		require.NoError(t, got)
	})

	t.Run("failure", func(t *testing.T) {
		dev := &TUN{}

		var got error
		dev.SetErrorHandler(func(err error) { got = err })

		dev.reportClosed(&tcpip.ErrAborted{})
		require.Error(t, got)
		require.Contains(t, got.Error(), "read:")
	})

	t.Run("no handler", func(t *testing.T) {
		dev := &TUN{}
		require.NotPanics(t, func() { dev.reportClosed(&tcpip.ErrAborted{}) })
	})
}
