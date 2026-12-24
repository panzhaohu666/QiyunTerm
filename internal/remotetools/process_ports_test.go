// Modified by QiyunTerm contributors, 2026.

package remotetools

import (
	"context"
	"net"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// Execute the same command the SSH session would receive on this host. The
// listening sockets belong to this test, so no additional privileges are needed.
type localPortRunner struct{}

func (localPortRunner) RunCommand(ctx context.Context, command string, _ int) ([]byte, error) {
	if runtime.GOOS == "windows" {
		return exec.CommandContext(ctx, "cmd.exe", "/d", "/c", command).Output()
	}
	return exec.CommandContext(ctx, "/bin/sh", "-c", command).Output()
}

// Check access independently of the collector: a broken collector must fail.
func requireWindowsCIM(t *testing.T, namespace, class string) {
	t.Helper()
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		return // Always run the integration test on hosted Windows.
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	probe := "try { Get-CimClass -Namespace " + namespace + " -ClassName " + class + ` -OperationTimeoutSec 3 -ErrorAction Stop | Out-Null }
catch [Microsoft.Management.Infrastructure.CimException] {
  if ($_.Exception.NativeErrorCode -eq 'AccessDenied') { exit 77 }
  throw
}`
	out, err := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", probe).CombinedOutput()
	if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() == 77 {
		t.Skipf("access denied querying CIM %s/%s", namespace, class)
	}
	if err != nil {
		t.Fatalf("CIM probe for %s/%s: %v %s", namespace, class, err, out)
	}
}

func TestProcessPortsOnLocalHost(t *testing.T) {
	switch runtime.GOOS {
	case "windows":
		if testing.Short() {
			t.Skip("real Windows network provider query")
		}
		requireWindowsCIM(t, "root/StandardCimv2", "MSFT_NetTCPConnection")
	case "linux":
		_, ssErr := exec.LookPath("ss")
		_, netstatErr := exec.LookPath("netstat")
		if ssErr != nil && netstatErr != nil {
			t.Skip("neither ss nor netstat is installed")
		}
	case "darwin":
	default:
		t.Skip("no port collector for this system")
	}
	tcp, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcp.Close()
	udp, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer udp.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	ports := ReadProcessPorts(ctx, ForSystem(localPortRunner{}, runtime.GOOS))
	got := strings.Split(ports[os.Getpid()], ", ")
	for _, addr := range []net.Addr{tcp.Addr(), udp.LocalAddr()} {
		_, port, err := net.SplitHostPort(addr.String())
		if err != nil || !slices.Contains(got, port) {
			t.Errorf("PID %d ports %v do not include %v", os.Getpid(), got, addr)
		}
	}
}
