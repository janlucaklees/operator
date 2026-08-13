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

type resolvedCmd struct {
	args []string
	dir  string // absolute path; empty means current working directory
}

// execNode is either a leaf command or a sub-target group.
type execNode struct {
	cmd *resolvedCmd // non-nil for a leaf command
	sub *execGroup   // non-nil for a referenced sub-target
}

// execGroup is an ordered set of nodes with a run mode.
type execGroup struct {
	nodes      []execNode
	sequential bool
}

// Run executes the named target from cfg. Returns false if the target is not found.
func Run(name string, cfg *config.Config, format ui.OutputFormat) bool {
	target, ok := cfg.Commands[name]
	if !ok {
		return false
	}
	visited := map[string]bool{cfg.Path + ":" + name: true}
	nodes, err := expandTargetRefs(target.Cmds, cfg, visited)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ws := ui.NewWindowSet()
	ws.SetFormat(format)

	if target.Sequential {
		var prevDeps []ui.Handle
		for i, n := range nodes {
			prefix := fmt.Sprintf("%d: ", target.Keys[i])
			handles := addNode(n, ws, prevDeps, prefix)
			prevDeps = handles
		}
	} else {
		for _, n := range nodes {
			addNode(n, ws, nil, "> ")
		}
	}

	if err := ws.Run(); err != nil {
		os.Exit(1)
	}
	return true
}

// addNode adds an execNode to the WindowSet, wiring prevDeps as prerequisites.
// Returns the set of handles that represent completion of this node (the "terminals").
func addNode(n execNode, ws *ui.WindowSet, prevDeps []ui.Handle, prefix string) []ui.Handle {
	if n.cmd != nil {
		c := exec.Command(n.cmd.args[0], n.cmd.args[1:]...)
		if n.cmd.dir != "" {
			c.Dir = n.cmd.dir
		}
		h := ws.Add(prefix, strings.Join(n.cmd.args, " "), c)
		h.WaitFor(prevDeps...)
		return []ui.Handle{h}
	}
	return addNodes(n.sub.nodes, ws, n.sub.sequential, prevDeps, prefix)
}

// addNodes adds a slice of nodes, chaining deps if sequential, sharing prevDeps if parallel.
// Returns the terminal handles (what must complete for this group to be considered done).
func addNodes(nodes []execNode, ws *ui.WindowSet, sequential bool, prevDeps []ui.Handle, prefix string) []ui.Handle {
	if sequential {
		currentDeps := prevDeps
		var last []ui.Handle
		for _, n := range nodes {
			last = addNode(n, ws, currentDeps, prefix)
			currentDeps = last
		}
		return last
	}
	var all []ui.Handle
	for _, n := range nodes {
		all = append(all, addNode(n, ws, prevDeps, prefix)...)
	}
	return all
}

func expandTargetRefs(cmds [][]string, cfg *config.Config, visited map[string]bool) ([]execNode, error) {
	nodes := make([]execNode, 0, len(cmds))
	for _, cmd := range cmds {
		n, err := expandCmd(cmd, cfg, visited)
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	return nodes, nil
}

func expandCmd(cmd []string, cfg *config.Config, visited map[string]bool) (execNode, error) {
	// Nested config reference: single element starting with @
	if len(cmd) == 1 && strings.HasPrefix(cmd[0], "@") {
		group, err := resolveNestedRef(cmd[0], cfg, visited)
		if err != nil {
			return execNode{}, err
		}
		return execNode{sub: group}, nil
	}
	// Same-config operator target reference: ["operator", "targetname"]
	if len(cmd) >= 2 && isOperatorBinary(cmd[0]) {
		target := cmd[1]
		key := cfg.Path + ":" + target
		if !visited[key] {
			if sub, ok := cfg.Commands[target]; ok {
				visited[key] = true
				nodes, err := expandTargetRefs(sub.Cmds, cfg, visited)
				if err != nil {
					return execNode{}, err
				}
				return execNode{sub: &execGroup{nodes: nodes, sequential: sub.Sequential}}, nil
			}
		}
	}
	return execNode{cmd: &resolvedCmd{args: cmd}}, nil
}

func resolveNestedRef(ref string, cfg *config.Config, visited map[string]bool) (*execGroup, error) {
	without := ref[1:] // strip leading @
	relPath, target, ok := strings.Cut(without, ":")
	if !ok || relPath == "" || target == "" {
		return nil, fmt.Errorf("invalid nested reference %q: expected @path:target", ref)
	}

	absDir := filepath.Join(filepath.Dir(cfg.Path), relPath)
	nestedCfg, err := config.LoadDir(absDir)
	if err != nil {
		return nil, fmt.Errorf("nested reference %q: %w", ref, err)
	}

	key := nestedCfg.Path + ":" + target
	if visited[key] {
		return nil, fmt.Errorf("circular reference: %q -> %s:%s", ref, nestedCfg.Path, target)
	}

	sub, ok := nestedCfg.Commands[target]
	if !ok {
		return nil, fmt.Errorf("nested reference %q: target %q not found in %s", ref, target, nestedCfg.Path)
	}

	visited[key] = true
	nestedDir := filepath.Dir(nestedCfg.Path)

	nodes, err := expandTargetRefs(sub.Cmds, nestedCfg, visited)
	if err != nil {
		return nil, err
	}
	applyDir(nodes, nestedDir)

	return &execGroup{nodes: nodes, sequential: sub.Sequential}, nil
}

// applyDir sets the working directory on leaf nodes that don't already have one.
func applyDir(nodes []execNode, dir string) {
	for i := range nodes {
		if nodes[i].cmd != nil && nodes[i].cmd.dir == "" {
			nodes[i].cmd.dir = dir
		} else if nodes[i].sub != nil {
			applyDir(nodes[i].sub.nodes, dir)
		}
	}
}

func isOperatorBinary(name string) bool {
	return name == "operator" || filepath.Base(name) == filepath.Base(os.Args[0])
}
