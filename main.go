package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: workspace <name>")
		os.Exit(1)
	}
	name := os.Args[1]

	repoRootOut, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	repoRoot := strings.TrimSpace(string(repoRootOut))

	repoName := filepath.Base(repoRoot)
	parentDir := filepath.Dir(repoRoot)

	workspacePath := filepath.Join(parentDir, fmt.Sprintf("%s.workspace-%s", repoName, name))

	if _, err := os.Stat(workspacePath); os.IsNotExist(err) {
		fmt.Println("Creating worktree...")

		cmd := exec.Command("git", "worktree", "add", workspacePath, "-b", "workspace/"+name)
		cmd.Dir = repoRoot
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		if err := cmd.Run(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	fmt.Println("Opening editor...")
	spawnDetached("zeditor", "-n", workspacePath)

	fmt.Println("Opening agent...")
	spawnDetached("footclient", "--no-wait", "--working-directory", workspacePath, "claude")

	fmt.Println()
	fmt.Println("Workspace ready:")
	fmt.Println(workspacePath)
	fmt.Println()
	fmt.Printf("cd %q\n", workspacePath)
}

func spawnDetached(name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Stdin = nil
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	go cmd.Wait()
}
