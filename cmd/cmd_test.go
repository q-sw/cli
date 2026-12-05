package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
)

func findSubcommand(parent *cobra.Command, name string) *cobra.Command {
	for _, c := range parent.Commands() {
		if c.Name() == name {
			return c
		}
	}
	return nil
}

func TestCommandsRegistered(t *testing.T) {
	expectedTree := map[string][]string{
		"init":    {},
		"git":     {"switch-config", "get-config", "status"},
		"k8s":     {"context"},
		"project": {"init"},
		"vpn":     {"connect", "disconnect"},
	}

	for parentName, children := range expectedTree {
		parent := findSubcommand(cliCmd, parentName)
		if parent == nil {
			t.Errorf("expected top-level command %q to be registered", parentName)
			continue
		}
		for _, childName := range children {
			if findSubcommand(parent, childName) == nil {
				t.Errorf("expected subcommand %q under %q to be registered", childName, parentName)
			}
		}
	}

	if cliInitConfig.Flags().Lookup("path") == nil {
		t.Error("expected --path flag on init command")
	}
	if gitSwitch.Flags().Lookup("name") == nil {
		t.Error("expected --name flag on git switch-config command")
	}
	if k8sSwitchContext.Flags().Lookup("name") == nil {
		t.Error("expected --name flag on k8s context command")
	}
	if vpnConnect.Flags().Lookup("name") == nil {
		t.Error("expected --name flag on vpn connect command")
	}
	if projectInitCmd.Flags().Lookup("force") == nil {
		t.Error("expected --force flag on project init command")
	}
}

func TestInitCommandExecution(t *testing.T) {
	tmpDir := t.TempDir()
	cliCmd.SetArgs([]string{"init", "--path", tmpDir})
	t.Cleanup(func() {
		cliConfigFilePath = ""
		cliCmd.SetArgs(nil)
	})

	if err := cliCmd.Execute(); err != nil {
		t.Fatalf("cli init failed: %v", err)
	}

	configFile := filepath.Join(tmpDir, "cliconfig.yaml")
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		t.Errorf("expected config file at %s", configFile)
	}
}

func TestProjectInitCommandExecution(t *testing.T) {
	targetDir := filepath.Join(t.TempDir(), "demo-repo")
	cliCmd.SetArgs([]string{"project", "init", targetDir, "--name", "demo-app"})
	t.Cleanup(func() {
		projectName = ""
		projectForce = false
		cliCmd.SetArgs(nil)
	})

	if err := cliCmd.Execute(); err != nil {
		t.Fatalf("cli project init failed: %v", err)
	}

	if _, err := os.Stat(filepath.Join(targetDir, "README.md")); os.IsNotExist(err) {
		t.Error("expected README.md to be created by project init")
	}
	if _, err := os.Stat(filepath.Join(targetDir, ".git")); os.IsNotExist(err) {
		t.Error("expected .git directory to be created by project init")
	}
}
