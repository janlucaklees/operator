package agent

import "os/exec"

type Opts struct {
	SystemPrompt  string
	InitialPrompt string
	AllowedTools  string
	SessionID     string
	Schema        string
	Model         string
	OutputFormat  string
}

type Agent interface {
	// Cmd builds an unstarted command for the agent. The caller decides how to run it.
	Cmd(opts Opts) *exec.Cmd
	// Classify builds a command for a lightweight classification prompt with JSON output.
	Classify(prompt string, opts Opts) *exec.Cmd
	// Name returns a human-readable name for the agent, for use in log output.
	Name() string
	// Binary returns the agent's executable name, for use when spawning externally (e.g. in a terminal).
	Binary() string
}
