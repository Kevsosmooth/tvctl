package cli

import (
	"io"
	"path/filepath"
	"strings"
	"testing"

	"tvremote/internal/p2p"
	"tvremote/internal/registry"
)

func pair(t *testing.T, regPath, name, code string) error {
	t.Helper()
	root := NewRoot()
	root.SetArgs([]string{"pair", name, "--registry", regPath})
	root.SetIn(strings.NewReader(code))
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	return root.Execute()
}

func TestPairKeepsNetworkTVs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devices.json")
	reg, err := registry.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	lan := registry.Device{Name: "lan", Address: "192.0.2.4:5555"}
	if err := reg.Upsert(lan); err != nil {
		t.Fatal(err)
	}
	if err := reg.Save(); err != nil {
		t.Fatal(err)
	}
	code, err := p2p.NewCode()
	if err != nil {
		t.Fatal(err)
	}
	if err := pair(t, path, "lan", code.String()); err == nil {
		t.Error("paired over a TV at a network address")
	}
	if err := pair(t, path, "den", code.String()); err != nil {
		t.Fatal(err)
	}
	if reg, err = registry.Load(path); err != nil {
		t.Fatal(err)
	}
	if got, _ := reg.Get("lan"); got.Address != lan.Address {
		t.Errorf("lan moved to %s", got.Address)
	}
	if got, _ := reg.Get("den"); got.Address == registry.UnpairedLinkAddress || !registry.IsLoopback(got.Address) {
		t.Errorf("den is at %s", got.Address)
	}
}
