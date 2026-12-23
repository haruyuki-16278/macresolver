package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTerminal(t *testing.T) {
	t.Run("dev null is not a terminal", func(t *testing.T) {
		f, err := os.Open(os.DevNull)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if terminal(f) {
			t.Fatalf("terminal(%s) = true; want false", os.DevNull)
		}
	})

	t.Run("regular file is not a terminal", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "stdin")
		if err := os.WriteFile(path, []byte("input\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if terminal(f) {
			t.Fatal("terminal(regular file) = true; want false")
		}
	})

	t.Run("closed file is not a terminal", func(t *testing.T) {
		f, err := os.Open(os.DevNull)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		if terminal(f) {
			t.Fatal("terminal(closed file) = true; want false")
		}
	})
}

func TestSelectBestDiskConfig(t *testing.T) {
	entries := map[string][]byte{
		"lan":             []byte("# managed-by: macresolver\nnameserver 192.0.2.1\n"),
		"example.com":     []byte("# managed-by: macresolver\nnameserver 192.0.2.53\n"),
		"sub.example.com": []byte("# managed-by: macresolver\nnameserver 192.0.2.54\n"),
		"broken":          nil,
	}
	name, cfg := selectBestDiskConfig("www.sub.example.com", entries)
	if name != "sub.example.com" || cfg.Servers[0] != "192.0.2.54" {
		t.Fatalf("selected %q %+v; want sub.example.com", name, cfg)
	}
	name, cfg = selectBestDiskConfig("lan", entries)
	if name != "lan" || cfg.Servers[0] != "192.0.2.1" {
		t.Fatalf("selected %q %+v; want lan", name, cfg)
	}
}
