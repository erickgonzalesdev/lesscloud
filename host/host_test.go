package host

import (
	"os"
	"testing"
)

func TestReadHasHostnameAndRootMount(t *testing.T) {
	snap := Read()
	name, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	if snap.Hostname != name {
		t.Fatalf("hostname %q, want %q", snap.Hostname, name)
	}
	if snap.CPUs < 1 {
		t.Fatal("expected at least one CPU")
	}
	if snap.Memory == "" {
		t.Fatal("expected memory from /proc/meminfo")
	}

	foundRoot := false
	for _, m := range Mounts() {
		if m.Path == "/" {
			foundRoot = true
			if m.Size == "" {
				t.Fatal("root mount has no size")
			}
		}
	}
	if !foundRoot {
		t.Fatal("expected / in mounts")
	}

	foundLo := false
	for _, iface := range Interfaces() {
		if iface.Name == "lo" {
			foundLo = true
		}
	}
	if !foundLo {
		t.Fatal("expected loopback interface")
	}
}
