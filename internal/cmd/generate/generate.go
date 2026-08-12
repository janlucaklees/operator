package generate

import (
	_ "embed"
	"fmt"
	"os"
	"strings"

	"operator/internal/agent"
	"operator/internal/config"
	"operator/internal/ui"
)

//go:embed prompts/generate-operatorrc.md
var promptTemplate string

// Run asks the agent to inspect the project and generate an operatorrc.yaml.
// It exits non-zero if the agent fails to create the file.
func Run(ag agent.Agent) {
	prompt := strings.Replace(promptTemplate, "{{SAMPLE_YAML}}", config.SampleYAML, 1)

	ui.Step("Asking %s to inspect the project and generate operatorrc.yaml...", ag.Name())
	ui.Run(ag.Cmd(agent.Opts{AllowedTools: "Read,Write", InitialPrompt: prompt})) //nolint:errcheck

	for _, name := range []string{"operatorrc.yaml", "operatorrc.yml"} {
		if _, err := os.Stat(name); err == nil {
			ui.Step("Created %s", name)
			return
		}
	}

	fmt.Fprintln(os.Stderr, "Error: agent did not create operatorrc.yaml in the current directory.")
	os.Exit(1)
}
