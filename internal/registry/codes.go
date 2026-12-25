package registry

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// UnpairedLinkAddress is where `tvctl link --code-file` serves a TV unless told
// otherwise. Paired TVs never use it, so a name cannot reach whichever TV is there.
const UnpairedLinkAddress = "127.0.0.1:15555"

// firstLinkPort is where paired TVs start being served on this computer.
const firstLinkPort = 15556

// CodePath is where the pairing code of a linked TV is kept. Codes give full
// control of a TV, so they stay out of the device list, which gets shown and shared.
func (r *Registry) CodePath(name string) (string, error) {
	if !namePattern.MatchString(name) {
		return "", fmt.Errorf("invalid name %q: use lowercase letters, digits and dashes", name)
	}
	return filepath.Join(filepath.Dir(r.path), "codes", name), nil
}

// SaveCode stores a pairing code readable only by the current user.
func (r *Registry) SaveCode(name, code string) error {
	path, err := r.CodePath(name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(code+"\n"), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// RemoveCode forgets a TV's pairing code, if it has one.
func (r *Registry) RemoveCode(name string) error {
	path, err := r.CodePath(name)
	if err != nil {
		return err
	}
	if err := os.Remove(path); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// LinkAddress is the loopback address a linked TV is served on: the one it already
// has, or a free one when it has none or shares it. Each TV keeps its own, so several
// can be linked at once and a name never points at another TV. A TV registered at a
// network address is refused, since linking would replace that address.
//
// inUse, when given, reports addresses something is served on right now. Those are
// passed over, because that may be a link to another TV that is still running.
func (r *Registry) LinkAddress(name string, inUse func(addr string) bool) (string, error) {
	busy := func(addr string) bool { return inUse != nil && inUse(addr) }
	unpaired, _ := loopbackPort(UnpairedLinkAddress)
	taken := map[int]bool{unpaired: true}
	own, ownPort := "", 0
	for _, d := range r.Devices {
		port, ok := loopbackPort(d.Address)
		switch {
		case d.Name == name && !ok:
			return "", fmt.Errorf("%s is already registered at %s; pair under another name or remove it first", name, d.Address)
		case d.Name == name:
			own, ownPort = LoopbackByNumber(d.Address), port
		case ok:
			taken[port] = true
		}
	}
	if own != "" && !taken[ownPort] && !busy(own) {
		return own, nil
	}
	for port := firstLinkPort; port <= 65535; port++ {
		addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
		if !taken[port] && !busy(addr) {
			return addr, nil
		}
	}
	return "", errors.New("no free port left on this computer")
}

// PairedAt names the paired TV that owns a loopback address, or "" if none does.
func (r *Registry) PairedAt(addr string) string {
	want, ok := loopbackPort(addr)
	if !ok {
		return ""
	}
	for _, d := range r.Devices {
		if port, ok := loopbackPort(d.Address); !ok || port != want {
			continue
		}
		path, err := r.CodePath(d.Name)
		if err != nil {
			continue
		}
		if _, err := os.Stat(path); err == nil {
			return d.Name
		}
	}
	return ""
}

// loopbackPort is the port of an address on this computer, as a number so that
// different spellings of one port compare equal.
func loopbackPort(addr string) (int, bool) {
	addr = LoopbackByNumber(addr)
	if !IsLoopback(addr) {
		return 0, false
	}
	_, port, _ := net.SplitHostPort(addr)
	n, err := strconv.Atoi(port)
	return n, err == nil
}

// LoopbackByNumber turns localhost:port into 127.0.0.1:port and leaves other
// addresses alone, so a name lookup never decides where a TV is served.
func LoopbackByNumber(addr string) string {
	if host, port, err := net.SplitHostPort(addr); err == nil && strings.EqualFold(host, "localhost") {
		return net.JoinHostPort("127.0.0.1", port)
	}
	return addr
}

// IsLoopback reports whether host:port is on this computer only.
func IsLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
