//go:build linux

package fdbased

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
	"gvisor.dev/gvisor/pkg/tcpip"
	"gvisor.dev/gvisor/pkg/tcpip/stack"
)

// discardDispatcher drops every inbound packet.
type discardDispatcher struct{}

func (discardDispatcher) DeliverNetworkPacket(tcpip.NetworkProtocolNumber, *stack.PacketBuffer) {}
func (discardDispatcher) DeliverLinkPacket(tcpip.NetworkProtocolNumber, *stack.PacketBuffer)    {}

// openSocketpairDevice returns a device backed by one end of a socketpair and
// the peer fd. The caller owns the peer fd.
func openSocketpairDevice(t *testing.T) (*FD, int) {
	t.Helper()

	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_DGRAM, 0)
	if err != nil {
		t.Fatalf("Socketpair() error = %v", err)
	}

	dev, err := Open(strconv.Itoa(fds[0]), 1500, 0)
	if err != nil {
		_ = unix.Close(fds[0])
		_ = unix.Close(fds[1])
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(dev.Close)

	fd, ok := dev.(*FD)
	if !ok {
		t.Fatalf("Open() returned %T, want *FD", dev)
	}
	return fd, fds[1]
}

// TestClosedFuncReportsFailure covers the Linux wiring end to end: gvisor's
// fdbased dispatch loop terminates on its own and the error reaches the
// registered handler.
//
// A pipe is used rather than a socketpair on purpose: closing the peer of an
// AF_UNIX datagram socket is not an observable event (reads keep returning
// EAGAIN), whereas closing a pipe's write end makes the read end report EOF.
// A removed TUN device fails the read outright instead of returning EOF, but
// both end the dispatch loop the same way, which is the path under test.
func TestClosedFuncReportsFailure(t *testing.T) {
	var fds [2]int
	if err := unix.Pipe2(fds[:], unix.O_CLOEXEC); err != nil {
		t.Fatalf("Pipe2() error = %v", err)
	}

	dev, err := Open(strconv.Itoa(fds[0]), 1500, 0)
	if err != nil {
		_ = unix.Close(fds[0])
		_ = unix.Close(fds[1])
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(dev.Close)

	fd, ok := dev.(*FD)
	if !ok {
		t.Fatalf("Open() returned %T, want *FD", dev)
	}

	got := make(chan error, 4)
	fd.SetErrorHandler(func(err error) {
		select {
		case got <- err:
		default:
		}
	})
	fd.Attach(discardDispatcher{})

	// Closing the write end terminates the read loop with a non-nil error.
	if err := unix.Close(fds[1]); err != nil {
		t.Fatalf("close write end: %v", err)
	}

	select {
	case err := <-got:
		if !strings.Contains(err.Error(), "read:") {
			t.Errorf("handler error = %q, want a read failure", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("handler not called after the read loop terminated")
	}
}

// TestCloseDoesNotReport covers the other half of the contract: a close we
// initiate ourselves is not a device failure.
func TestCloseDoesNotReport(t *testing.T) {
	dev, peer := openSocketpairDevice(t)
	defer unix.Close(peer)

	got := make(chan error, 1)
	dev.SetErrorHandler(func(err error) {
		select {
		case got <- err:
		default:
		}
	})
	dev.Attach(discardDispatcher{})

	dev.Close()
	dev.Wait()

	select {
	case err := <-got:
		t.Fatalf("handler called after Close, error = %v", err)
	default:
	}
}
