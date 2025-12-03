package utils

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"reflect"
	"testing"
)

// mockExecCommand returns a function that implements the commandExecutor signature.
// It verifies the command and arguments, and sets environment variables
// for TestHelperProcess to control its behavior (output and exit code).
func mockExecCommand(t *testing.T, expectedCommand []string, output string, shouldFail bool) func(string, ...string) *exec.Cmd {
	return func(command string, args ...string) *exec.Cmd {
		gotCommand := append([]string{command}, args...)

		if !reflect.DeepEqual(gotCommand, expectedCommand) {
			t.Errorf("expected command '%v', got '%v'", expectedCommand, gotCommand)
		}

		cmd := exec.Command(os.Args[0], "-test.run=TestExecHelperProcess")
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

// TestExecHelperProcess is the helper process for tests in this file.
func TestExecHelperProcess(t *testing.T) {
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

func TestExec_Success(t *testing.T) {
	t.Helper()
	// ARRANGE
	expectedOutput := "hello world"
	expectedCommand := []string{"echo", "hello world"}

	originalExecutor := SetCommandExecutor(mockExecCommand(t, expectedCommand, expectedOutput, false))
	defer SetCommandExecutor(originalExecutor)

	// ACT
	output, err := Exec("echo", "hello world")

	// ASSERT
	if err != nil {
		t.Fatalf("Exec() returned an unexpected error: %v", err)
	}
	if output != expectedOutput {
		t.Errorf("expected output '%s', got '%s'", expectedOutput, output)
	}
}

func TestExec_Failure(t *testing.T) {
	t.Helper()
	// ARRANGE
	expectedCommand := []string{"false"}

	originalExecutor := SetCommandExecutor(mockExecCommand(t, expectedCommand, "", true))
	defer SetCommandExecutor(originalExecutor)

	// ACT
	output, err := Exec("false")

	// ASSERT
	if err == nil {
		t.Fatal("Exec() was expected to return an error, but it returned nil")
	}
	if output != "" {
		t.Errorf("expected empty output on failure, got '%s'", output)
	}
}

func TestExecV_Success(t *testing.T) {
	t.Helper()
	// ARRANGE
	expectedCommand := []string{"true"}

	originalExecutor := SetCommandExecutor(mockExecCommand(t, expectedCommand, "", false))
	defer SetCommandExecutor(originalExecutor)

	// ACT
	err := ExecV("true")

	// ASSERT
	if err != nil {
		t.Fatalf("ExecV() returned an unexpected error: %v", err)
	}
}

func TestExecV_Failure(t *testing.T) {
	t.Helper()
	// ARRANGE
	expectedCommand := []string{"false"}

	originalExecutor := SetCommandExecutor(mockExecCommand(t, expectedCommand, "", true))
	defer SetCommandExecutor(originalExecutor)

	// ACT
	err := ExecV("false")

	// ASSERT
	if err == nil {
		t.Fatal("ExecV() was expected to return an error, but it returned nil")
	}
}
