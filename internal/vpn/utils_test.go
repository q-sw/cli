package vpn

import (
	"path/filepath"
	"testing"

	"github.com/q-sw/cli/internal/utils"
	"github.com/spf13/viper"
)

func TestShutdown_Success(t *testing.T) {
	t.Helper()
	// ARRANGE
	fakeVpnPath := "/fake/vpn/path"
	connectName := "my-test-vpn"
	viper.Set("vpnConfigPath", fakeVpnPath)

	expectedConfPath := filepath.Join(fakeVpnPath, connectName+".conf")
	expectedCommand := []string{"wg-quick", "down", expectedConfPath}

	// ACT
	originalExecutor := utils.SetCommandExecutor(mockExecCommand(t, expectedCommand, "", false))
	defer utils.SetCommandExecutor(originalExecutor) // Restore after the test.

	err := shutdown(connectName)

	// ASSERT
	if err != nil {
		t.Fatalf("shutdown() returned an unexpected error: %v", err)
	}
}

func TestShutdown_Failure(t *testing.T) {
	t.Helper()
	// ARRANGE
	fakeVpnPath := "/another/fake/path"
	connectName := "another-vpn"
	viper.Set("vpnConfigPath", fakeVpnPath)

	expectedConfPath := filepath.Join(fakeVpnPath, connectName+".conf")
	expectedCommand := []string{"wg-quick", "down", expectedConfPath}

	// ACT
	originalExecutor := utils.SetCommandExecutor(mockExecCommand(t, expectedCommand, "", true))
	defer utils.SetCommandExecutor(originalExecutor)

	err := shutdown(connectName)

	// ASSERT
	if err == nil {
		t.Fatalf("shutdown() was expected to return an error, but it returned nil")
	}
}

func TestCheckConnection_Connected(t *testing.T) {
	t.Helper()
	// ARRANGE
	expectedVpnName := "vpn0"
	expectedCommand := []string{"wg", "show", "interfaces"}

	// ACT
	originalExecutor := utils.SetCommandExecutor(mockExecCommand(t, expectedCommand, expectedVpnName, false))
	defer utils.SetCommandExecutor(originalExecutor)

	vpnName, err := checkConnection()

	// ASSERT
	if err != nil {
		t.Fatalf("checkConnection() returned an unexpected error: %v", err)
	}
	if vpnName != expectedVpnName {
		t.Errorf("expected vpn name '%s', got '%s'", expectedVpnName, vpnName)
	}
}

func TestCheckConnection_NotConnected(t *testing.T) {
	t.Helper()
	// ARRANGE
	expectedCommand := []string{"wg", "show", "interfaces"}

	// ACT
	originalExecutor := utils.SetCommandExecutor(mockExecCommand(t, expectedCommand, "", false))
	defer utils.SetCommandExecutor(originalExecutor)

	vpnName, err := checkConnection()

	// ASSERT
	if err != nil {
		t.Fatalf("checkConnection() returned an unexpected error: %v", err)
	}
	if vpnName != "" {
		t.Errorf("expected empty vpn name, got '%s'", vpnName)
	}
}

func TestCheckConnection_ExecError(t *testing.T) {
	t.Helper()
	// ARRANGE
	expectedCommand := []string{"wg", "show", "interfaces"}

	// ACT
	originalExecutor := utils.SetCommandExecutor(mockExecCommand(t, expectedCommand, "", true))
	defer utils.SetCommandExecutor(originalExecutor)

	vpnName, err := checkConnection()

	// ASSERT
	if err == nil {
		t.Fatalf("checkConnection() was expected to return an error, but it returned nil")
	}
	if vpnName != "" {
		t.Errorf("expected empty vpn name on error, got '%s'", vpnName)
	}
}
