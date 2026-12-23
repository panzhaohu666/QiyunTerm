//go:build dev

// Modified by QiyunTerm contributors, 2026.

package main

import (
	"testing"

	"motty/internal/buildinfo"
)

func TestDevBuildUsesDevelopmentIdentity(t *testing.T) {
	if buildinfo.ProductName != "QiyunTerm Dev" || mainWindowTitle() != "QiyunTerm Dev" {
		t.Fatalf("ProductName = %q, window title = %q", buildinfo.ProductName, mainWindowTitle())
	}
}
