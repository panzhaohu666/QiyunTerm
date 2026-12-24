//go:build darwin || windows || linux

// Modified by QiyunTerm contributors, 2026.

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"motty/internal/fidoaskpass"
	"motty/internal/testutil"
)

func TestFidoAskpassCarriesThePromptAndAnswer(t *testing.T) {
	testutil.RequireNamedPipe(t)
	dir, err := os.MkdirTemp("", "motty-ask-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	listener, address, err := fidoaskpass.Listen(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SSH_ASKPASS_PROMPT", "")
	t.Setenv("MOTTY_FIDO_ASKPASS_SOCKET", address)
	t.Setenv("MOTTY_FIDO_ASKPASS_TOKEN", "token")

	var incoming fidoaskpass.Request
	done := make(chan struct{})
	go func() {
		defer close(done)
		connection, err := listener.Accept()
		if err != nil {
			t.Errorf("accept askpass request: %v", err)
			return
		}
		defer connection.Close()
		if err := json.NewDecoder(connection).Decode(&incoming); err != nil {
			t.Errorf("decode askpass request: %v", err)
			return
		}
		if err := json.NewEncoder(connection).Encode(fidoaskpass.Response{OK: true, Response: "123456"}); err != nil {
			t.Errorf("send askpass response: %v", err)
		}
	}()

	var output bytes.Buffer
	code := fidoAskpass([]string{"Enter", "PIN", "for", "id_sk"}, &output)
	listener.Close() // Unblock Accept if the helper failed before connecting.
	<-done
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	if output.String() != "123456\n" {
		t.Fatalf("output = %q", output.String())
	}
	if incoming.Token != "token" || incoming.Prompt != "Enter PIN for id_sk" {
		t.Fatalf("request = %+v", incoming)
	}
}

func TestFidoAskpassFailsWhenTheWindowCancels(t *testing.T) {
	testutil.RequireNamedPipe(t)
	dir, err := os.MkdirTemp("", "motty-ask-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	listener, address, err := fidoaskpass.Listen(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SSH_ASKPASS_PROMPT", "")
	t.Setenv("MOTTY_FIDO_ASKPASS_SOCKET", address)
	t.Setenv("MOTTY_FIDO_ASKPASS_TOKEN", "token")
	done := make(chan error, 1)
	go func() {
		connection, err := listener.Accept()
		if err != nil {
			done <- err
			return
		}
		defer connection.Close()
		var incoming fidoaskpass.Request
		if err := json.NewDecoder(connection).Decode(&incoming); err != nil {
			done <- err
			return
		}
		done <- json.NewEncoder(connection).Encode(fidoaskpass.Response{OK: false})
	}()
	var output bytes.Buffer
	code := fidoAskpass([]string{"Enter PIN"}, &output)
	listener.Close() // Unblock Accept if the helper failed before connecting.
	if err := <-done; err != nil {
		t.Fatalf("deliver cancellation: %v", err)
	}
	if code == 0 {
		t.Fatal("a cancelled prompt succeeded")
	}
	if output.Len() != 0 {
		t.Fatalf("output = %q, want nothing", output.String())
	}
}

func TestFidoAskpassIgnoresPassivePresenceNotice(t *testing.T) {
	t.Setenv("SSH_ASKPASS_PROMPT", "none")
	t.Setenv("MOTTY_FIDO_ASKPASS_SOCKET", "")
	t.Setenv("MOTTY_FIDO_ASKPASS_TOKEN", "")
	var output bytes.Buffer
	if code := fidoAskpass([]string{"Confirm", "user", "presence", "for", "key"}, &output); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if output.Len() != 0 {
		t.Fatalf("output = %q, want nothing", output.String())
	}
}
