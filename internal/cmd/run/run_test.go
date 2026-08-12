package run

import (
	"os"
	"path/filepath"
	"testing"

	"operator/internal/config"
)

const minimalYAML = `
format:
  - ["go", "fmt", "./..."]
check:
  - ["go", "vet", "./..."]
`

func makeConfig(t *testing.T, dir, yaml string) *config.Config {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "operatorrc.yaml"), []byte(yaml), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir(%s): %v", dir, err)
	}
	return cfg
}

// flatLeaves collects all leaf resolvedCmds from a node tree, in order.
func flatLeaves(nodes []execNode) []resolvedCmd {
	var out []resolvedCmd
	for _, n := range nodes {
		if n.cmd != nil {
			out = append(out, *n.cmd)
		} else if n.sub != nil {
			out = append(out, flatLeaves(n.sub.nodes)...)
		}
	}
	return out
}

func TestExpandTargetRefs_NestedRef(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub")

	cfg := makeConfig(t, root, minimalYAML+`
build:
  - "@sub:compile"
`)
	makeConfig(t, sub, minimalYAML+`
compile:
  - ["go", "build", "./..."]
`)

	result, err := expandTargetRefs(cfg.Commands["build"].Cmds, cfg, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}
	leaves := flatLeaves(result)
	if len(leaves) != 1 {
		t.Fatalf("got %d leaves, want 1", len(leaves))
	}
	want := []string{"go", "build", "./..."}
	for i, a := range want {
		if leaves[0].args[i] != a {
			t.Errorf("args[%d] = %q, want %q", i, leaves[0].args[i], a)
		}
	}
	if leaves[0].dir != sub {
		t.Errorf("dir = %q, want %q", leaves[0].dir, sub)
	}
}

func TestExpandTargetRefs_NestedRef_MultipleCommands(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub")

	cfg := makeConfig(t, root, minimalYAML+`
build:
  - "@sub:all"
`)
	makeConfig(t, sub, minimalYAML+`
all:
  - ["go", "generate"]
  - ["go", "build"]
`)

	result, err := expandTargetRefs(cfg.Commands["build"].Cmds, cfg, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}
	leaves := flatLeaves(result)
	if len(leaves) != 2 {
		t.Fatalf("got %d leaves, want 2", len(leaves))
	}
	for _, r := range leaves {
		if r.dir != sub {
			t.Errorf("dir = %q, want %q", r.dir, sub)
		}
	}
}

func TestExpandTargetRefs_NestedRef_Sequential(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub")

	cfg := makeConfig(t, root, minimalYAML+`
install:
  1: "@sub:build"
  2: ["go", "install", "."]
`)
	makeConfig(t, sub, minimalYAML+`
build:
  - ["go", "build"]
`)

	// Sequential expansion processes each step individually, same as Run does.
	step0, err := expandTargetRefs([][]string{cfg.Commands["install"].Cmds[0]}, cfg, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}
	leaves0 := flatLeaves(step0)
	if len(leaves0) != 1 {
		t.Fatalf("step 0: got %d leaves, want 1", len(leaves0))
	}
	if leaves0[0].dir != sub {
		t.Errorf("step 0 dir = %q, want %q", leaves0[0].dir, sub)
	}

	step1, err := expandTargetRefs([][]string{cfg.Commands["install"].Cmds[1]}, cfg, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}
	leaves1 := flatLeaves(step1)
	if len(leaves1) != 1 {
		t.Fatalf("step 1: got %d leaves, want 1", len(leaves1))
	}
	if leaves1[0].dir != "" {
		t.Errorf("step 1 dir should be empty, got %q", leaves1[0].dir)
	}
}

func TestExpandTargetRefs_NestedRef_DeepNesting(t *testing.T) {
	root := t.TempDir()
	mid := filepath.Join(root, "mid")
	deep := filepath.Join(root, "deep")

	cfg := makeConfig(t, root, minimalYAML+`
all:
  - "@mid:build"
`)
	makeConfig(t, mid, minimalYAML+`
build:
  - "@../deep:compile"
`)
	makeConfig(t, deep, minimalYAML+`
compile:
  - ["go", "build"]
`)

	result, err := expandTargetRefs(cfg.Commands["all"].Cmds, cfg, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}
	leaves := flatLeaves(result)
	if len(leaves) != 1 {
		t.Fatalf("got %d leaves, want 1", len(leaves))
	}
	if leaves[0].dir != deep {
		t.Errorf("dir = %q, want %q", leaves[0].dir, deep)
	}
}

