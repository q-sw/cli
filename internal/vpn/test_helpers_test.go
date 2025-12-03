package vpn

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"reflect"
	"sync"
	"testing"
)

// mockExecCommand returns a function that implements the utils.commandExecutor signature.
// This is a generic helper for all tests in the vpn package.
func mockExecCommand(t *testing.T, expectedCommand []string, output string, shouldFail bool) func(string, ...string) *exec.Cmd {
	return func(command string, args ...string) *exec.Cmd {
		gotCommand := append([]string{command}, args...)

		if !reflect.DeepEqual(gotCommand, expectedCommand) {
			t.Errorf("expected command '%v', got '%v'", expectedCommand, gotCommand)
		}

		cmd := exec.Command(os.Args[0], "-test.run=TestVpnHelperProcess")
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

// TestVpnHelperProcess is the single helper process for all tests in the vpn package.
func TestVpnHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}
	if output := os.Getenv("GO_WANT_HELPER_PROCESS_STDOUT"); output != "" {
		_, _ = io.WriteString(os.Stdout, output)
	}
	if os.Getenv("GO_WANT_HELPER_PROCESS_EXIT_CODE") == "1" {
		fmt.Fprintf(os.Stderr, "forced error for testing")
		os.Exit(1)
	}
	os.Exit(0)
}

type execCall struct {
	expectedCommand []string
	output          string
	shouldFail      bool
}

// mockSequencedExecCommand returns a mock executor that expects a sequence of calls.
func mockSequencedExecCommand(t *testing.T, calls []execCall) func(string, ...string) *exec.Cmd {
	var mu sync.Mutex
	callIndex := 0

	return func(command string, args ...string) *exec.Cmd {
		mu.Lock()
		defer mu.Unlock()

		if callIndex >= len(calls) {
			t.Fatalf("unexpected call to exec.Command: %s %v (expected only %d calls)", command, args, len(calls))
		}

		currentCall := calls[callIndex]
		callIndex++

		return mockExecCommand(t, currentCall.expectedCommand, currentCall.output, currentCall.shouldFail)(command, args...)
	}
}
