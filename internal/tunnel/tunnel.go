// Package tunnel reaches the TV's own adb through a VPN interface the TV app
// opened. Fire OS refuses adb connections that start on the TV itself; ones that
// arrive over an interface from another address are accepted.
package tunnel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"

	"gvisor.dev/gvisor/pkg/buffer"
	"gvisor.dev/gvisor/pkg/tcpip"
	"gvisor.dev/gvisor/pkg/tcpip/adapters/gonet"
	"gvisor.dev/gvisor/pkg/tcpip/header"
	"gvisor.dev/gvisor/pkg/tcpip/link/channel"
	"gvisor.dev/gvisor/pkg/tcpip/network/ipv4"
	"gvisor.dev/gvisor/pkg/tcpip/stack"
	"gvisor.dev/gvisor/pkg/tcpip/transport/tcp"
)

const (
	nic   = 1
	mtu   = 1500
	queue = 512
)

// Tunnel is a small TCP stack living at the far end of the VPN interface.
type Tunnel struct {
	stack *stack.Stack
	link  *channel.Endpoint
	tun   io.ReadWriteCloser
}

// Open runs a TCP stack at addr on the other side of tun, which carries one raw
// IP packet per read and write.
func Open(tun io.ReadWriteCloser, addr netip.Addr) (*Tunnel, error) {
	if !addr.Is4() {
		return nil, fmt.Errorf("tunnel address %s is not IPv4", addr)
	}
	s := stack.New(stack.Options{
		NetworkProtocols:   []stack.NetworkProtocolFactory{ipv4.NewProtocol},
		TransportProtocols: []stack.TransportProtocolFactory{tcp.NewProtocol},
	})
	link := channel.New(queue, mtu, "")
	if err := s.CreateNIC(nic, link); err != nil {
		return nil, errors.New(err.String())
	}
	own := tcpip.ProtocolAddress{
		Protocol:          ipv4.ProtocolNumber,
		AddressWithPrefix: tcpip.AddrFrom4(addr.As4()).WithPrefix(),
	}
	if err := s.AddProtocolAddress(nic, own, stack.AddressProperties{}); err != nil {
		return nil, errors.New(err.String())
	}
	s.SetRouteTable([]tcpip.Route{{Destination: header.IPv4EmptySubnet, NIC: nic}})
	t := &Tunnel{stack: s, link: link, tun: tun}
	go t.fromTV()
	go t.toTV()
	return t, nil
}

// Dial opens a TCP connection to the TV, which sees it coming from the tunnel
// address.
func (t *Tunnel) Dial(ctx context.Context, target netip.AddrPort) (net.Conn, error) {
	if !target.Addr().Is4() {
		return nil, fmt.Errorf("target %s is not IPv4", target)
	}
	to := tcpip.FullAddress{NIC: nic, Addr: tcpip.AddrFrom4(target.Addr().As4()), Port: target.Port()}
	return gonet.DialContextTCP(ctx, t.stack, to, ipv4.ProtocolNumber)
}

// Close stops the stack and closes the interface.
func (t *Tunnel) Close() error {
	t.link.Close()
	t.stack.Close()
	return t.tun.Close()
}

func (t *Tunnel) fromTV() {
	buf := make([]byte, mtu)
	for {
		n, err := t.tun.Read(buf)
		if err != nil {
			return
		}
		if header.IPVersion(buf[:n]) != header.IPv4Version {
			continue
		}
		pkt := stack.NewPacketBuffer(stack.PacketBufferOptions{
			Payload: buffer.MakeWithData(append([]byte(nil), buf[:n]...)),
		})
		t.link.InjectInbound(ipv4.ProtocolNumber, pkt)
		pkt.DecRef()
	}
}

func (t *Tunnel) toTV() {
	for {
		pkt := t.link.ReadContext(context.Background())
		if pkt == nil {
			return
		}
		view := pkt.ToView()
		_, err := t.tun.Write(view.AsSlice())
		view.Release()
		pkt.DecRef()
		if err != nil {
			return
		}
	}
}