func TestExpandTargetRefs_NestedRef_InvalidSyntax(t *testing.T) {
	root := t.TempDir()
	cfg := makeConfig(t, root, minimalYAML+`
bad:
  - "@nocolon"
`)

	_, err := expandTargetRefs(cfg.Commands["bad"].Cmds, cfg, map[string]bool{})
	if err == nil {
		t.Fatal("expected error for missing colon separator")
	}
}

func TestExpandTargetRefs_NestedRef_MissingConfig(t *testing.T) {
	root := t.TempDir()
	cfg := makeConfig(t, root, minimalYAML+`
build:
  - "@nonexistent:build"
`)

	_, err := expandTargetRefs(cfg.Commands["build"].Cmds, cfg, map[string]bool{})
	if err == nil {
		t.Fatal("expected error for missing nested config directory")
	}
}

func TestExpandTargetRefs_NestedRef_MissingTarget(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub")

	cfg := makeConfig(t, root, minimalYAML+`
build:
  - "@sub:nothere"
`)
	makeConfig(t, sub, minimalYAML)

	_, err := expandTargetRefs(cfg.Commands["build"].Cmds, cfg, map[string]bool{})
	if err == nil {
		t.Fatal("expected error for target not found in nested config")
	}
}

func TestExpandTargetRefs_NestedRef_CircularReference(t *testing.T) {
	root := t.TempDir()
	a := filepath.Join(root, "a")
	b := filepath.Join(root, "b")

	cfgA := makeConfig(t, a, minimalYAML+`
build:
  - "@../b:build"
`)
	makeConfig(t, b, minimalYAML+`
build:
  - "@../a:build"
`)

	visited := map[string]bool{cfgA.Path + ":build": true}
	_, err := expandTargetRefs(cfgA.Commands["build"].Cmds, cfgA, visited)
	if err == nil {
		t.Fatal("expected circular reference error")
	}
}

func TestExpandTargetRefs_SameConfigRef(t *testing.T) {
	root := t.TempDir()
	cfg := makeConfig(t, root, minimalYAML+`
compile:
  - ["go", "build"]
all:
  - ["operator", "compile"]
`)

	result, err := expandTargetRefs(cfg.Commands["all"].Cmds, cfg, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}
	leaves := flatLeaves(result)
	if len(leaves) != 1 {
		t.Fatalf("got %d leaves, want 1", len(leaves))
	}
	if leaves[0].args[0] != "go" || leaves[0].args[1] != "build" {
		t.Errorf("unexpected args: %v", leaves[0].args)
	}
	if leaves[0].dir != "" {
		t.Errorf("dir should be empty for same-config refs, got %q", leaves[0].dir)
	}
}

func TestExpandTargetRefs_SequentialSubTargetInParallelParent(t *testing.T) {
	root := t.TempDir()
	cfg := makeConfig(t, root, minimalYAML+`
install:
  1: ["go", "build"]
  2: ["go", "install", "."]
all:
  - ["go", "test", "./..."]
  - ["operator", "install"]
`)

	result, err := expandTargetRefs(cfg.Commands["all"].Cmds, cfg, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}
	// "all" has two top-level nodes: a leaf and a sequential sub-group.
	if len(result) != 2 {
		t.Fatalf("got %d top-level nodes, want 2", len(result))
	}
	if result[0].cmd == nil {
		t.Fatal("node 0 should be a leaf")
	}
	if result[1].sub == nil {
		t.Fatal("node 1 should be a sub-group")
	}
	if !result[1].sub.sequential {
		t.Error("node 1 sub-group should be sequential")
	}
	if len(result[1].sub.nodes) != 2 {
		t.Fatalf("sub-group has %d nodes, want 2", len(result[1].sub.nodes))
	}
}

func TestExpandTargetRefs_ParallelSubTargetInSequentialParent(t *testing.T) {
	root := t.TempDir()
	cfg := makeConfig(t, root, minimalYAML+`
test:
  - ["go", "test", "./cmd/a"]
  - ["go", "test", "./cmd/b"]
deploy:
  1: ["operator", "test"]
  2: ["go", "deploy"]
`)

	result, err := expandTargetRefs(cfg.Commands["deploy"].Cmds, cfg, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}
	// "deploy" has two top-level nodes: a parallel sub-group and a leaf.
	if len(result) != 2 {
		t.Fatalf("got %d top-level nodes, want 2", len(result))
	}
	if result[0].sub == nil {
		t.Fatal("node 0 should be a sub-group")
	}
	if result[0].sub.sequential {
		t.Error("node 0 sub-group should be parallel (not sequential)")
	}
	if len(result[0].sub.nodes) != 2 {
		t.Fatalf("sub-group has %d nodes, want 2", len(result[0].sub.nodes))
	}
	if result[1].cmd == nil {
		t.Fatal("node 1 should be a leaf")
	}
}
