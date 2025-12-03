package vpn

import (
	"path/filepath"
	"testing"

	"github.com/charmbracelet/bubbles/list"
	"github.com/q-sw/cli/internal/utils"
	"github.com/spf13/viper"
)

func TestConnect_SuccessNewConnectionNoActive(t *testing.T) {
	t.Helper()
	// ARRANGE
	fakeVpnPath := t.TempDir()
	selectedVpn := "new-vpn.conf"
	viper.Set("vpnConfigPath", fakeVpnPath)

	// Mock the TUI list selector
	// Mock FetchFiles to return a non-empty list
	originalFetchFiles := SetFetchFilesFunc(func(configPath string) ([]list.Item, error) {
		return []list.Item{utils.ListItem("dummy.conf")}, nil
	})
	defer SetFetchFilesFunc(originalFetchFiles)

	// Mock the TUI list selector
	originalListSelector := SetListSelector(func(items []list.Item) string {
		return selectedVpn
	})
	defer SetListSelector(originalListSelector)

	// Mock the command executor
	calls := []execCall{
		{expectedCommand: []string{"wg", "show", "interfaces"}, output: "", shouldFail: false},
		{expectedCommand: []string{"wg-quick", "up", filepath.Join(fakeVpnPath, selectedVpn)}, output: "", shouldFail: false},
	}
	originalExecutor := utils.SetCommandExecutor(mockSequencedExecCommand(t, calls))
	defer utils.SetCommandExecutor(originalExecutor)

	// ACT
	connectedVpn, err := Connect("") // No connection name, so TUI is triggered

	// ASSERT
	if err != nil {
		t.Fatalf("Connect() returned an unexpected error: %v", err)
	}
	if connectedVpn != selectedVpn {
		t.Errorf("expected connected vpn '%s', got '%s'", selectedVpn, connectedVpn)
	}
}

func TestConnect_SuccessNewConnectionExistingActive(t *testing.T) {
	t.Helper()
	// ARRANGE
	fakeVpnPath := t.TempDir()
	activeVpn := "old-vpn"
	selectedVpn := "new-vpn.conf"
	viper.Set("vpnConfigPath", fakeVpnPath)

	// Mock FetchFiles to return a non-empty list
	originalFetchFiles := SetFetchFilesFunc(func(configPath string) ([]list.Item, error) {
		return []list.Item{utils.ListItem("dummy.conf")}, nil
	})
	defer SetFetchFilesFunc(originalFetchFiles)

	// Mock the TUI list selector
	originalListSelector := SetListSelector(func(items []list.Item) string {
		return selectedVpn
	})
	defer SetListSelector(originalListSelector)

	calls := []execCall{
		{expectedCommand: []string{"wg", "show", "interfaces"}, output: activeVpn, shouldFail: false},
		{expectedCommand: []string{"wg-quick", "down", filepath.Join(fakeVpnPath, activeVpn+".conf")}, output: "", shouldFail: false},
		{expectedCommand: []string{"wg-quick", "up", filepath.Join(fakeVpnPath, selectedVpn)}, output: "", shouldFail: false},
	}
	originalExecutor := utils.SetCommandExecutor(mockSequencedExecCommand(t, calls))
	defer utils.SetCommandExecutor(originalExecutor)

	// ACT
	connectedVpn, err := Connect("")

	// ASSERT
	if err != nil {
		t.Fatalf("Connect() returned an unexpected error: %v", err)
	}
	if connectedVpn != selectedVpn {
		t.Errorf("expected connected vpn '%s', got '%s'", selectedVpn, connectedVpn)
	}
}

func TestConnect_AlreadyConnected(t *testing.T) {
	t.Helper()
	// ARRANGE
	activeVpn := "my-vpn"
	selectedVpn := "my-vpn.conf"

	// Mock FetchFiles to return a non-empty list
	originalFetchFiles := SetFetchFilesFunc(func(configPath string) ([]list.Item, error) {
		return []list.Item{utils.ListItem("dummy.conf")}, nil
	})
	defer SetFetchFilesFunc(originalFetchFiles)

	// Mock the TUI list selector
	originalListSelector := SetListSelector(func(items []list.Item) string {
		return selectedVpn
	})
	defer SetListSelector(originalListSelector)

	calls := []execCall{
		{expectedCommand: []string{"wg", "show", "interfaces"}, output: activeVpn, shouldFail: false},
	}
	originalExecutor := utils.SetCommandExecutor(mockSequencedExecCommand(t, calls))
	defer utils.SetCommandExecutor(originalExecutor)

	// ACT
	_, err := Connect("")

	// ASSERT
	if err == nil {
		t.Fatal("Connect() was expected to return an 'already connected' error, but it returned nil")
	}
}

