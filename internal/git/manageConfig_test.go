package git

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/bubbles/list"
	"github.com/spf13/viper"
)

func setupGitConfigTestEnv(t *testing.T) (homeDir, configDir string) {
	t.Helper()
	homeDir = t.TempDir()
	configDir = t.TempDir()

	t.Setenv("HOME", homeDir)
	viper.Set("gitConfigPath", configDir)

	if err := os.WriteFile(filepath.Join(configDir, "work"), []byte("[user]\n\tname = Work\n"), 0644); err != nil {
		t.Fatalf("failed to create work gitconfig: %v", err)
	}
	if err := os.WriteFile(filepath.Join(configDir, "perso"), []byte("[user]\n\tname = Perso\n"), 0644); err != nil {
		t.Fatalf("failed to create perso gitconfig: %v", err)
	}
	if err := os.WriteFile(filepath.Join(homeDir, ".gitconfig"), []byte("old"), 0644); err != nil {
		t.Fatalf("failed to create initial .gitconfig: %v", err)
	}

	return homeDir, configDir
}

func TestSwitchConfig_WithName(t *testing.T) {
	homeDir, configDir := setupGitConfigTestEnv(t)

	if err := SwitchConfig("work"); err != nil {
		t.Fatalf("SwitchConfig() returned unexpected error: %v", err)
	}

	target, err := os.Readlink(filepath.Join(homeDir, ".gitconfig"))
	if err != nil {
		t.Fatalf("expected symlink at ~/.gitconfig, got error: %v", err)
	}
	expectedTarget := filepath.Join(configDir, "work")
	if target != expectedTarget {
		t.Errorf("expected symlink target %q, got %q", expectedTarget, target)
	}
}

func TestSwitchConfig_InteractiveSelection(t *testing.T) {
	homeDir, configDir := setupGitConfigTestEnv(t)

	origList := SetListSelectorFunc(func(items []list.Item) string {
		return "perso"
	})
	defer SetListSelectorFunc(origList)

	if err := SwitchConfig(""); err != nil {
		t.Fatalf("SwitchConfig() returned unexpected error: %v", err)
	}

	target, err := os.Readlink(filepath.Join(homeDir, ".gitconfig"))
	if err != nil {
		t.Fatalf("expected symlink at ~/.gitconfig, got error: %v", err)
	}
	expectedTarget := filepath.Join(configDir, "perso")
	if target != expectedTarget {
		t.Errorf("expected symlink target %q, got %q", expectedTarget, target)
	}
}

func TestSwitchConfig_MissingConfigPath(t *testing.T) {
	viper.Set("gitConfigPath", "")
	if err := SwitchConfig("work"); err == nil {
		t.Fatal("expected error when gitConfigPath is empty, got nil")
	}
}

func TestSwitchConfig_MissingExistingGitconfig(t *testing.T) {
	homeDir := t.TempDir()
	configDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	viper.Set("gitConfigPath", configDir)

	if err := os.WriteFile(filepath.Join(configDir, "work"), []byte("[user]\n"), 0644); err != nil {
		t.Fatalf("failed to create config: %v", err)
	}

	// ~/.gitconfig does not exist, os.Remove returns an error
	if err := SwitchConfig("work"); err == nil {
		t.Fatal("expected error when ~/.gitconfig does not exist, got nil")
	}
}

func TestGetCurrentConfig_Success(t *testing.T) {
	homeDir, configDir := setupGitConfigTestEnv(t)
	if err := SwitchConfig("work"); err != nil {
		t.Fatalf("SwitchConfig() failed: %v", err)
	}

	got, err := GetCurrentConfig()
	if err != nil {
		t.Fatalf("GetCurrentConfig() returned unexpected error: %v", err)
	}
	if got != "work" {
		t.Errorf("expected 'work', got %q (home=%s, config=%s)", got, homeDir, configDir)
	}
}

func TestGetCurrentConfig_NotASymlink(t *testing.T) {
	setupGitConfigTestEnv(t)

	// ~/.gitconfig is a regular file, not a symlink
	if _, err := GetCurrentConfig(); err == nil {
		t.Fatal("expected error when ~/.gitconfig is not a symlink, got nil")
	}
}
