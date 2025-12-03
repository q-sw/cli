package k8s

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/bubbles/list"
	"github.com/q-sw/cli/internal/utils"
	"github.com/spf13/viper"
)

func TestSwitchContext_Success_NoContextNameProvided(t *testing.T) {
	t.Helper()
	// ARRANGE
	fakeHomeDir := t.TempDir()
	fakeKubeConfigDir := t.TempDir()
	selectedContext := "test-context"
	dummyContent := []byte("apiVersion: v1")

	viper.Set("kubeConfigPath", fakeKubeConfigDir)

	// Mock dependencies
	originalFetch := SetFetchFilesFunc(func(s string) ([]list.Item, error) {
		return []list.Item{utils.ListItem(selectedContext)}, nil
	})
	defer SetFetchFilesFunc(originalFetch)

	originalList := SetListSelectorFunc(func(i []list.Item) string {
		return selectedContext
	})
	defer SetListSelectorFunc(originalList)

	originalRead := SetReadFileFunc(func(s string) ([]byte, error) {
		return dummyContent, nil
	})
	defer SetReadFileFunc(originalRead)

	originalHome := SetUserHomeDirFunc(func() (string, error) {
		return fakeHomeDir, nil
	})
	defer SetUserHomeDirFunc(originalHome)

	var capturedPath string
	var capturedContent []byte
	originalWrite := SetWriteFileFunc(func(path string, content []byte, mode os.FileMode) error {
		capturedPath = path
		capturedContent = content
		return nil
	})
	defer SetWriteFileFunc(originalWrite)

	// ACT
	choice, err := SwitchContext("")

	// ASSERT
	if err != nil {
		t.Fatalf("SwitchContext() returned an unexpected error: %v", err)
	}
	if choice != selectedContext {
		t.Errorf("expected choice '%s', got '%s'", selectedContext, choice)
	}
	expectedPath := filepath.Join(fakeHomeDir, ".kube", "config")
	if capturedPath != expectedPath {
		t.Errorf("expected write to path '%s', got '%s'", expectedPath, capturedPath)
	}
	if string(capturedContent) != string(dummyContent) {
		t.Errorf("expected content '%s', got '%s'", string(dummyContent), string(capturedContent))
	}
}

func TestSwitchContext_UserAbortedSelection(t *testing.T) {
	t.Helper()
	// ARRANGE
	viper.Set("kubeConfigPath", t.TempDir())
	originalFetch := SetFetchFilesFunc(func(s string) ([]list.Item, error) {
		return []list.Item{utils.ListItem("dummy-context")}, nil
	})
	defer SetFetchFilesFunc(originalFetch)

	originalList := SetListSelectorFunc(func(i []list.Item) string {
		return "" // Simulate user abort
	})
	defer SetListSelectorFunc(originalList)

	// ACT
	choice, err := SwitchContext("")

	// ASSERT
	if err != nil {
		t.Fatalf("SwitchContext() returned an unexpected error: %v", err)
	}
	if choice != "" {
		t.Errorf("expected empty choice for user abort, got '%s'", choice)
	}
}

func TestSwitchContext_NoContextsFound(t *testing.T) {
	t.Helper()
	// ARRANGE
	viper.Set("kubeConfigPath", t.TempDir())
	originalFetch := SetFetchFilesFunc(func(s string) ([]list.Item, error) {
		return []list.Item{}, nil // No contexts found
	})
	defer SetFetchFilesFunc(originalFetch)

	// ACT
	_, err := SwitchContext("")

	// ASSERT
	if err == nil {
		t.Fatal("SwitchContext() was expected to return an error, but returned nil")
	}
}

func TestSwitchContext_WriteFileError(t *testing.T) {
	t.Helper()
	// ARRANGE
	contextName := "my-context"
	expectedError := errors.New("permission denied")

	originalRead := SetReadFileFunc(func(s string) ([]byte, error) { return []byte("data"), nil })
	defer SetReadFileFunc(originalRead)
	originalHome := SetUserHomeDirFunc(func() (string, error) { return "/fake/home", nil })
	defer SetUserHomeDirFunc(originalHome)
	originalWrite := SetWriteFileFunc(func(path string, content []byte, mode os.FileMode) error {
		return expectedError
	})
	defer SetWriteFileFunc(originalWrite)

	// ACT
	_, err := SwitchContext(contextName)

	// ASSERT
	if err == nil {
		t.Fatal("SwitchContext() was expected to return an error, but returned nil")
	}
	if !errors.Is(err, expectedError) {
		t.Errorf("expected error '%v', got '%v'", expectedError, err)
	}
}
