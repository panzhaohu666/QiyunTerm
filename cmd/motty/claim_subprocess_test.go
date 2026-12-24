//go:build darwin || windows || linux

// Modified by QiyunTerm contributors, 2026.

package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"motty/internal/buildinfo"
	"motty/internal/testutil"
)

const claimHelperEnv = "MOTTY_CLAIM_HELPER"

// TestClaimSubprocessHelper is not a test: it is the child side of
// TestSecondLaunchHandsOffWithoutOpeningStorage.
func TestClaimSubprocessHelper(t *testing.T) {
	role := os.Getenv(claimHelperEnv)
	if role != "first" && role != "second" {
		t.Skip("helper process")
	}
	dir := os.Getenv("QIYUNTERM_DATA_DIR")
	handedOff := make(chan struct{}, 1)
	primary, claim, err := claimLaunch(dir, nil, func([]string) { handedOff <- struct{}{} })
	if err != nil {
		t.Fatal(err)
	}
	defer claim.Close()
	if primary != (role == "first") {
		t.Fatalf("%s launch: unexpected primary=%v", role, primary)
	}
	if !primary {
		explainSecondaryLaunch(os.Stderr)
		return
	}
	path := filepath.Join(dir, "storage-opened")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(fmt.Sprintf("pid=%d", os.Getpid())), 0o600); err != nil {
		t.Fatal(err)
	}
	select {
	case <-handedOff:
	case <-time.After(15 * time.Second):
		t.Fatal("first launch never received the handoff")
	}
}

func TestSecondLaunchHandsOffWithoutOpeningStorage(t *testing.T) {
	testutil.RequireNamedPipe(t)
	dir := t.TempDir()
	runtimeDir := filepath.Join(dir, "runtime")
	if err := os.Mkdir(runtimeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)
	t.Setenv("TMPDIR", runtimeDir)
	t.Setenv("TEMP", runtimeDir)
	t.Setenv("TMP", runtimeDir)
	dataDir := filepath.Join(dir, "data")
	var firstOutput bytes.Buffer
	first := exec.Command(os.Args[0], "-test.run=^TestClaimSubprocessHelper$")
	first.Env = append(os.Environ(), claimHelperEnv+"=first", "QIYUNTERM_DATA_DIR="+dataDir)
	first.Stdout, first.Stderr = &firstOutput, &firstOutput
	if err := first.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if first.ProcessState == nil {
			_ = first.Process.Kill()
			_ = first.Wait()
			if firstOutput.Len() > 0 {
				t.Logf("first launch: %s", firstOutput.String())
			}
		}
	}()
	waitForFile(t, filepath.Join(dataDir, "storage-opened"))

	second := exec.Command(os.Args[0], "-test.run=^TestClaimSubprocessHelper$")
	second.Env = append(os.Environ(), claimHelperEnv+"=second", "QIYUNTERM_DATA_DIR="+dataDir)
	output, err := second.CombinedOutput()
	if err != nil {
		t.Fatalf("second launch: %v\n%s", err, output)
	}
	announced := strings.Contains(string(output), "motty: secondary launch handed off")
	if buildinfo.Development != announced {
		t.Fatalf("development build = %t, second launch output = %q", buildinfo.Development, output)
	}
	if err := first.Wait(); err != nil {
		t.Fatalf("first launch: %v\n%s", err, firstOutput.String())
	}
	marker := filepath.Join(dataDir, "storage-opened")
	content, err := os.ReadFile(marker)
	if err != nil || string(content) != fmt.Sprintf("pid=%d", first.Process.Pid) {
		t.Fatalf("the second launch changed the first process's storage marker: %q, %v", content, err)
	}
}

func waitForFile(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("%s was not written", path)
}
