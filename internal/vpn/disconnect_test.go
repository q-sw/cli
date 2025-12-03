package vpn

import (
	"path/filepath"
	"testing"

	"github.com/q-sw/cli/internal/utils"
	"github.com/spf13/viper"
)

func TestDisconnect_Success(t *testing.T) {
	t.Helper()
	// ARRANGE
	fakeVpnPath := "/fake/path"
	activeVpn := "vpn-active"
	viper.Set("vpnConfigPath", fakeVpnPath)

	calls := []execCall{
		{expectedCommand: []string{"wg", "show", "interfaces"}, output: activeVpn, shouldFail: false},
		{expectedCommand: []string{"wg-quick", "down", filepath.Join(fakeVpnPath, activeVpn+".conf")}, output: "", shouldFail: false},
	}
	originalExecutor := utils.SetCommandExecutor(mockSequencedExecCommand(t, calls))
	defer utils.SetCommandExecutor(originalExecutor)

	// ACT
	disconnectedVpn, err := Disconnect()

	// ASSERT
	if err != nil {
		t.Fatalf("Disconnect() returned an unexpected error: %v", err)
	}
	if disconnectedVpn != activeVpn {
		t.Errorf("expected disconnected vpn '%s', got '%s'", activeVpn, disconnectedVpn)
	}
}

func TestDisconnect_NoActiveConnection(t *testing.T) {
	t.Helper()
	// ARRANGE
	calls := []execCall{
		{expectedCommand: []string{"wg", "show", "interfaces"}, output: "", shouldFail: false},
		// No second call is expected
	}
	originalExecutor := utils.SetCommandExecutor(mockSequencedExecCommand(t, calls))
	defer utils.SetCommandExecutor(originalExecutor)

	// ACT
	disconnectedVpn, err := Disconnect()

	// ASSERT
	if err != nil {
		t.Fatalf("Disconnect() returned an unexpected error: %v", err)
	}
	if disconnectedVpn != "" {
		t.Errorf("expected empty string for disconnected vpn, got '%s'", disconnectedVpn)
	}
}

func TestDisconnect_CheckConnectionFails(t *testing.T) {
	t.Helper()
	// ARRANGE
	calls := []execCall{
		{expectedCommand: []string{"wg", "show", "interfaces"}, output: "", shouldFail: true},
	}
	originalExecutor := utils.SetCommandExecutor(mockSequencedExecCommand(t, calls))
	defer utils.SetCommandExecutor(originalExecutor)

	// ACT
	_, err := Disconnect()

	// ASSERT
	if err == nil {
		t.Fatal("Disconnect() was expected to return an error, but it returned nil")
	}
}

func TestDisconnect_ShutdownFails(t *testing.T) {
	t.Helper()
	// ARRANGE
	fakeVpnPath := "/fake/path/shutdownfail"
	activeVpn := "vpn-shutdown-fail"
	viper.Set("vpnConfigPath", fakeVpnPath)

	calls := []execCall{
		{expectedCommand: []string{"wg", "show", "interfaces"}, output: activeVpn, shouldFail: false},
		{expectedCommand: []string{"wg-quick", "down", filepath.Join(fakeVpnPath, activeVpn+".conf")}, output: "", shouldFail: true},
	}
	originalExecutor := utils.SetCommandExecutor(mockSequencedExecCommand(t, calls))
	defer utils.SetCommandExecutor(originalExecutor)

	// ACT
	_, err := Disconnect()

	// ASSERT
	if err == nil {
		t.Fatal("Disconnect() was expected to return an error, but it returned nil")
	}
}
