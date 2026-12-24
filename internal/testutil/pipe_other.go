//go:build !windows

package testutil

import "testing"

// RequireNamedPipe does nothing where local IPC uses Unix sockets.
func RequireNamedPipe(*testing.T) {}