func TestConnect_UserAbortedSelection(t *testing.T) {
	t.Helper()
	// ARRANGE
	// Mock FetchFiles to return a non-empty list
	originalFetchFiles := SetFetchFilesFunc(func(configPath string) ([]list.Item, error) {
		return []list.Item{utils.ListItem("dummy.conf")}, nil
	})
	defer SetFetchFilesFunc(originalFetchFiles)

	// Mock the TUI list selector
	originalListSelector := SetListSelector(func(items []list.Item) string {
		return "" // Simulate user pressing 'q' or 'ctrl+c'
	})
	defer SetListSelector(originalListSelector)

	// No calls to exec are expected, so we don't need to mock it.

	// ACT
	connectedVpn, err := Connect("")

	// ASSERT
	if err != nil {
		t.Fatalf("Connect() returned an unexpected error for user abort: %v", err)
	}
	if connectedVpn != "" {
		t.Errorf("expected empty string for user abort, got '%s'", connectedVpn)
	}
}

func TestConnect_ShutdownFails(t *testing.T) {
	t.Helper()
	// ARRANGE
	fakeVpnPath := t.TempDir()
	activeVpn := "old-vpn"
	selectedVpn := "new-vpn.conf"
	viper.Set("vpnConfigPath", fakeVpnPath)

	// Mock FetchFiles to return a non-empty list
	originalFetchFiles := SetFetchFilesFunc(func(configPath string) ([]list.Item, error) {
		return []list.Item{utils.ListItem("dummy.conf")}, nil
	})
	defer SetFetchFilesFunc(originalFetchFiles)

	// Mock the TUI list selector
	originalListSelector := SetListSelector(func(items []list.Item) string { return selectedVpn })
	defer SetListSelector(originalListSelector)

	calls := []execCall{
		{expectedCommand: []string{"wg", "show", "interfaces"}, output: activeVpn, shouldFail: false},
		{expectedCommand: []string{"wg-quick", "down", filepath.Join(fakeVpnPath, activeVpn+".conf")}, output: "", shouldFail: true}, // Shutdown fails
	}
	originalExecutor := utils.SetCommandExecutor(mockSequencedExecCommand(t, calls))
	defer utils.SetCommandExecutor(originalExecutor)

	// ACT
	_, err := Connect("")

	// ASSERT
	if err == nil {
		t.Fatal("Connect() was expected to return an error when shutdown fails, but it returned nil")
	}
}

func TestConnect_ManualConnectionNameSucceeds(t *testing.T) {
	t.Helper()
	// ARRANGE
	fakeVpnPath := t.TempDir()
	connectionName := "manual-vpn"
	viper.Set("vpnConfigPath", fakeVpnPath)

	// No TUI interaction, so no need to mock listSelectorFunc

	calls := []execCall{
		{expectedCommand: []string{"wg", "show", "interfaces"}, output: "", shouldFail: false},
		{expectedCommand: []string{"wg-quick", "up", filepath.Join(fakeVpnPath, connectionName+".conf")}, output: "", shouldFail: false},
	}
	originalExecutor := utils.SetCommandExecutor(mockSequencedExecCommand(t, calls))
	defer utils.SetCommandExecutor(originalExecutor)

	// ACT
	connectedVpn, err := Connect(connectionName) // Pass connection name directly

	// ASSERT
	if err != nil {
		t.Fatalf("Connect() returned an unexpected error: %v", err)
	}
	if connectedVpn != connectionName+".conf" {
		t.Errorf("expected connected vpn '%s', got '%s'", connectionName+".conf", connectedVpn)
	}
}

func TestConnect_NoConfigFilesFound(t *testing.T) {
	t.Helper()
	// ARRANGE
	// Mock FetchFiles to return an empty list
	originalFetchFiles := SetFetchFilesFunc(func(configPath string) ([]list.Item, error) {
		return []list.Item{}, nil
	})
	defer SetFetchFilesFunc(originalFetchFiles)

	// ACT
	_, err := Connect("")

	// ASSERT
	if err == nil {
		t.Fatal("Connect() was expected to return an error when no config files are found, but it returned nil")
	}
}
