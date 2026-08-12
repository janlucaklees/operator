package review

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"operator/internal/agent"
	"operator/internal/config"
	"operator/internal/ui"
)

const findingsSchema = `{"type":"object","properties":{"hasFindings":{"type":"boolean"}},"required":["hasFindings"]}`

//go:embed prompts/review-classify.md
var reviewClassifyPromptTemplate string

func reviewClassifyPrompt(output string) string {
	return strings.Replace(reviewClassifyPromptTemplate, "{{OUTPUT}}", output, 1)
}

//go:embed prompts/review-feedback.md
var reviewFeedbackPromptTemplate string

func reviewFeedbackPrompt(findings string) string {
	return strings.Replace(reviewFeedbackPromptTemplate, "{{FINDINGS}}", findings, 1)
}

func hasFindings(ag agent.Agent, output string, maxAttempts int) bool {
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		out, err := ui.RunSilent(ag.Classify(reviewClassifyPrompt(output), agent.Opts{Schema: findingsSchema}))
		if err != nil {
			lastErr = err
			continue
		}

		var result struct {
			StructuredOutput struct {
				HasFindings bool `json:"hasFindings"`
			} `json:"structured_output"`
		}
		if err := json.Unmarshal(out, &result); err != nil {
			lastErr = err
			continue
		}
		return result.StructuredOutput.HasFindings
	}

	fmt.Fprintf(os.Stderr, "Could not classify review output after %d attempts: %v\n", maxAttempts, lastErr)
	os.Exit(1)
	return false
}

func Run(cfg *config.Config, ag agent.Agent) {
	for i := 1; i <= cfg.ReviewCycles; i++ {
		ui.Step("Running code review (cycle %d of %d)...", i, cfg.ReviewCycles)
		out, _ := ui.Run(exec.Command("codex", "review", "--uncommitted"))

		ui.Step("Classifying review output...")
		if !hasFindings(ag, string(out), cfg.ClassifyAttempts) {
			ui.Step("Review passed. No issues found.")
			return
		}

		if i == cfg.ReviewCycles {
			fmt.Fprintf(os.Stderr, "Review still failing after %d cycles. Aborting.\n", cfg.ReviewCycles)
			os.Exit(1)
		}

		ui.Step("Passing findings to %s...", ag.Name())
		ui.Run(ag.Cmd(agent.Opts{ //nolint:errcheck
			InitialPrompt: reviewFeedbackPrompt(string(out)),
			AllowedTools:  "Read,Edit,Bash(git diff:*)",
		}))
	}
}
