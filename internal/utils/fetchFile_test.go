package utils

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestFetchFiles_Success(t *testing.T) {
	// ARRANGE
	// 1. Create a temporary directory for the test.
	tempDir := t.TempDir()

	// 2. Create some fake files in the temporary directory.
	fakeFiles := []string{"file1.txt", "file2.conf", "another_file"}
	for _, f := range fakeFiles {
		err := os.WriteFile(filepath.Join(tempDir, f), []byte("test"), 0666)
		if err != nil {
			t.Fatalf("Failed to create fake file: %v", err)
		}
	}

	// 3. Configure viper to point to our temporary directory.
	configKey := "my-test-path"
	viper.Set(configKey, tempDir)

	// ACT
	items, err := FetchFiles(configKey)

	// ASSERT
	if err != nil {
		t.Fatalf("FetchFiles() returned an unexpected error: %v", err)
	}

	if len(items) != len(fakeFiles) {
		t.Fatalf("expected %d files, got %d", len(fakeFiles), len(items))
	}

	foundFiles := make(map[string]bool)
	for _, item := range items {
		// Cast the list.Item back to our concrete type ListItem.
		listItem, ok := item.(ListItem)
		if !ok {
			t.Fatalf("Item is not of type ListItem")
		}
		// The value is the string itself.
		foundFiles[string(listItem)] = true
	}

	for _, expectedFile := range fakeFiles {
		if !foundFiles[expectedFile] {
			t.Errorf("expected file '%s' was not found in the result", expectedFile)
		}
	}
}

func TestFetchFiles_ConfigNotSet(t *testing.T) {
	// ARRANGE
	configKey := "a-key-that-does-not-exist"
	viper.Set(configKey, nil) // Explicitly set to nil to ensure it's not set

	// ACT
	_, err := FetchFiles(configKey)

	// ASSERT
	if err == nil {
		t.Fatal("FetchFiles() was expected to return an error, but it returned nil")
	}
}

func TestFetchFiles_DirectoryNotFound(t *testing.T) {
	// ARRANGE
	configKey := "a-path-that-does-not-exist"
	viper.Set(configKey, "/path/to/a/very/unlikely/dir/that/does/not/exist")

	// ACT
	_, err := FetchFiles(configKey)

	// ASSERT
	if err == nil {
		t.Fatal("FetchFiles() was expected to return an error, but it returned nil")
	}
}
