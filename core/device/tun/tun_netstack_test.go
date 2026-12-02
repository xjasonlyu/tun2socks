//go:build linux

package tun

import (
	"testing"

	"gvisor.dev/gvisor/pkg/tcpip"
)

func TestReportClosed(t *testing.T) {
	t.Run("nil error", func(t *testing.T) {
		dev := &TUN{}

		var got error
		dev.SetErrorHandler(func(err error) { got = err })

		// gvisor reports a graceful stop as a non-nil error too, so this only
		// guards against formatting a nil into a fake failure.
		dev.reportClosed(nil)
		if got != nil {
			t.Fatalf("reportClosed(nil) = %v, want no report", got)
		}
	})

	t.Run("failure", func(t *testing.T) {
		dev := &TUN{}

		var got error
		dev.SetErrorHandler(func(err error) { got = err })

		dev.reportClosed(&tcpip.ErrAborted{})
		if got == nil {
			t.Fatal("reportClosed() did not report the error")
		}
	})

	t.Run("closed", func(t *testing.T) {
		dev := &TUN{}

		var got error
		dev.SetErrorHandler(func(err error) { got = err })

		dev.MarkClosed()
		dev.reportClosed(&tcpip.ErrAborted{})
		if got != nil {
			t.Fatalf("reportClosed() after MarkClosed = %v, want no report", got)
		}
	})
}
