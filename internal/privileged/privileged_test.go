package privileged

import "testing"

func TestUnsafeDirectoryStopsSudo(t *testing.T) {
	tests := []DirectoryState{
		{Symlink: true, OwnerRoot: true},
		{OwnerRoot: false},
		{OwnerRoot: true, WritableGroupOrOther: true},
		{OwnerRoot: true, ACL: true},
	}
	for _, state := range tests {
		if err := CheckDirectory(state, true); err == nil {
			t.Fatalf("CheckDirectory(%+v) = nil; want unsafe-directory error", state)
		}
	}
	if err := CheckDirectory(DirectoryState{OwnerRoot: true}, false); err == nil {
		t.Fatal("non-admin CheckDirectory = nil; want error")
	}
}
