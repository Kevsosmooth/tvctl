package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/spf13/cobra"

	"tvremote/internal/p2p"
	"tvremote/internal/registry"
)

func (a *app) linkCmd() *cobra.Command {
	var codeFile, listen string
	var wait time.Duration
	cmd := &cobra.Command{
		Use:   "link [name]",
		Short: "Connect directly to a TV running tvlink, from any network",
		Long: "Finds the TV through public Nostr relays, connects straight to it and serves its adb\n" +
			"on this computer until stopped. Give the name of a TV saved with `tvctl pair`, then use\n" +
			"-t <name> in another terminal. With --code-file instead, add it yourself afterwards:\n" +
			"tvctl add <name> <listen address>.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if (len(args) == 1) == (codeFile != "") {
				return errors.New("give either the name of a paired TV or --code-file")
			}
			if len(args) == 1 {
				if cmd.Flags().Changed("listen") {
					return errors.New("--listen only goes with --code-file; a paired TV has its own address")
				}
				var err error
				if codeFile, listen, err = a.pairedTV(args[0]); err != nil {
					return err
				}
			}
			if err := requireLoopback(listen); err != nil {
				return err
			}
			if len(args) == 0 {
				if err := a.requireUnowned(listen); err != nil {
					return err
				}
			}
			code, err := p2p.ReadCode(codeFile)
			if err != nil {
				return fmt.Errorf("pairing code: %w", err)
			}
			ln, err := net.Listen("tcp", listen)
			if err != nil {
				return err
			}
			defer ln.Close()
			ctx := cmd.Context()
			board, err := p2p.NewNostr(ctx, p2p.DefaultRelays)
			if err != nil {
				return err
			}
			start := time.Now()
			dialCtx, cancel := context.WithTimeout(ctx, wait)
			link, err := p2p.Dial(dialCtx, board, code, p2p.DefaultOptions())
			cancel()
			if err != nil {
				return err
			}
			defer link.Close()
			fmt.Fprintf(cmd.OutOrStdout(), "linked in %s, %s; TV adb at %s\n",
				time.Since(start).Round(100*time.Millisecond), link.Route(), listen)
			return link.Forward(ctx, ln)
		},
	}
	f := cmd.Flags()
	f.StringVar(&codeFile, "code-file", "", "file holding the TV's pairing code")
	f.StringVar(&listen, "listen", registry.UnpairedLinkAddress, "local address to serve the TV's adb on")
	f.DurationVar(&wait, "wait", 45*time.Second, "how long to wait for the TV")
	return cmd
}

// pairedTV finds the saved code file and local address of a TV.
func (a *app) pairedTV(name string) (codeFile, listen string, err error) {
	reg, err := a.registry()
	if err != nil {
		return "", "", err
	}
	dev, err := reg.Get(name)
	if err != nil {
		return "", "", err
	}
	if codeFile, err = reg.CodePath(name); err != nil {
		return "", "", err
	}
	if _, err := os.Stat(codeFile); errors.Is(err, os.ErrNotExist) {
		return "", "", fmt.Errorf("%s has no saved pairing code (see `tvctl pair`)", name)
	}
	// Another TV may be served on an address that is not this one's alone.
	if own, err := reg.LinkAddress(name, nil); err != nil {
		return "", "", err
	} else if own != dev.Address {
		return "", "", fmt.Errorf("%s has no address of its own; pair it again: tvctl pair %s", name, name)
	}
	return codeFile, dev.Address, nil
}

// requireUnowned keeps a TV linked by code file off a paired TV's address, where
// commands for that name would reach it instead.
func (a *app) requireUnowned(listen string) error {
	reg, err := a.registry()
	if err != nil {
		return err
	}
	if owner := reg.PairedAt(listen); owner != "" {
		return fmt.Errorf("%s belongs to %s; pick another --listen address", listen, owner)
	}
	return nil
}

// served reports whether something on this computer already uses addr.
func served(addr string) bool {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return true
	}
	_ = ln.Close()
	return false
}

// requireLoopback keeps the TV's adb off the network: anyone who can reach the
// listen address controls the TV.
func requireLoopback(addr string) error {
	if !registry.IsLoopback(addr) {
		return fmt.Errorf("listen address must be on this computer only (127.0.0.1:port), got %q", addr)
	}
	return nil
}
