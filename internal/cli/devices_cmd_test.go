package cli

import (
	"os"
	"path/filepath"
	"testing"

	"tvremote/internal/registry"
)

func TestNormalizeAddress(t *testing.T) {
	good := map[string]string{
		"192.168.50.83":       "192.168.50.83:5555",
		"192.168.50.83:5556":  "192.168.50.83:5556",
		"shield.tail1234.net": "shield.tail1234.net:5555",
		"[fd7a:115c::1]:5555": "[fd7a:115c::1]:5555",
		"fd7a:115c::1":        "[fd7a:115c::1]:5555",
		"localhost:15557":     "127.0.0.1:15557",
		"127.0.0.1:015555":    "127.0.0.1:15555",
	}
	for in, want := range good {
		got, err := normalizeAddress(in)
		if err != nil || got != want {
			t.Errorf("normalizeAddress(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", ":5555", "-host", "tv;reboot", "tv/x", "tv:abc", "tv:0", "tv:70000", "tv name"} {
		if got, err := normalizeAddress(in); err == nil {
			t.Errorf("normalizeAddress(%q) = %q, want error", in, got)
		}
	}
}

func TestAddDropsTheCodeOfATVThatMoved(t *testing.T) {
	const paired = "127.0.0.1:15556"
	for addr, keeps := range map[string]bool{
		paired:                       true,
		registry.UnpairedLinkAddress: false,
		"127.0.0.1:15560":            false,
		"192.0.2.4:5555":             false,
	} {
		reg, err := registry.Load(filepath.Join(t.TempDir(), "devices.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := reg.Upsert(registry.Device{Name: "den", Address: paired}); err != nil {
			t.Fatal(err)
		}
		if err := reg.SaveCode("den", "abc"); err != nil {
			t.Fatal(err)
		}
		if err := saveAdded(reg, registry.Device{Name: "den", Address: addr}); err != nil {
			t.Fatal(err)
		}
		path, _ := reg.CodePath("den")
		if _, err := os.Stat(path); (err == nil) != keeps {
			t.Errorf("added at %s: code kept = %v, want %v", addr, err == nil, keeps)
		}
	}
}
