// Command tvlink runs on the TV. It lets a helper holding the TV's pairing code
// reach the TV's own adb over a direct connection. The Remote Help app starts it;
// it can also be run by hand.
package main

import (
	"context"
	"flag"
	"log"
	"net"
	"net/netip"
	"os"
	"os/signal"
	"syscall"

	"tvremote/internal/p2p"
	"tvremote/internal/tunnel"
)

func main() {
	codeFile := flag.String("code-file", "/data/local/tmp/tvlink.code", "pairing code file, created if missing")
	target := flag.String("target", "127.0.0.1:5555", "the TV's adb address")
	androidSDK := flag.Int("android-sdk", 0, "Android API level, set by the TV app (needed on Android 11+)")
	tunSocket := flag.String("tun-socket", "", "unix socket where the TV app hands over its VPN interface (Fire TV)")
	tunAddr := flag.String("tun-addr", "", "address adb connections come from on that interface")
	flag.Parse()
	p2p.UseResolverFallback()
	p2p.UseAndroidSDK(*androidSDK)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	code, err := p2p.LoadOrCreateCode(*codeFile)
	if err != nil {
		log.Fatalf("pairing code: %v", err)
	}
	opt := p2p.DefaultOptions()
	connect := p2p.ConnectTCP(*target)
	if *tunSocket != "" {
		tun, tv, err := openTunnel(*tunSocket, *tunAddr, *target)
		if err != nil {
			log.Fatalf("tunnel: %v", err)
		}
		defer tun.Close()
		opt.Skip = tv.Addr()
		connect = func(ctx context.Context) (net.Conn, error) { return tun.Dial(ctx, tv) }
	}
	board, err := p2p.NewNostr(ctx, p2p.DefaultRelays)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("tvlink ready, pairing code in %s", *codeFile)
	if err := p2p.Serve(ctx, board, code, connect, opt, log.Printf); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}

func openTunnel(socket, addr, target string) (*tunnel.Tunnel, netip.AddrPort, error) {
	from, err := netip.ParseAddr(addr)
	if err != nil {
		return nil, netip.AddrPort{}, err
	}
	tv, err := netip.ParseAddrPort(target)
	if err != nil {
		return nil, netip.AddrPort{}, err
	}
	iface, err := tunnel.Receive(socket)
	if err != nil {
		return nil, netip.AddrPort{}, err
	}
	tun, err := tunnel.Open(iface, from)
	return tun, tv, err
}
