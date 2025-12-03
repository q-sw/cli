package utils

import (
	"testing"
)

func TestGetHomeDir(t *testing.T) {
	// ARRANGE
	// Define a fake home directory path.
	fakeHome := "/a/fake/home/directory"

	// Set the HOME environment variable for the duration of this test.
	// t.Setenv automatically restores the original value when the test completes.
	t.Setenv("HOME", fakeHome)

	// ACT
	homeDir, err := GetHomeDir()

	// ASSERT
	if err != nil {
		t.Fatalf("GetHomeDir() returned an unexpected error: %v", err)
	}

	if homeDir != fakeHome {
		t.Errorf("expected home directory '%s', got '%s'", fakeHome, homeDir)
	}
}
