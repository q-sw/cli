package utils

import (
	"os/exec"
)

var commandExecutor = exec.Command

// Exec runs a command and captures its standard output.
// It returns the output as a string and an error if the command fails.
func Exec(c string, args ...string) (string, error) {
	cmd := commandExecutor(c, args...)
	stdout, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(stdout), nil
}

// SetCommandExecutor allows replacing the command executor for testing purposes.
// It returns the original executor so it can be restored after the test.
func SetCommandExecutor(executor func(string, ...string) *exec.Cmd) func(string, ...string) *exec.Cmd {
	original := commandExecutor
	commandExecutor = executor
	return original
}

// ExecV runs a command for its side effects, without capturing its output.
// The command's output is printed directly to the terminal.
// It returns an error if the command fails.
func ExecV(c string, args ...string) error {
	cmd := commandExecutor(c, args...)
	err := cmd.Run()
	if err != nil {
		return err
	}
	return nil
}
