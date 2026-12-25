package tunnel

import (
	"bytes"
	"context"
	"io"
	"net/netip"
	"testing"
	"time"

	"gvisor.dev/gvisor/pkg/tcpip"
	"gvisor.dev/gvisor/pkg/tcpip/adapters/gonet"
	"gvisor.dev/gvisor/pkg/tcpip/network/ipv4"
)

// wire is one end of an in-memory interface: one packet per read and write.
type wire struct {
	in   <-chan []byte
	out  chan<- []byte
	done chan struct{}
}

func (w wire) Read(p []byte) (int, error) {
	select {
	case b := <-w.in:
		return copy(p, b), nil
	case <-w.done:
		return 0, io.EOF
	}
}

func (w wire) Write(p []byte) (int, error) {
	select {
	case w.out <- append([]byte(nil), p...):
		return len(p), nil
	case <-w.done:
		return 0, io.ErrClosedPipe
	}
}

func (w wire) Close() error { close(w.done); return nil }

func TestDialReachesTVFromTunnelAddress(t *testing.T) {
	tvAddr, helperAddr := netip.MustParseAddr("10.243.87.1"), netip.MustParseAddr("10.243.87.2")
	a, b := make(chan []byte, 64), make(chan []byte, 64)
	tv, err := Open(wire{a, b, make(chan struct{})}, tvAddr)
	if err != nil {
		t.Fatal(err)
	}
	defer tv.Close()
	helper, err := Open(wire{b, a, make(chan struct{})}, helperAddr)
	if err != nil {
		t.Fatal(err)
	}
	defer helper.Close()

	ln, err := gonet.ListenTCP(tv.stack, tcpip.FullAddress{NIC: nic, Port: 5555}, ipv4.ProtocolNumber)
	if err != nil {
		t.Fatal(err)
	}
	from := make(chan string, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		from <- c.RemoteAddr().String()
		_, _ = io.Copy(c, c)
		_ = c.Close()
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := helper.Dial(ctx, netip.AddrPortFrom(tvAddr, 5555))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	sent := bytes.Repeat([]byte("adb!"), 256<<10)
	go func() { _, _ = conn.Write(sent) }()
	got := make([]byte, len(sent))
	if _, err := io.ReadFull(conn, got); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, sent) {
		t.Fatal("data changed on the way")
	}
	if peer := netip.MustParseAddrPort(<-from).Addr(); peer != helperAddr {
		t.Fatalf("TV saw %s, want %s", peer, helperAddr)
	}
}

func TestOpenRejectsIPv6(t *testing.T) {
	if _, err := Open(nil, netip.MustParseAddr("fd00::1")); err == nil {
		t.Fatal("IPv6 tunnel address accepted")
	}
}
