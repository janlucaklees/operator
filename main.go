package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"operator/internal/agent"
	"operator/internal/agent/claude"
	"operator/internal/cmd/finalize"
	"operator/internal/cmd/generate"
	"operator/internal/cmd/plan"
	"operator/internal/cmd/review"
	"operator/internal/cmd/remove"
	"operator/internal/cmd/run"
	"operator/internal/cmd/start"
	"operator/internal/cmd/test"
	"operator/internal/cmd/testview"
	"operator/internal/cmd/work"
	"operator/internal/config"
	"operator/internal/ui"
)

const usage = "Usage: operator init|start <name>|remove <name>|finalize|review|plan [prompt]|work <project-folder-name> [--interactive]"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(1)
	}

	ag := claude.New()

	switch os.Args[1] {

	case "init":
		generate.Run(ag)

	case "start":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: operator start <name>")
			os.Exit(1)
		}
		start.Run(os.Args[2], ag)

	case "remove":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: operator remove <name>")
			os.Exit(1)
		}
		remove.Run(os.Args[2])

	case "finalize":
		finalize.Run(loadConfig(ag), ag)

	case "review":
		review.Run(loadConfig(ag), ag)

	case "plan":
		plan.Run(strings.Join(os.Args[2:], " "), loadConfig(ag), ag)

	case "test":
		test.Run()

	case "testview":
		testview.Run()

	case "run":
		args, format := parseFormatFlag(os.Args[2:])
		if len(args) < 1 {
			fmt.Fprintln(os.Stderr, "Usage: operator run <target>")
			os.Exit(1)
		}
		cfg := loadConfig(ag)
		if !run.Run(args[0], cfg, format) {
			fmt.Fprintf(os.Stderr, "no target %q configured\n", args[0])
			os.Exit(1)
		}

	case "work":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: operator work <project-folder-name> [--interactive]")
			os.Exit(1)
		}
		interactive := false
		for _, arg := range os.Args[3:] {
			if arg == "--interactive" {
				interactive = true
			}
		}
		work.Run(os.Args[2], interactive, loadConfig(ag), ag)

	default:
		args, format := parseFormatFlag(os.Args[1:])
		cfg := loadConfig(ag)
		if !run.Run(args[0], cfg, format) {
			fmt.Fprintf(os.Stderr, "no target %q configured\n", args[0])
			os.Exit(1)
		}
	}
}


// parseFormatFlag separates -j/--json or -x/--xml from the remaining args.
func parseFormatFlag(args []string) (remaining []string, format ui.OutputFormat) {
	for _, a := range args {
		switch a {
		case "-j", "--json":
			format = ui.FormatJSON
		case "-x", "--xml":
			format = ui.FormatXML
		default:
			remaining = append(remaining, a)
		}
	}
	return
}

func loadConfig(ag agent.Agent) *config.Config {
	cfg, err := config.Load()
	if err == nil {
		return cfg
	}
	if !errors.Is(err, config.ErrNotFound) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Print("No operatorrc.yaml found. Generate one now? [y/N] ")
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		fmt.Fprintln(os.Stderr, "No operatorrc.yaml found.")
		os.Exit(1)
	}
	if answer := strings.ToLower(strings.TrimSpace(scanner.Text())); answer != "y" && answer != "yes" {
		fmt.Fprintln(os.Stderr, "No operatorrc.yaml found.")
		os.Exit(1)
	}

	generate.Run(ag)

	cfg, err = config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return cfg
}
