package vpn

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"

	"testing"

	"github.com/q-sw/cli/internal/utils"
	"github.com/spf13/viper"
)

// mockExecCommand returns a function that implements the utils.commandExecutor signature.
// This returned function will verify the command and arguments, and set environment variables
// for TestHelperProcess to control its behavior (output and exit code).
func mockExecCommand(t *testing.T, expectedCommand []string, output string, shouldFail bool) func(string, ...string) *exec.Cmd {
	return func(command string, args ...string) *exec.Cmd {
		gotCommand := append([]string{command}, args...)

		if !reflect.DeepEqual(gotCommand, expectedCommand) {
			t.Errorf("expected command '%v', got '%v'", expectedCommand, gotCommand)
		}

		cmd := exec.Command(os.Args[0], "-test.run=TestHelperProcess")
		env := []string{"GO_WANT_HELPER_PROCESS=1"}
		if shouldFail {
			env = append(env, "GO_WANT_HELPER_PROCESS_EXIT_CODE=1")
		}
		if output != "" {
			env = append(env, fmt.Sprintf("GO_WANT_HELPER_PROCESS_STDOUT=%s", output))
		}
		cmd.Env = env
		return cmd
	}
}

// TestHelperProcess isn't a real test. It's a helper process that gets executed by the
// tests that mock exec.Command.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}
	// If stdout is provided in the environment, print it.
	if output := os.Getenv("GO_WANT_HELPER_PROCESS_STDOUT"); output != "" {
		_, _ = io.WriteString(os.Stdout, output)
	}

	// Check an env var to determine if the process should fail.
	if os.Getenv("GO_WANT_HELPER_PROCESS_EXIT_CODE") == "1" {
		fmt.Fprintf(os.Stderr, "forced error for testing")
		os.Exit(1)
	}
	os.Exit(0)
}

func TestShutdown_Success(t *testing.T) {
	t.Helper()
	// ARRANGE
	fakeVpnPath := "/fake/vpn/path"
	connectName := "my-test-vpn"
	viper.Set("vpnConfigPath", fakeVpnPath)

	expectedConfPath := filepath.Join(fakeVpnPath, connectName+".conf")
	expectedCommand := []string{"wg-quick", "down", expectedConfPath}

	// ACT
	originalExecutor := utils.SetCommandExecutor(mockExecCommand(t, expectedCommand, "", false))
	defer utils.SetCommandExecutor(originalExecutor) // Restore after the test.

	err := shutdown(connectName)

	// ASSERT
	if err != nil {
		t.Fatalf("shutdown() returned an unexpected error: %v", err)
	}
}

func TestShutdown_Failure(t *testing.T) {
	t.Helper()
	// ARRANGE
	fakeVpnPath := "/another/fake/path"
	connectName := "another-vpn"
	viper.Set("vpnConfigPath", fakeVpnPath)

	expectedConfPath := filepath.Join(fakeVpnPath, connectName+".conf")
	expectedCommand := []string{"wg-quick", "down", expectedConfPath}

	// ACT
	originalExecutor := utils.SetCommandExecutor(mockExecCommand(t, expectedCommand, "", true))
	defer utils.SetCommandExecutor(originalExecutor)

	err := shutdown(connectName)

	// ASSERT
	if err == nil {
		t.Fatalf("shutdown() was expected to return an error, but it returned nil")
	}
}

func TestCheckConnection_Connected(t *testing.T) {
	t.Helper()
	// ARRANGE
	expectedVpnName := "vpn0"
	expectedCommand := []string{"wg", "show", "interfaces"}

	// ACT
	originalExecutor := utils.SetCommandExecutor(mockExecCommand(t, expectedCommand, expectedVpnName, false))
	defer utils.SetCommandExecutor(originalExecutor)

	vpnName, err := checkConnection()

	// ASSERT
	if err != nil {
		t.Fatalf("checkConnection() returned an unexpected error: %v", err)
	}
	if vpnName != expectedVpnName {
		t.Errorf("expected vpn name '%s', got '%s'", expectedVpnName, vpnName)
	}
}

func TestCheckConnection_NotConnected(t *testing.T) {
	t.Helper()
	// ARRANGE
	expectedCommand := []string{"wg", "show", "interfaces"}

	// ACT
	originalExecutor := utils.SetCommandExecutor(mockExecCommand(t, expectedCommand, "", false))
	defer utils.SetCommandExecutor(originalExecutor)

	vpnName, err := checkConnection()

	// ASSERT
	if err != nil {
		t.Fatalf("checkConnection() returned an unexpected error: %v", err)
	}
	if vpnName != "" {
		t.Errorf("expected empty vpn name, got '%s'", vpnName)
	}
}

func TestCheckConnection_ExecError(t *testing.T) {
	t.Helper()
	// ARRANGE
	expectedCommand := []string{"wg", "show", "interfaces"}

	// ACT
	originalExecutor := utils.SetCommandExecutor(mockExecCommand(t, expectedCommand, "", true))
	defer utils.SetCommandExecutor(originalExecutor)

	vpnName, err := checkConnection()

	// ASSERT
	if err == nil {
		t.Fatalf("checkConnection() was expected to return an error, but it returned nil")
	}
	if vpnName != "" {
		t.Errorf("expected empty vpn name on error, got '%s'", vpnName)
	}
}
