package git

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/spf13/viper"
)

func initTestRepo(t *testing.T, dir string, dirty bool) {
	t.Helper()
	repo, err := gogit.PlainInit(dir, false)
	if err != nil {
		t.Fatalf("failed to init repo: %v", err)
	}
	w, err := repo.Worktree()
	if err != nil {
		t.Fatalf("failed to get worktree: %v", err)
	}

	readme := filepath.Join(dir, "README.md")
	if err := os.WriteFile(readme, []byte("# Test\n"), 0644); err != nil {
		t.Fatalf("failed to write README.md: %v", err)
	}
	if _, err := w.Add("README.md"); err != nil {
		t.Fatalf("failed to add README.md: %v", err)
	}
	if _, err := w.Commit("init", &gogit.CommitOptions{
		Author: &object.Signature{
			Name:  "Tester",
			Email: "tester@example.com",
			When:  time.Now(),
		},
	}); err != nil {
		t.Fatalf("failed to commit: %v", err)
	}

	if dirty {
		if err := os.WriteFile(filepath.Join(dir, "untracked.txt"), []byte("dirty\n"), 0644); err != nil {
			t.Fatalf("failed to create untracked file: %v", err)
		}
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	origStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}
	os.Stdout = w

	fn()

	_ = w.Close()
	os.Stdout = origStdout

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("failed to read stdout: %v", err)
	}
	_ = r.Close()
	return buf.String()
}

func TestGetDevStatus_CleanAndDirtyRepos(t *testing.T) {
	mainDir := t.TempDir()
	singleRepo := filepath.Join(mainDir, "single")
	groupDir := filepath.Join(mainDir, "group")
	dirtyRepo := filepath.Join(groupDir, "dirty-app")

	initTestRepo(t, singleRepo, false)
	initTestRepo(t, dirtyRepo, true)

	viper.Set("mainPath", mainDir)
	viper.Set("ToCheck", []any{
		map[string]any{"path": "single", "is_repo": true},
		map[string]any{"path": "group", "is_repo": false},
		map[string]any{"path": "missing-dir", "is_repo": false},
	})

	out := captureStdout(t, func() {
		GetDevStatus(true, true, true)
	})

	if !strings.Contains(out, "The repo is clean") {
		t.Errorf("expected output to contain 'The repo is clean', got:\n%s", out)
	}
	if !strings.Contains(out, "The repo is not clean") {
		t.Errorf("expected output to contain 'The repo is not clean', got:\n%s", out)
	}
	if !strings.Contains(out, "untracked.txt") {
		t.Errorf("expected verbose output to contain 'untracked.txt', got:\n%s", out)
	}
	if !strings.Contains(out, "Attach on branch:") {
		t.Errorf("expected output to contain 'Attach on branch:', got:\n%s", out)
	}
	if !strings.Contains(out, "Local:") {
		t.Errorf("expected output to contain 'Local:', got:\n%s", out)
	}
}
