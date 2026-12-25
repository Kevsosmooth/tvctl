package registry

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCodeIsPrivateAndRemovable(t *testing.T) {
	r := &Registry{path: filepath.Join(t.TempDir(), "tvctl", "devices.json")}
	if err := r.SaveCode("den", "abc"); err != nil {
		t.Fatal(err)
	}
	path, _ := r.CodePath("den")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("code file mode %v", info.Mode().Perm())
	}
	for range 2 { // removing a missing code is fine
		if err := r.RemoveCode("den"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("code still there")
	}
}

func TestCodePathRejectsOtherFolders(t *testing.T) {
	r := &Registry{path: "/x/devices.json"}
	for _, name := range []string{"../devices", "a/b", "", ".."} {
		if _, err := r.CodePath(name); err == nil {
			t.Errorf("%q accepted", name)
		}
	}
}

func TestLinkAddressIsPerTV(t *testing.T) {
	empty := &Registry{}
	full := &Registry{Devices: []Device{
		{Name: "den", Address: "127.0.0.1:15556"},
		{Name: "lan", Address: "192.0.2.4:20000"},
		{Name: "attic", Address: "127.0.0.1:15558"},
		{Name: "byname", Address: "localhost:15557"},
		{Name: "unpaired", Address: UnpairedLinkAddress},
	}}
	clash := &Registry{Devices: []Device{
		{Name: "zeros", Address: "127.0.0.1:015555"},
		{Name: "twin-a", Address: "127.0.0.1:15556"},
		{Name: "twin-b", Address: "127.0.0.1:015556"},
	}}
	for _, tc := range []struct {
		reg        *Registry
		name, want string
	}{
		{empty, "den", "127.0.0.1:15556"},
		{full, "den", "127.0.0.1:15556"},
		{full, "new", "127.0.0.1:15559"},
		{full, "byname", "127.0.0.1:15557"},
		{full, "unpaired", "127.0.0.1:15559"},
		{clash, "zeros", "127.0.0.1:15557"},
		{clash, "twin-a", "127.0.0.1:15557"},
		{clash, "twin-b", "127.0.0.1:15557"},
	} {
		if got, err := tc.reg.LinkAddress(tc.name, nil); err != nil || got != tc.want {
			t.Errorf("%s = %s, %v; want %s", tc.name, got, err, tc.want)
		}
	}
	if got, err := full.LinkAddress("lan", nil); err == nil {
		t.Errorf("TV at a network address moved to %s", got)
	}
}

func TestLinkAddressPassesOverRunningLinks(t *testing.T) {
	r := &Registry{Devices: []Device{{Name: "den", Address: "127.0.0.1:15556"}}}
	running := func(addr string) bool { return addr == "127.0.0.1:15556" || addr == "127.0.0.1:15557" }
	for _, name := range []string{"den", "new"} {
		if got, err := r.LinkAddress(name, running); err != nil || got != "127.0.0.1:15558" {
			t.Errorf("%s = %s, %v", name, got, err)
		}
	}
}
