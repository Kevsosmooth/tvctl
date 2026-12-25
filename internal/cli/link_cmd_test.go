package cli

import (
	"path/filepath"
	"testing"

	"tvremote/internal/registry"
)

func TestPairedTVNeedsItsOwnAddress(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devices.json")
	reg, err := registry.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	for name, addr := range map[string]string{
		"den":    "127.0.0.1:15556",
		"old":    registry.UnpairedLinkAddress,
		"zeros":  "127.0.0.1:015555",
		"twin-a": "127.0.0.1:15558",
		"twin-b": "127.0.0.1:15558",
	} {
		if err := reg.Upsert(registry.Device{Name: name, Address: addr}); err != nil {
			t.Fatal(err)
		}
		if err := reg.SaveCode(name, "abc"); err != nil {
			t.Fatal(err)
		}
	}
	if err := reg.Save(); err != nil {
		t.Fatal(err)
	}
	a := &app{regPath: path}
	if _, listen, err := a.pairedTV("den"); err != nil || listen != "127.0.0.1:15556" {
		t.Errorf("den = %s, %v", listen, err)
	}
	for _, name := range []string{"old", "zeros", "twin-a", "twin-b"} {
		if _, listen, err := a.pairedTV(name); err == nil {
			t.Errorf("%s would be served at %s", name, listen)
		}
	}
}

func TestPairedAddressIsNotTakenByAnotherTV(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devices.json")
	reg, err := registry.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := reg.Upsert(registry.Device{Name: "den", Address: "127.0.0.1:15556"}); err != nil {
		t.Fatal(err)
	}
	if err := reg.SaveCode("den", "abc"); err != nil {
		t.Fatal(err)
	}
	if err := reg.Save(); err != nil {
		t.Fatal(err)
	}
	a := &app{regPath: path}
	for _, addr := range []string{"127.0.0.1:15556", "127.0.0.1:015556"} {
		if a.requireUnowned(addr) == nil {
			t.Errorf("link --code-file may use %s", addr)
		}
		if saveAdded(reg, registry.Device{Name: "bob", Address: addr}) == nil {
			t.Errorf("bob added at %s", addr)
		}
	}
	if err := a.requireUnowned(registry.UnpairedLinkAddress); err != nil {
		t.Error(err)
	}
}
