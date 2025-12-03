package vpn

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/q-sw/cli/internal/utils"
	"github.com/spf13/viper"
)

// mockExecCommand is a helper that replaces the real exec.Command.
// It returns a function that captures the command and arguments that were supposed to be executed
// and compares them against an expected command.
func mockExecCommand(t *testing.T, expectedCommand []string, shouldFail bool) func(string, ...string) *exec.Cmd {
	return func(command string, args ...string) *exec.Cmd {
		gotCommand := append([]string{command}, args...)

		if !reflect.DeepEqual(gotCommand, expectedCommand) {
			t.Errorf("expected command '%v', got '%v'", expectedCommand, gotCommand)
		}

		// This is a standard way to mock exec.Command in Go tests.
		// We return a command that calls a test helper process.
		// The helper process (TestHelperProcess) can be programmed to exit with a 0 or 1 status code.
		cmd := exec.Command(os.Args[0], "-test.run=TestHelperProcess")
		env := []string{"GO_WANT_HELPER_PROCESS=1"}
		if shouldFail {
			env = append(env, "GO_WANT_HELPER_PROCESS_EXIT_CODE=1")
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
	// Replace the command executor with our mock.
	// The mock will check if the correct command is called.
	// It is programmed NOT to fail.
	originalExecutor := utils.SetCommandExecutor(mockExecCommand(t, expectedCommand, false))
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
	// Replace the command executor with our mock, this time programmed TO FAIL.
	originalExecutor := utils.SetCommandExecutor(mockExecCommand(t, expectedCommand, true))
	defer utils.SetCommandExecutor(originalExecutor)

	err := shutdown(connectName)

	// ASSERT
	if err == nil {
		t.Fatalf("shutdown() was expected to return an error, but it returned nil")
	}
}
