package rdpdr

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestFileInfoToAttributesWindowsHiddenBit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hidden.txt")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.SetFileAttributes(name, syscall.FILE_ATTRIBUTE_HIDDEN); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := fileInfoToAttributes(info); got != FileAttrHidden {
		t.Errorf("attributes = 0x%08X, want FileAttrHidden", got)
	}
}
