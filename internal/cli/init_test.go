package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitConfig_Success_NoPathProvided(t *testing.T) {
	t.Helper()
	// ARRANGE
	// Create a temporary directory to serve as the fake home directory.
	// This will be cleaned up automatically by t.TempDir().
	fakeHomeDir := t.TempDir()
	expectedConfigDir := filepath.Join(fakeHomeDir, ".config")
	expectedConfigPath := filepath.Join(expectedConfigDir, "cliconfig.yaml")
	expectedContentSubstring := "mainPath: " + fakeHomeDir // Based on template

	// Ensure the config directory exists
	err := os.MkdirAll(expectedConfigDir, 0755)
	if err != nil {
		t.Fatalf("failed to create fake config dir: %v", err)
	}

	// Mock utils.GetHomeDir to return our fake home directory.
	originalUserHomeDirFunc := SetUserHomeDirFunc(func() (string, error) { return fakeHomeDir, nil })
	defer SetUserHomeDirFunc(originalUserHomeDirFunc)

	// ACT
	statusMsg, err := InitConfig("")

	// ASSERT
	if err != nil {
		t.Fatalf("InitConfig() returned an unexpected error: %v", err)
	}
	if statusMsg != "Config created successfully" {
		t.Errorf("expected status 'Config created successfully', got '%s'", statusMsg)
	}

	// Verify the file was created.
	if _, err := os.Stat(expectedConfigPath); os.IsNotExist(err) {
		t.Errorf("config file was not created at '%s'", expectedConfigPath)
	}

	// Verify the content of the created file.
	content, err := os.ReadFile(expectedConfigPath)
	if err != nil {
		t.Fatalf("error reading created config file: %v", err)
	}
	if !strings.Contains(string(content), expectedContentSubstring) {
		t.Errorf("expected content to contain '%s', but got '%s'", expectedContentSubstring, string(content))
	}
}

func TestInitConfig_Success_WithPathProvided(t *testing.T) {
	t.Helper()
	// ARRANGE
	// Create a temporary directory to serve as the provided path.
	fakeProvidedPath := t.TempDir()
	expectedConfigPath := filepath.Join(fakeProvidedPath, "cliconfig.yaml")
	expectedContentSubstring := "mainPath: " + fakeProvidedPath // Based on template (InitConfig uses 'path' as homedir if provided)

	// We don't need to mock userHomeDirFunc as 'path' is provided.

	// ACT
	statusMsg, err := InitConfig(fakeProvidedPath)

	// ASSERT
	if err != nil {
		t.Fatalf("InitConfig() returned an unexpected error: %v", err)
	}
	if statusMsg != "Config created successfully" {
		t.Errorf("expected status 'Config created successfully', got '%s'", statusMsg)
	}

	// Verify the file was created.
	if _, err := os.Stat(expectedConfigPath); os.IsNotExist(err) {
		t.Errorf("config file was not created at '%s'", expectedConfigPath)
	}

	// Verify the content of the created file.
	content, err := os.ReadFile(expectedConfigPath)
	if err != nil {
		t.Fatalf("error reading created config file: %v", err)
	}
	if !strings.Contains(string(content), expectedContentSubstring) {
		t.Errorf("expected content to contain '%s', but got '%s'", expectedContentSubstring, string(content))
	}
}

func TestInitConfig_FileAlreadyExists(t *testing.T) {
	t.Helper()
	// ARRANGE
	fakeHomeDir := t.TempDir()
	expectedConfigDir := filepath.Join(fakeHomeDir, ".config")
	expectedConfigPath := filepath.Join(expectedConfigDir, "cliconfig.yaml")

	// Ensure the config directory exists
	err := os.MkdirAll(expectedConfigDir, 0755)
	if err != nil {
		t.Fatalf("failed to create fake config dir: %v", err)
	}
	// Create the dummy config file to simulate it already existing.
	err = os.WriteFile(expectedConfigPath, []byte("existing_content"), 0644)
	if err != nil {
		t.Fatalf("failed to create fake existing config file: %v", err)
	}

	// Mock utils.GetHomeDir to return our fake home directory.
	originalUserHomeDirFunc := SetUserHomeDirFunc(func() (string, error) { return fakeHomeDir, nil })
	defer SetUserHomeDirFunc(originalUserHomeDirFunc)

	// ACT
	statusMsg, err := InitConfig("")

	// ASSERT
	if err != nil {
		t.Fatalf("InitConfig() returned an unexpected error: %v", err)
	}
	if statusMsg != "Config file already exists" {
		t.Errorf("expected status 'Config file already exists', got '%s'", statusMsg)
	}

	// Verify the content was NOT overwritten (remains "existing_content").
	content, err := os.ReadFile(expectedConfigPath)
	if err != nil {
		t.Fatalf("error reading config file: %v", err)
	}
	if string(content) != "existing_content" {
		t.Errorf("expected existing content to remain, but it was changed to '%s'", string(content))
	}
}

func TestInitConfig_GetHomeDirError(t *testing.T) {
	t.Helper()
	// ARRANGE
	expectedError := errors.New("mocked home dir error")

	// Mock utils.GetHomeDir to return an error.
	originalUserHomeDirFunc := SetUserHomeDirFunc(func() (string, error) { return "", expectedError })
	defer SetUserHomeDirFunc(originalUserHomeDirFunc)

	// ACT
	_, err := InitConfig("")

	// ASSERT
	if err == nil {
		t.Fatal("InitConfig() was expected to return an error, but it returned nil")
	}
	if !strings.Contains(err.Error(), expectedError.Error()) {
		t.Errorf("expected error to contain '%s', got '%s'", expectedError.Error(), err.Error())
	}
}

func TestInitConfig_CreateFileError(t *testing.T) {
	t.Helper()
	t.Skip("Skipping TestInitConfig_CreateFileError due to complexities in mocking os.Create for permission errors in a cross-platform way without advanced filesystem mocking libraries.")
}
