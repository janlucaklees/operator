package plan

import (
	"bufio"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"operator/internal/agent"
	"operator/internal/cmd/work"
	"operator/internal/config"
	"operator/internal/ticket"
)

//go:embed prompts/plan-work.md
var planWorkPrompt string

func Run(prompt string, cfg *config.Config, ag agent.Agent) {
	cmd := ag.Cmd(agent.Opts{SystemPrompt: planWorkPrompt, InitialPrompt: prompt})
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run() //nolint:errcheck

	project := latestProject()
	if project == "" {
		return
	}

	if err := addInitialMeta(project); err != nil {
		fmt.Fprintln(os.Stderr, "warning: failed to initialize ticket metadata:", err)
	}

	if !confirmStartWork(project) {
		return
	}
	work.Run(project, false, cfg, ag)
}

func addInitialMeta(projectName string) error {
	repoRootOut, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return err
	}
	repoRoot := strings.TrimSpace(string(repoRootOut))

	dir := filepath.Join(repoRoot, "tasks", projectName)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, e := range entries {
		if e.IsDir() || e.Name() == "STATUS.md" || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		if err := ticket.AddInitialMeta(filepath.Join(dir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

// Returns the name of the most recently modified directory under tasks/, or "" if none exists.
func latestProject() string {
	repoRootOut, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return ""
	}
	repoRoot := strings.TrimSpace(string(repoRootOut))

	entries, err := os.ReadDir(filepath.Join(repoRoot, "tasks"))
	if err != nil {
		return ""
	}

	var latest os.DirEntry
	var latestModTime int64
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if modTime := info.ModTime().Unix(); latest == nil || modTime > latestModTime {
			latest = e
			latestModTime = modTime
		}
	}
	if latest == nil {
		return ""
	}
	return latest.Name()
}

func confirmStartWork(project string) bool {
	fmt.Printf("\nStart `operator work %s` now? [y/N] ", project)
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return false
	}
	answer := strings.ToLower(strings.TrimSpace(scanner.Text()))
	return answer == "y" || answer == "yes"
}
