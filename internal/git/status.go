package git

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/fatih/color"
	"github.com/q-sw/cli/internal/utils"
	"github.com/spf13/viper"
)

var (
	hiRed     = color.New(color.FgHiRed).SprintFunc()
	yellow    = color.New(color.FgYellow).SprintFunc()
	cyan      = color.New(color.FgCyan).SprintFunc()
	green     = color.New(color.FgGreen).SprintFunc()
	red       = color.New(color.FgRed).SprintFunc()
	blue      = color.New(color.FgBlue).SprintFunc()
	boldGreen = color.New(color.FgGreen, color.Bold).SprintFunc()
)

func GetDevStatus(showChange, showBranch, showAllBranches bool) {
	m := viper.GetString("mainPath")
	viperToCheck := viper.Get("ToCheck")
	t, _ := viperToCheck.([]any)

	for _, i := range t {
		toCheck := i.(map[string]any)
		path := filepath.Join(m, toCheck["path"].(string))

		if toCheck["is_repo"] == true {
			for _, repoPath := range resolveRepoPaths(path) {
				getRepoStatus(repoPath, showChange)
			}
			continue
		}

		dir, err := os.ReadDir(path)
		if err != nil {
			log.Printf("error during read Directory at path %v with error: %v", path, err)
			continue
		}

		for _, d := range dir {
			if !d.IsDir() {
				continue
			}
			fullPath := filepath.Join(path, d.Name())
			for _, repoPath := range resolveRepoPaths(fullPath) {
				if getRepoStatus(repoPath, showChange) {
					listLocalBranch(repoPath, showBranch, showAllBranches)
				}
			}
		}
	}
}

// isBareContainer reports whether dirPath is a bare worktree container (has a .bare directory).
func isBareContainer(dirPath string) bool {
	info, err := os.Stat(filepath.Join(dirPath, ".bare"))
	return err == nil && info.IsDir()
}

// resolveRepoPaths returns the worktree paths inside a bare container, or dirPath itself for a regular repo.
func resolveRepoPaths(dirPath string) []string {
	if !isBareContainer(dirPath) {
		return []string{dirPath}
	}
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil
	}
	var paths []string
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == ".bare" {
			continue
		}
		paths = append(paths, filepath.Join(dirPath, entry.Name()))
	}
	return paths
}

func isGitWorktree(repoPath string) bool {
	out, err := utils.Exec("git", "-C", repoPath, "rev-parse", "--is-inside-work-tree")
	return err == nil && strings.TrimSpace(out) == "true"
}

func colorForStatus(code byte) func(a ...any) string {
	switch code {
	case '?', 'R', 'C':
		return yellow
	case 'M':
		return cyan
	case 'A':
		return green
	case 'D':
		return red
	case 'U':
		return hiRed
	case ' ':
		return blue
	default:
		return yellow
	}
}

func getRepoStatus(repoPath string, verbose bool) bool {
	fmt.Println(repoPath)
	if !isGitWorktree(repoPath) {
		return false
	}

	out, err := utils.Exec("git", "-C", repoPath, "status", "--porcelain")
	if err != nil {
		log.Printf("error during git status %v with error %v \n\n", repoPath, err)
		return false
	}

	trimmed := strings.TrimRight(out, "\r\n")
	if trimmed == "" {
		fmt.Println(boldGreen("The repo is clean"))
		fmt.Println()
		return true
	}

	fmt.Println(hiRed("The repo is not clean"))
	fmt.Println()

	if verbose {
		for _, line := range strings.Split(trimmed, "\n") {
			if len(line) < 4 {
				continue
			}
			code := line[1]
			if code == ' ' {
				code = line[0]
			}
			file := line[3:]
			display := string(line[1]) + " " + file
			if line[1] == ' ' {
				display = string(line[0]) + " " + file
			}
			fmt.Println(colorForStatus(code)(display))
		}
		fmt.Println()
	}
	return true
}

func listLocalBranch(repoPath string, showBranch, showAllBranches bool) {
	if !showBranch && !showAllBranches {
		fmt.Println()
		return
	}

	if showBranch {
		out, err := utils.Exec("git", "-C", repoPath, "symbolic-ref", "-q", "HEAD")
		if err != nil {
			out, err = utils.Exec("git", "-C", repoPath, "rev-parse", "--abbrev-ref", "HEAD")
		}
		if err != nil {
			log.Println("error to get HEAD")
		} else {
			fmt.Println(green(fmt.Sprintf("Attach on branch: %v", strings.TrimSpace(out))))
		}
	}

	if showAllBranches {
		var remote, local []string

		if out, err := utils.Exec("git", "-C", repoPath, "for-each-ref", "--format=%(refname:short)", "refs/remotes"); err != nil {
			log.Println("error to get remote refs")
		} else {
			for _, ref := range strings.Split(strings.TrimSpace(out), "\n") {
				if ref == "" {
					continue
				}
				if _, branch, ok := strings.Cut(ref, "/"); ok && branch != "HEAD" {
					remote = append(remote, branch)
				}
			}
		}

		if out, err := utils.Exec("git", "-C", repoPath, "for-each-ref", "--format=%(refname:short)", "refs/heads"); err != nil {
			log.Println("error to get local refs")
		} else {
			for _, ref := range strings.Split(strings.TrimSpace(out), "\n") {
				if ref != "" {
					local = append(local, ref)
				}
			}
		}

		fmt.Printf("Remote: %v\n", remote)
		fmt.Printf("Local: %v\n", local)
	}
	fmt.Println()
}
