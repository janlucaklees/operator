package codex

import (
	"fmt"
	"os"
	"os/exec"

	"operator/internal/agent"
)

func warn(field string) {
	fmt.Fprintf(os.Stderr, "codex: %s is not supported and will be ignored\n", field)
}

// CodexAgent implements agent.Agent for the Codex CLI.
// AllowedTools, SystemPrompt, Model, and OutputFormat have no Codex equivalent and are ignored.
// Classify has no native structured-output support; JSON is requested via prompt text.
type CodexAgent struct{}

func New() *CodexAgent { return &CodexAgent{} }

func (a *CodexAgent) Name() string   { return "Codex" }
func (a *CodexAgent) Binary() string { return "codex" }

func (a *CodexAgent) Cmd(opts agent.Opts) *exec.Cmd {
	if opts.SystemPrompt != "" {
		warn("SystemPrompt")
	}
	if opts.AllowedTools != "" {
		warn("AllowedTools")
	}
	if opts.Model != "" {
		warn("Model")
	}
	if opts.OutputFormat != "" {
		warn("OutputFormat")
	}
	var args []string
	if opts.SessionID != "" {
		if opts.InitialPrompt != "" {
			warn("InitialPrompt (ignored when SessionID is set)")
		}
		args = append(args, "resume", opts.SessionID)
	} else if opts.InitialPrompt != "" {
		args = append(args, opts.InitialPrompt)
	}
	return exec.Command("codex", args...)
}

func (a *CodexAgent) Classify(prompt string, opts agent.Opts) *exec.Cmd {
	jsonPrompt := prompt + "\n\nRespond with ONLY valid JSON matching this schema: " + opts.Schema
	return exec.Command("codex", "exec", "--ask-for-approval", "never", jsonPrompt)
}
