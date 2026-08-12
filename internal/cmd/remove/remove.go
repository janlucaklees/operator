package remove

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func Run(name string) {
	repoRootOut, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	repoRoot := strings.TrimSpace(string(repoRootOut))

	repoName := filepath.Base(repoRoot)
	parentDir := filepath.Dir(repoRoot)

	workspacePath := filepath.Join(parentDir, fmt.Sprintf("%s.workspace-%s", repoName, name))

	fmt.Println("Removing worktree...")

	cmd := exec.Command("git", "worktree", "remove", workspacePath)
	cmd.Dir = repoRoot
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println("Workspace removed:", workspacePath)
}
