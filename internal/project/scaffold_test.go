package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-git/go-git/v5"
)

func TestScaffoldProject_Success(t *testing.T) {
	projectDir := filepath.Join(t.TempDir(), "my-awesome-app")
	data := ProjectData{
		ProjectName: "my-awesome-app",
		Description: "Test description",
	}

	if err := ScaffoldProject(projectDir, data, false); err != nil {
		t.Fatalf("ScaffoldProject() returned unexpected error: %v", err)
	}

	expectedFiles := []string{
		"README.md",
		"GEMINI.md",
		".gitignore",
		".pre-commit-config.yaml",
		".markdownlint.yaml",
		".yamllint.yaml",
		"makefile",
	}
	for _, f := range expectedFiles {
		if _, err := os.Stat(filepath.Join(projectDir, f)); os.IsNotExist(err) {
			t.Errorf("expected generated file %s to exist", f)
		}
	}

	readmeContent, err := os.ReadFile(filepath.Join(projectDir, "README.md"))
	if err != nil {
		t.Fatalf("failed to read README.md: %v", err)
	}
	if !strings.Contains(string(readmeContent), data.ProjectName) {
		t.Errorf("expected README.md to contain %q, got:\n%s", data.ProjectName, string(readmeContent))
	}

	repo, err := git.PlainOpen(projectDir)
	if err != nil {
		t.Fatalf("expected valid git repository at %s: %v", projectDir, err)
	}

	head, err := repo.Head()
	if err != nil {
		t.Fatalf("expected HEAD to exist after initial commit: %v", err)
	}
	if head.Name().String() != "refs/heads/main" {
		t.Errorf("expected HEAD on refs/heads/main, got %s", head.Name().String())
	}

	commit, err := repo.CommitObject(head.Hash())
	if err != nil {
		t.Fatalf("failed to read initial commit: %v", err)
	}
	if commit.Message != "feat: init project" {
		t.Errorf("expected commit message 'feat: init project', got %q", commit.Message)
	}
}

func TestScaffoldProject_ForceBehavior(t *testing.T) {
	projectDir := t.TempDir()
	readmePath := filepath.Join(projectDir, "README.md")
	customContent := "custom existing readme\n"

	if err := os.WriteFile(readmePath, []byte(customContent), 0644); err != nil {
		t.Fatalf("failed to write pre-existing README.md: %v", err)
	}

	data := ProjectData{
		ProjectName: "forced-app",
		Description: "desc",
	}

	// force=false should preserve existing README.md
	if err := ScaffoldProject(projectDir, data, false); err != nil {
		t.Fatalf("ScaffoldProject(force=false) failed: %v", err)
	}
	got, err := os.ReadFile(readmePath)
	if err != nil {
		t.Fatalf("failed to read README.md: %v", err)
	}
	if string(got) != customContent {
		t.Errorf("expected existing README.md to be preserved, got %q", string(got))
	}

	// force=true should overwrite README.md with template output
	if err := ScaffoldProject(projectDir, data, true); err != nil {
		t.Fatalf("ScaffoldProject(force=true) failed: %v", err)
	}
	gotAfterForce, err := os.ReadFile(readmePath)
	if err != nil {
		t.Fatalf("failed to read README.md after force: %v", err)
	}
	if string(gotAfterForce) == customContent {
		t.Error("expected README.md to be overwritten when force=true")
	}
	if !strings.Contains(string(gotAfterForce), data.ProjectName) {
		t.Errorf("expected overwritten README.md to contain %q", data.ProjectName)
	}
}
