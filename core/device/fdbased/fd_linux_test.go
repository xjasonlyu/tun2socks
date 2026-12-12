//go:build linux

package fdbased

import (
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
	"gvisor.dev/gvisor/pkg/tcpip"
	"gvisor.dev/gvisor/pkg/tcpip/stack"

	"github.com/xjasonlyu/tun2socks/v2/core/device/iobased"
)

// discardDispatcher drops every inbound packet.
type discardDispatcher struct{}

func (discardDispatcher) DeliverNetworkPacket(tcpip.NetworkProtocolNumber, *stack.PacketBuffer) {}
func (discardDispatcher) DeliverLinkPacket(tcpip.NetworkProtocolNumber, *stack.PacketBuffer)    {}

// TestClosedFuncReportsFailure covers the Linux wiring end to end: gvisor's
// fdbased dispatch loop terminates on its own and the error reaches the
// registered handler.
//
// A pipe is used rather than a socketpair: closing the peer of an AF_UNIX
// datagram socket is not observable (reads keep returning EAGAIN), whereas
// closing a pipe's write end makes the read end report EOF, which gvisor turns
// into a non-nil error (it maps even errno 0). A removed TUN device fails the
// read outright, but both end the loop the same way.
func TestClosedFuncReportsFailure(t *testing.T) {
	var fds [2]int
	require.NoError(t, unix.Pipe2(fds[:], unix.O_CLOEXEC))

	dev, err := Open(strconv.Itoa(fds[0]), 1500, 0)
	if err != nil {
		_ = unix.Close(fds[0])
		_ = unix.Close(fds[1])
	}
	require.NoError(t, err)
	t.Cleanup(dev.Close)

	fd, ok := dev.(*FD)
	require.True(t, ok)

	got := make(chan error, 4)
	fd.SetErrorHandler(func(err error) {
		select {
		case got <- err:
		default:
		}
	})
	dev.Attach(discardDispatcher{})

	require.NoError(t, unix.Close(fds[1]))

	select {
	case err := <-got:
		require.Error(t, err)
		require.Contains(t, err.Error(), "read:")
	case <-time.After(5 * time.Second):
		t.Fatal("handler not called after the read loop terminated")
	}
}

// failingRW is a device whose reads always fail.
type failingRW struct{ err error }

func (r failingRW) Read([]byte) (int, error)  { return 0, r.err }
func (r failingRW) Write([]byte) (int, error) { return 0, nil }

// TestSetErrorHandlerForwardsToIobased covers the darwin/bsd path without a
// darwin runner: there FD wraps an iobased endpoint, which reports the error.
func TestSetErrorHandlerForwardsToIobased(t *testing.T) {
	cause := errors.New("device gone")
	ep, err := iobased.New(failingRW{err: cause}, 1500, 0)
	require.NoError(t, err)

	fd := &FD{LinkEndpoint: ep}
	got := make(chan error, 1)
	fd.SetErrorHandler(func(err error) { got <- err })
	ep.Attach(discardDispatcher{})

	select {
	case err := <-got:
		require.ErrorIs(t, err, cause)
	case <-time.After(5 * time.Second):
		t.Fatal("handler not forwarded to the iobased endpoint")
	}
}
