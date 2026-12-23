package backup

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestRejectInvalidRestoreText covers spec 5.7/5.9 (restore input validation):
// RestoreText must reject content containing NUL bytes, content larger than
// 4 KiB, and invalid UTF-8, while accepting ordinary UTF-8 text up to 4 KiB.
func TestRejectInvalidRestoreText(t *testing.T) {
	tests := []struct {
		name    string
		input   []byte
		wantErr bool
	}{
		{name: "accepts plain text", input: []byte("nameserver 192.0.2.1\n")},
		{name: "accepts empty text", input: []byte{}},
		{name: "accepts exactly 4 KiB", input: bytes.Repeat([]byte("a"), 4096)},
		{name: "accepts multibyte UTF-8", input: []byte("# コメント\nnameserver 192.0.2.1\n")},
		{name: "rejects NUL byte", input: []byte("nameserver 192.0.2.1\x00\n"), wantErr: true},
		{name: "rejects leading NUL byte", input: []byte{0x00}, wantErr: true},
		{name: "rejects over 4 KiB", input: bytes.Repeat([]byte("a"), 4097), wantErr: true},
		{name: "rejects invalid UTF-8 byte", input: []byte{0xff, 0xfe, '\n'}, wantErr: true},
		{name: "rejects truncated UTF-8 sequence", input: []byte{0xe3, 0x81}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := RestoreText(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("RestoreText(%d bytes) = nil; want error", len(tt.input))
				}
				return
			}
			if err != nil {
				t.Fatalf("RestoreText(%d bytes) = %v; want nil", len(tt.input), err)
			}
		})
	}
}

func TestSaveAndCleanupKeepsTenBackups(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 12; i++ {
		if _, err := Save(root, "example.com", []byte("nameserver 192.0.2.1\n")); err != nil {
			t.Fatalf("Save(%d) error = %v", i, err)
		}
	}
	if err := Cleanup(root, "example.com"); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Join(root, "example.com"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 10 {
		t.Fatalf("Cleanup kept %d backups; want 10", len(entries))
	}
}
