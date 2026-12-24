//go:build !js

// Modified by QiyunTerm contributors, 2026.

package knownhosts

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestMergeCreatesMissingFileAndPreservesContents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "known_hosts")
	file := New(path)
	if err := file.Merge("# comment\nfirst key\n"); err != nil {
		t.Fatal(err)
	}
	if err := file.Merge("first key\nsecond key\nsecond key\n"); err != nil {
		t.Fatal(err)
	}
	data, err := file.Read()
	if err != nil || string(data) != "# comment\nfirst key\nsecond key\n" {
		t.Fatalf("read = %q, %v", data, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	want := os.FileMode(0o600)
	if runtime.GOOS == "windows" {
		// os.Stat reports the read-only attribute, not the Windows ACL.
		want = 0o666
	}
	if !info.Mode().IsRegular() || info.Mode().Perm() != want {
		t.Fatalf("mode = %v, want a regular file with permissions %04o", info.Mode(), want)
	}
}
