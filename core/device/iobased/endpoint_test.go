package iobased

import (
	"bytes"
	"errors"
	"syscall"
	"testing"
	"time"

	"gvisor.dev/gvisor/pkg/buffer"
	"gvisor.dev/gvisor/pkg/tcpip"
	"gvisor.dev/gvisor/pkg/tcpip/header"
	"gvisor.dev/gvisor/pkg/tcpip/stack"
)

func TestWritePacketDarwinAFHeader(t *testing.T) {
	tests := []struct {
		name   string
		proto  tcpip.NetworkProtocolNumber
		packet []byte
		wantAF byte
	}{
		{
			name:   "ipv4",
			proto:  header.IPv4ProtocolNumber,
			packet: []byte{0x45, 0x00, 0x00, 0x14, 0x00, 0x00, 0x00, 0x00, 0x40, 0x11, 0x00, 0x00, 0x7f, 0x00, 0x00, 0x01, 0x7f, 0x00, 0x00, 0x01},
			wantAF: byte(syscall.AF_INET),
		},
		{
			name:   "ipv6",
			proto:  header.IPv6ProtocolNumber,
			packet: []byte{0x60, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
			wantAF: byte(syscall.AF_INET6),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var w bytes.Buffer
			ep, err := New(&w, 1500, 4)
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}

			pkt := stack.NewPacketBuffer(stack.PacketBufferOptions{
				Payload: buffer.MakeWithData(tt.packet),
			})
			pkt.NetworkProtocolNumber = tt.proto
			if err := ep.writePacket(pkt); err != nil {
				t.Fatalf("writePacket() error = %v", err)
			}

			got := w.Bytes()
			if len(got) != 4+len(tt.packet) {
				t.Fatalf("written length = %d, want %d", len(got), 4+len(tt.packet))
			}
			if got[3] != tt.wantAF {
				t.Errorf("header byte 3 = %d, want address family %d", got[3], tt.wantAF)
			}
			if !bytes.Equal(got[4:], tt.packet) {
				t.Errorf("packet after header mismatch:\n got %x\nwant %x", got[4:], tt.packet)
			}
		})
	}
}

func TestWritePacketNoHeaderWithoutOffset(t *testing.T) {
	packet := []byte{0x45, 0x00, 0x00, 0x14, 0x00, 0x00, 0x00, 0x00, 0x40, 0x11, 0x00, 0x00, 0x7f, 0x00, 0x00, 0x01, 0x7f, 0x00, 0x00, 0x01}

	var w bytes.Buffer
	ep, err := New(&w, 1500, 0)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	pkt := stack.NewPacketBuffer(stack.PacketBufferOptions{
		Payload: buffer.MakeWithData(packet),
	})
	pkt.NetworkProtocolNumber = header.IPv4ProtocolNumber
	if err := ep.writePacket(pkt); err != nil {
		t.Fatalf("writePacket() error = %v", err)
	}

	if got := w.Bytes(); !bytes.Equal(got, packet) {
		t.Errorf("written bytes = %x, want %x", got, packet)
	}
}

// writeFailRW is a device whose writes always fail.
type writeFailRW struct {
	err error
}

func (r writeFailRW) Read([]byte) (int, error)  { return 0, nil }
func (r writeFailRW) Write([]byte) (int, error) { return 0, r.err }

func TestWritePacketKeepsErrorCause(t *testing.T) {
	cause := errors.New("device gone")
	ep, err := New(writeFailRW{err: cause}, 1500, 0)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	pkt := stack.NewPacketBuffer(stack.PacketBufferOptions{
		Payload: buffer.MakeWithData([]byte{0x45, 0x00, 0x00, 0x14}),
	})
	pkt.NetworkProtocolNumber = header.IPv4ProtocolNumber

	err = ep.writePacket(pkt)
	if err == nil {
		t.Fatal("writePacket() error = nil, want the write failure")
	}
	if !errors.Is(err, cause) {
		t.Errorf("writePacket() error = %v, want it to wrap %v", err, cause)
	}
}

// nopDispatcher is a stack.NetworkDispatcher that drops every packet.
type nopDispatcher struct{}

func (nopDispatcher) DeliverNetworkPacket(tcpip.NetworkProtocolNumber, *stack.PacketBuffer) {}
func (nopDispatcher) DeliverLinkPacket(tcpip.NetworkProtocolNumber, *stack.PacketBuffer)    {}

// errorRW is a device whose reads always fail.
type errorRW struct {
	err error
}

func (r errorRW) Read([]byte) (int, error)  { return 0, r.err }
func (r errorRW) Write([]byte) (int, error) { return 0, nil }

func TestReportReadErrorOnce(t *testing.T) {
	cause := errors.New("device gone")
	ep, err := New(errorRW{err: cause}, 1500, 0)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	got := make(chan error, 4)
	ep.SetErrorHandler(func(err error) { got <- err })
	ep.Attach(nopDispatcher{})

	select {
	case err := <-got:
		if !errors.Is(err, cause) {
			t.Errorf("handler error = %v, want it to wrap %v", err, cause)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("handler not called after the read loop failed")
	}

	// Wait() returns once both loops have exited, so no further report can be
	// on its way.
	ep.Wait()
	select {
	case err := <-got:
		t.Fatalf("handler called twice, second error = %v", err)
	default:
	}
}

// blockingRW blocks on Read until released, then fails.
type blockingRW struct {
	released chan struct{}
	err      error
}

func (r *blockingRW) Read([]byte) (int, error) {
	<-r.released
	return 0, r.err
}

func (r *blockingRW) Write(p []byte) (int, error) { return len(p), nil }

func TestNoReportAfterClose(t *testing.T) {
	rw := &blockingRW{released: make(chan struct{}), err: errors.New("device gone")}
	ep, err := New(rw, 1500, 0)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	got := make(chan error, 1)
	ep.SetErrorHandler(func(err error) { got <- err })
	ep.Attach(nopDispatcher{})

	// Close the endpoint first: the read error caused by that is our own doing
	// and must not be reported as a device failure.
	ep.Close()
	close(rw.released)
	ep.Wait()

	select {
	case err := <-got:
		t.Fatalf("handler called after Close, error = %v", err)
	default:
	}
}
