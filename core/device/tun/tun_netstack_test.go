//go:build linux

package tun

import (
	"testing"

	"golang.org/x/sys/unix"
	"gvisor.dev/gvisor/pkg/tcpip/link/channel"
)

func TestCloseTwiceKeepsReusedFD(t *testing.T) {
	var p [2]int
	if err := unix.Pipe2(p[:], unix.O_CLOEXEC); err != nil {
		t.Fatalf("Pipe2() error = %v", err)
	}
	defer unix.Close(p[1])

	dev := &TUN{LinkEndpoint: channel.New(1, 1500, ""), fd: p[0]}
	dev.Close()

	// Reuse the fd number for an unrelated file, as the kernel may do.
	if err := unix.Dup3(p[1], p[0], unix.O_CLOEXEC); err != nil {
		t.Fatalf("Dup3() error = %v", err)
	}
	defer unix.Close(p[0])

	// The stack closes the link endpoint again during teardown.
	dev.Close()

	if _, err := unix.FcntlInt(uintptr(p[0]), unix.F_GETFD, 0); err != nil {
		t.Fatalf("second Close() closed the reused fd: %v", err)
	}
}
