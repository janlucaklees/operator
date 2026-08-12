package claude

import (
	"os/exec"

	"operator/internal/agent"
)

type ClaudeAgent struct{}

func New() *ClaudeAgent { return &ClaudeAgent{} }

func (a *ClaudeAgent) Name() string   { return "Claude" }
func (a *ClaudeAgent) Binary() string { return "claude" }

func (a *ClaudeAgent) Cmd(opts agent.Opts) *exec.Cmd {
	var args []string
	if opts.InitialPrompt != "" {
		args = append(args, "-p", opts.InitialPrompt)
	}
	if opts.SystemPrompt != "" {
		args = append(args, "--append-system-prompt", opts.SystemPrompt)
	}
	if opts.SessionID != "" {
		args = append(args, "--session-id", opts.SessionID)
	}
	if opts.AllowedTools != "" {
		args = append(args, "--allowedTools", opts.AllowedTools)
	}
	if opts.Model != "" {
		args = append(args, "--model", opts.Model)
	}
	if opts.OutputFormat != "" {
		args = append(args, "--output-format", opts.OutputFormat)
	}
	if opts.Schema != "" {
		args = append(args, "--json-schema", opts.Schema)
	}
	return exec.Command("claude", args...)
}

func (a *ClaudeAgent) Classify(prompt string, opts agent.Opts) *exec.Cmd {
	opts.InitialPrompt = prompt
	opts.Model = "haiku"
	opts.OutputFormat = "json"
	opts.AllowedTools = ""
	return a.Cmd(opts)
}
