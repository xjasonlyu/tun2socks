//go:build linux

package tun

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/sys/unix"
	"gvisor.dev/gvisor/pkg/tcpip/link/channel"
)

func TestCloseTwiceKeepsReusedFD(t *testing.T) {
	var p [2]int
	if !assert.NoError(t, unix.Pipe2(p[:], unix.O_CLOEXEC)) {
		return
	}
	defer unix.Close(p[1])

	dev := &TUN{LinkEndpoint: channel.New(1, 1500, ""), fd: p[0]}
	dev.Close()

	// Reuse the fd number for an unrelated file, as the kernel may do.
	if !assert.NoError(t, unix.Dup3(p[1], p[0], unix.O_CLOEXEC)) {
		return
	}
	defer unix.Close(p[0])

	// The stack closes the link endpoint again during teardown.
	dev.Close()

	_, err := unix.FcntlInt(uintptr(p[0]), unix.F_GETFD, 0)
	assert.NoError(t, err, "second Close() closed the reused fd")
}
