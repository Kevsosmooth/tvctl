package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"tvremote/internal/p2p"
	"tvremote/internal/registry"
)

// maxCodeInput is far more than a pairing code with spaces needs.
const maxCodeInput = 256

func (a *app) pairCmd() *cobra.Command {
	var codeFile string
	cmd := &cobra.Command{
		Use:   "pair <name>",
		Short: "Save a TV's pairing code, so `tvctl link <name>` connects from then on",
		Long: "Reads the code shown by the Remote Help app from standard input or --code-file and\n" +
			"keeps it in a file only you can read. Pairing the same name again replaces the code.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			// Before the registry, which may change while someone types the code.
			code, err := readPairingCode(cmd, codeFile)
			if err != nil {
				return err
			}
			reg, err := a.registry()
			if err != nil {
				return err
			}
			// Keep what is already known about the TV when only its code changed.
			dev, err := reg.Get(name)
			if err != nil {
				dev = registry.Device{Name: name}
			}
			if dev.Address, err = reg.LinkAddress(name, served); err != nil {
				return err
			}
			if err := reg.Upsert(dev); err != nil {
				return err
			}
			if err := reg.SaveCode(name, code.String()); err != nil {
				return err
			}
			if err := reg.Save(); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "paired %s; connect with: tvctl link %s\n", name, name)
			return nil
		},
	}
	cmd.Flags().StringVar(&codeFile, "code-file", "", "file holding the TV's pairing code (default: standard input)")
	return cmd
}

// readPairingCode never takes the code as an argument, where other users of this
// computer and the shell history would see it.
func readPairingCode(cmd *cobra.Command, file string) (p2p.Code, error) {
	if file != "" {
		return p2p.ReadCode(file)
	}
	if in, ok := cmd.InOrStdin().(*os.File); ok {
		if info, err := in.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
			fmt.Fprintln(cmd.ErrOrStderr(), "Type the pairing code, press Enter, then Ctrl-D:")
		}
	}
	b, err := io.ReadAll(io.LimitReader(cmd.InOrStdin(), maxCodeInput))
	if err != nil {
		return p2p.Code{}, err
	}
	return p2p.ParseCode(string(b))
}
