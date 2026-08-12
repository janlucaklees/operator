package run

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"operator/internal/config"
	"operator/internal/ui"
)

// Run executes the named target from cfg. Returns false if the target is not found.
func Run(name string, cfg *config.Config, format ui.OutputFormat) bool {
	target, ok := cfg.Commands[name]
	if !ok {
		return false
	}
	visited := map[string]bool{name: true}
	if target.Sequential {
		ws := ui.NewWindowSet()
		ws.SetFormat(format)
		for i, cmd := range target.Cmds {
			prefix := fmt.Sprintf("%d: ", target.Keys[i])
			for _, ecmd := range expandTargetRefs([][]string{cmd}, cfg, visited) {
				ws.Add(prefix, strings.Join(ecmd, " "), exec.Command(ecmd[0], ecmd[1:]...))
			}
		}
		if err := ws.RunSequential(); err != nil {
			os.Exit(1)
		}
	} else {
		cmds := expandTargetRefs(target.Cmds, cfg, visited)
		ws := ui.NewWindowSet()
		ws.SetFormat(format)
		for _, cmd := range cmds {
			ws.Add("> ", strings.Join(cmd, " "), exec.Command(cmd[0], cmd[1:]...))
		}
		if err := ws.Run(); err != nil {
			os.Exit(1)
		}
	}
	return true
}

func expandTargetRefs(cmds [][]string, cfg *config.Config, visited map[string]bool) [][]string {
	var result [][]string
	for _, cmd := range cmds {
		if len(cmd) >= 2 && isOperatorBinary(cmd[0]) {
			target := cmd[1]
			if !visited[target] {
				if sub, ok := cfg.Commands[target]; ok {
					visited[target] = true
					result = append(result, expandTargetRefs(sub.Cmds, cfg, visited)...)
					continue
				}
			}
		}
		result = append(result, cmd)
	}
	return result
}

func isOperatorBinary(name string) bool {
	return name == "operator" || filepath.Base(name) == filepath.Base(os.Args[0])
}
