//go:build darwin || windows || linux

package main

import (
	"path/filepath"
	"testing"

	"motty/internal/buildinfo"
)

func TestQiyunLanguageAndProfile(t *testing.T) {
	t.Setenv("MOTTY_LANG", "en")
	t.Setenv("QIYUNTERM_LANG", "")
	if got := preferredLanguages(); len(got) == 0 || got[0] != "zh-CN" {
		t.Errorf("new desktop language = %q", got)
	}
	t.Setenv("QIYUNTERM_LANG", "en")
	if got := preferredLanguages(); len(got) == 0 || got[0] != "en" {
		t.Errorf("explicit language = %q", got)
	}
	t.Setenv("QIYUNTERM_DATA_DIR", "")
	t.Setenv("MOTTY_DATA_DIR", t.TempDir())
	folder := "qiyunterm"
	if buildinfo.Development {
		folder += "-dev"
	}
	if dir := filepath.Dir(stateDatabasePath()); filepath.Base(dir) != folder {
		t.Errorf("unexpected profile path %q", dir)
	}
}
