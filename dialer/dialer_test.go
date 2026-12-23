package dialer

import (
	"errors"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestApplySockOptsSkipsScopedLinkLocalAddress(t *testing.T) {
	d := New(SocketOptionFunc(func(string, string, syscall.RawConn) error {
		return errors.New("socket option applied to a link-local address")
	}))

	require.NoError(t, d.applySockOpts("tcp6", "[fe80::1%eth0]:443", nil))
}
