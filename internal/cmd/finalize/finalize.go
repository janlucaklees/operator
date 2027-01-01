package finalize

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"operator/internal/agent"
	"operator/internal/config"
	"operator/internal/ui"
)

//go:embed prompts/lint-errors.md
var lintErrorsPromptTemplate string

func lintErrorsPrompt(lintOutput string) string {
	return strings.Replace(lintErrorsPromptTemplate, "{{LINT_OUTPUT}}", lintOutput, 1)
}

//go:embed prompts/commit.md
var commitPrompt string

// runChecks runs each command in cmds in a live window and returns the
// combined plain-text output and 0 if all passed or 1 if any failed.
func runChecks(cmds [][]string) (string, int) {
	var sb strings.Builder
	exitCode := 0
	for _, c := range cmds {
		out, err := ui.Run(exec.Command(c[0], c[1:]...))
		sb.WriteString(ui.StripANSI(string(out)))
		if err != nil {
			exitCode = 1
		}
	}
	return sb.String(), exitCode
}

func Run(cfg *config.Config, ag agent.Agent) {
	// Format and Lint
	lintPassed := false
	for i := 1; i <= cfg.LintCycles; i++ {
		ui.Step("Formatting (cycle %d)...", i)
		for _, cmd := range cfg.Format {
			exec.Command(cmd[0], cmd[1:]...).Run() //nolint:errcheck
		}

		ui.Step("Linting (cycle %d)...", i)
		lintOutput, exitCode := runChecks(cfg.Check)

		if exitCode == 0 {
			ui.Step("Lint passed.")
			lintPassed = true
			break
		}

		ui.Step("Passing lint errors to %s...", ag.Name())
		ui.Run(ag.Cmd(agent.Opts{AllowedTools: "Read,Edit", InitialPrompt: lintErrorsPrompt(lintOutput)})) //nolint:errcheck
	}

	if !lintPassed {
		fmt.Fprintf(os.Stderr, "Lint still failing after %d cycles. Aborting.\n", cfg.LintCycles)
		os.Exit(1)
	}

	// Commit
	ui.Step("Staging changes...")
	exec.Command("git", "add", ".").Run() //nolint:errcheck

	ui.Step("Committing with %s...", ag.Name())
	ui.Run(ag.Cmd(agent.Opts{ //nolint:errcheck
		AllowedTools:  "Read,Skill(sop:commit),Bash(git diff:*),Bash(git commit:*),Bash(git status:*)",
		InitialPrompt: commitPrompt,
	}))

	ui.Step("Verifying commit...")
	statusOut, err := exec.Command("git", "status", "--porcelain").Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not verify commit:", err)
		os.Exit(1)
	}
	if strings.TrimSpace(string(statusOut)) != "" {
		fmt.Fprintln(os.Stderr, "Commit verification failed: uncommitted changes remain.")
		os.Exit(1)
	}

	ui.Step("Done.")
}
