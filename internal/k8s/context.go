package k8s

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/bubbles/list"
	"github.com/q-sw/cli/internal/utils"
	"github.com/spf13/viper"
)

// --- Mockable functions for testing ---
var (
	fetchFilesFunc   = utils.FetchFiles
	listSelectorFunc = utils.List
	readFileFunc     = os.ReadFile
	userHomeDirFunc  = utils.GetHomeDir
	writeFileFunc    = os.WriteFile
)

// --- Setters for testing ---
func SetFetchFilesFunc(f func(string) ([]list.Item, error)) func(string) ([]list.Item, error) {
	original := fetchFilesFunc
	fetchFilesFunc = f
	return original
}

func SetListSelectorFunc(f func([]list.Item) string) func([]list.Item) string {
	original := listSelectorFunc
	listSelectorFunc = f
	return original
}

func SetReadFileFunc(f func(string) ([]byte, error)) func(string) ([]byte, error) {
	original := readFileFunc
	readFileFunc = f
	return original
}

func SetUserHomeDirFunc(f func() (string, error)) func() (string, error) {
	original := userHomeDirFunc
	userHomeDirFunc = f
	return original
}

func SetWriteFileFunc(f func(string, []byte, os.FileMode) error) func(string, []byte, os.FileMode) error {
	original := writeFileFunc
	writeFileFunc = f
	return original
}

func SwitchContext(contextName string) (string, error) {
	configPath := viper.GetString("kubeConfigPath")
	var choice string

	if contextName == "" {
		configs, err := fetchFilesFunc("kubeConfigPath")
		if err != nil {
			return "", err
		}
		if len(configs) == 0 {
			return "", fmt.Errorf("no Kubernetes contexts found in %s", configPath)
		}
		choice = listSelectorFunc(configs)
	} else {
		choice = contextName
	}

	if choice == "" {
		// User aborted the selection from TUI
		return "", nil
	}

	fullPath := filepath.Join(configPath, choice)
	content, err := readFileFunc(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("kubernetes context file '%s' not found", choice)
		}
		return "", fmt.Errorf("error reading file '%s': %w", choice, err)
	}

	home, err := userHomeDirFunc()
	if err != nil {
		return "", fmt.Errorf("could not get user home directory: %w", err)
	}

	kubeConfigPath := filepath.Join(home, ".kube", "config")
	err = writeFileFunc(kubeConfigPath, content, 0644)
	if err != nil {
		return "", fmt.Errorf("error writing kubeconfig file: %w", err)
	}

	return choice, nil
}
