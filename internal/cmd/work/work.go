package work

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"operator/internal/agent"
	"operator/internal/cmd/finalize"
	"operator/internal/cmd/review"
	"operator/internal/config"
	"operator/internal/ticket"
	"operator/internal/ui"
)

//go:embed prompts/implement-task.md
var implementTaskPromptTemplate string

const allowedTools = "Read,Edit,Write,Bash"

var ordinalPattern = regexp.MustCompile(`^(\d+)`)

func Run(project string, interactive bool, cfg *config.Config, ag agent.Agent) {
	repoRootOut, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	repoRoot := strings.TrimSpace(string(repoRootOut))

	tasksDir := filepath.Join(repoRoot, "tasks", project)
	tickets, err := listTickets(tasksDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(tickets) == 0 {
		fmt.Fprintf(os.Stderr, "no ticket files found in %s\n", tasksDir)
		os.Exit(1)
	}

	for i, ticketPath := range tickets {
		meta, err := ticket.ReadMeta(ticketPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		if meta.Status == "Done" {
			ui.Step("Task %d/%d: %s (skipped — Done)", i+1, len(tickets), filepath.Base(ticketPath))
			continue
		}

		ui.Step("Task %d/%d: %s", i+1, len(tickets), filepath.Base(ticketPath))

		sessionID := meta.SessionID
		if sessionID == "" {
			sessionID = ticket.NewSessionID()
		}

		if err := ticket.UpdateMeta(ticketPath, func(m *ticket.Meta) {
			m.Status = "In Progress"
			m.SessionID = sessionID
		}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		content, err := os.ReadFile(ticketPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		prompt := implementTaskPromptTemplate
		prompt = strings.Replace(prompt, "{{TASK_FILE}}", ticketPath, 1)
		prompt = strings.Replace(prompt, "{{TASK}}", string(content), 1)

		ui.Step("Implementing...")
		if interactive {
			cmd := ag.Cmd(agent.Opts{AllowedTools: allowedTools, InitialPrompt: prompt})
			cmd.Stdin = os.Stdin
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			cmd.Run() //nolint:errcheck
		} else {
			ui.Run(ag.Cmd(agent.Opts{AllowedTools: allowedTools, SessionID: sessionID, InitialPrompt: prompt})) //nolint:errcheck
		}

		if err := ticket.UpdateMeta(ticketPath, func(m *ticket.Meta) {
			m.Status = "Done"
		}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		ui.Step("Implementation done. Running review...")
		review.Run(cfg, ag)

		ui.Step("Review done. Finalizing (lint + commit)...")
		finalize.Run(cfg, ag)
	}

	ui.Step("All tasks complete.")
}

// Lists ticket markdown files in dir, sorted by their leading ordinal. Skips STATUS.md and any file without one.
func listTickets(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	type ticketEntry struct {
		ordinal int
		path    string
	}
	var tickets []ticketEntry
	for _, e := range entries {
		if e.IsDir() || e.Name() == "STATUS.md" || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		m := ordinalPattern.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[1])
		tickets = append(tickets, ticketEntry{n, filepath.Join(dir, e.Name())})
	}

	sort.Slice(tickets, func(i, j int) bool { return tickets[i].ordinal < tickets[j].ordinal })

	paths := make([]string, len(tickets))
	for i, t := range tickets {
		paths[i] = t.path
	}
	return paths, nil
}
