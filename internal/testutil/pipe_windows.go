package testutil

import (
	"crypto/rand"
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

// RequireNamedPipe probes a new, default-security pipe outside the application's
// transport. Restricted Windows tokens can create a pipe but not open it again.
func RequireNamedPipe(t *testing.T) {
	t.Helper()
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		return // Always exercise the real transport on hosted Windows.
	}
	name, err := windows.UTF16PtrFromString("\\\\.\\pipe\\qiyun-test-" + rand.Text())
	if err != nil {
		t.Fatal(err)
	}
	server, err := windows.CreateNamedPipe(name, windows.PIPE_ACCESS_DUPLEX|windows.FILE_FLAG_FIRST_PIPE_INSTANCE,
		windows.PIPE_REJECT_REMOTE_CLIENTS, 1, 1024, 1024, 0, nil)
	if err != nil {
		t.Fatalf("create probe pipe: %v", err)
	}
	defer windows.CloseHandle(server)
	client, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
	if err == windows.ERROR_ACCESS_DENIED {
		t.Skip("Windows denied read/write access to a new local named pipe")
	}
	if err != nil {
		t.Fatalf("connect to probe pipe: %v", err)
	}
	windows.CloseHandle(client)
}
