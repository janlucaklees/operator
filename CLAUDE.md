# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Goal

**operator** is a dev tool for:
1. Managing project instances via git worktrees (create/open/remove isolated workspaces per task)
2. Script/task orchestration — a `make`-target replacement driven by `operatorrc.yaml`
3. Agent skill selection
4. Eventually, a full harness on top of the above

## Status: Go implementation (legacy) + TypeScript Claude Code launcher (current direction)

This repo currently holds two things:

- **The Go implementation** (root `.go` files, `internal/`) — the original, fully working implementation of the goal above. Everything documented in the rest of this file describes it. It's being treated as **legacy in language/implementation only** — nothing it does is being dropped or deprioritized, it's just not where new work goes. Until the rewrite reaches parity, this is the source of truth for how `operator` actually behaves.
- **A TypeScript CLI** (`src/`, `plugin/`, root `package.json`) — the new direction: `operator` is a thin launcher for the real Claude Code CLI (`claude --plugin-dir <bundled plugin>`), not a separate runtime. Operator's skills live in `plugin/skills/` as version-controlled files shipped with the package, loaded via Claude Code's `--plugin-dir`. No API keys, no Agent SDK, no custom chat UI — usage stays on the user's Claude subscription. See `README.md` for structure, setup, and usage — not duplicated here. As it grows, it's expected to absorb the worktree management, orchestration, and skill-selection functionality the Go code provides today.

## Commands

**Build and install:**
```bash
make build          # Build the binary
make install        # Install to $GOPATH/bin
go build            # Direct build
go install .        # Direct install
```

**Testing:**
```bash
go test ./...                    # Run all tests
go test ./internal/ui            # Run specific package tests
go test -run TestName ./...      # Run specific test
```

**Code quality:**
```bash
go fmt ./...        # Format all code
go vet ./...        # Run linter
go mod tidy         # Tidy dependencies
```

The project's own commands (defined in operatorrc.yaml) use these under the hood and can be executed via `operator <target>`. See the config section below.

## Architecture

*(Go implementation — see Status above for how this relates to the TypeScript Claude Code launcher.)*

**operator** is a CLI that orchestrates automated workflows by running an LLM agent (Claude via the claude CLI) to plan, implement, review, and finalize work. The core concept is task decomposition: break work into discrete steps, run each through an agent with constraints, and surface errors to the user.

### Main workflow
1. `operator init` — Generate an operatorrc.yaml configuration for the project
2. `operator start <name>` — Create (or reuse) a git worktree workspace for a task, open it in an editor and a terminal running the agent
3. `operator work <project-folder>` — Work through ticket files in `tasks/<project-folder>/`, running implement → review → finalize per ticket
4. `operator plan [prompt]` — Generate a work plan
5. `operator review` — Have an agent review pending changes
6. `operator finalize` — Format, lint, and commit via agent
7. `operator remove <name>` — Remove a worktree workspace created by `start`

### Worktree workspaces (`start` / `remove`)
`start <name>` resolves the repo root, then creates a sibling directory `<repo>.workspace-<name>` as a git worktree on branch `workspace/<name>` (reused if it already exists). It opens the worktree in `zeditor` and spawns `footclient` running the agent (`claude --continue`) in that directory, both detached. `remove <name>` reverses this: it derives the same workspace path from the repo root and name, and runs `git worktree remove` on it. Both commands assume the `zeditor`/`footclient` binaries are on PATH — this is JLK's environment, not a project dependency.

### Ticket-driven `work`
`work <project-folder>` reads `tasks/<project-folder>/*.md`, skipping `STATUS.md` and any file without a leading numeric ordinal in its filename, then sorts by that ordinal. Each ticket file carries YAML frontmatter (`status`, `session-id`) tracked by `internal/ticket`; `work` skips tickets already `Done`, and reuses (or generates) a `session-id` so an interrupted run resumes the same agent session. For each pending ticket it sets status to `In Progress`, runs the agent against `internal/cmd/work/prompts/implement-task.md` (headless via `ui.Run` with the session ID, or interactive with a fresh `--continue`-able session if `--interactive` is passed), marks the ticket `Done`, then runs `review.Run` and `finalize.Run` before moving to the next ticket.

### Package structure

**`internal/agent/`** — Agent abstraction for Claude CLI
- `Agent` interface: `Cmd(opts)`, `Classify(prompt, opts)`, `Name()`, `Binary()`
- `claude/` — Implementation that builds `claude` CLI commands with prompts, system context, session IDs, output formats, etc.
- Agent options control what tools are allowed, which model to use, output format (text/JSON), and schema validation.

**`internal/config/`** — Configuration loading and validation
- Reads `operatorrc.yaml` (or `operatorrc.yml`) from cwd or git root
- Parses command targets: either parallel lists (`- [cmd, ...]`) or sequential maps (`1: [cmd, ...], 2: [cmd, ...]`)
- Validates required `format` and `check` command lists
- Stores retry/cycle counts for lint and review loops
- Same-config target references like `["operator", "build"]` are expanded to their configured commands (breadth-first, visited set prevents cycles)
- Nested config references `"@path:target"` load a separate `operatorrc.yaml` from the given directory and expand the named target; commands run with their working directory set to the nested config's directory

**`internal/cmd/`** — Command implementations
- `run` — Execute a named target with optional format (normal/JSON/XML); handles parallel and sequential execution
- `start` — Create/reuse a worktree workspace and open it in an editor + agent terminal (see above)
- `remove` — Tear down a worktree workspace created by `start`
- `work` — Drive the ticket-by-ticket implement → review → finalize loop for a project folder (see above)
- `plan`, `review`, `finalize` — Wrapper commands that invoke the agent with appropriate prompts and system context
- `generate` — Create an operatorrc.yaml from a template
- `test`, `testview` — Development/test harness

**`internal/ticket/`** — Ticket file metadata
- Reads/writes YAML frontmatter (`status`, `session-id`) on ticket markdown files, used by `work` to track progress and resume agent sessions
- `NewSessionID` generates a UUIDv4 for `claude --session-id`

**`internal/ui/`** — Terminal output and parallel command execution
- `WindowSet` — Runs multiple commands in parallel (or sequential with early stop on failure), displaying each in a rolling PTY-based terminal window
  - On TTY: animates as a TUI with running status dots and full output on failure
  - On non-TTY: streams raw output
  - Supports structured output formats (JSON, XML) for AI agent consumption
- `window` — One command's PTY session, capturing lines, ANSI escape sequences, and exit code
  - Interprets CSI sequences (cursor movement, erase-in-line) to track what a terminal would show
  - Handles incomplete escape sequences split across read chunks
- `outputStrategy` interface — Pluggable output formatters (normal TUI, JSON, XML)
  - JSON: `{"commands": [{"command": [...], "exit_code": N, "output": "..."}]}`
  - XML: `<command cmd="..." exit_code="N"><stdout>...</stdout></command>` with actual newlines (not entity-escaped)
- Structured output (JSON/XML) includes only commands that exited with non-zero status for better AI token efficiency

**`main.go`** — Entry point and dispatch
- Parses subcommand and flags (e.g., `-j`/`--json`, `-x`/`--xml`)
- Loads config or prompts to generate one
- Delegates to command handlers

### Key design decisions

1. **Agent as CLI bridge** — The Agent interface builds `claude` CLI commands; the agent process itself is responsible for prompt rendering, tool integration, and session management. operator only orchestrates when/how to invoke it.

2. **PTY-based output capture** — WindowSet runs commands in a PTY, not pipes, so subprocesses see a terminal and format output accordingly (colors, progress bars, progress overwrites). The window interpreter handles escape sequences to track actual terminal state.

3. **Target expansion** — Targets in operatorrc.yaml can reference other targets in two ways. Same-config refs (`["operator", "build"]`) inline the named target's commands from the current config. Nested config refs (`"@path:target"`) load a separate `operatorrc.yaml` from a subdirectory and inline its target's commands, with each command's working directory set to that subdirectory. Both forms expand recursively; a `configPath:targetName` visited set prevents cycles across configs.

4. **Structured output for AI** — JSON and XML output include only failed commands to reduce token overhead and surface the most important information for AI consumption.

## Testing

Tests are in `*_test.go` files:
- `internal/ui/windowset_test.go` — PTY output parsing (ANSI escape sequences, line handling, carriage returns), output strategy formatting (JSON, XML), command execution and exit codes
- `internal/config/config_test.go` — config loading/parsing (target expansion, nested config refs, validation)
- `internal/cmd/run/run_test.go` — target execution against configs loaded via `config.LoadDir`

Key test utilities:
- `feedChunks(w, ...)` — Push data through `window.feed()` simulating PTY read chunks
- `StripANSI()` — Remove escape sequences for assertion

Run `go test ./...` to run all tests. No special test infrastructure is needed; the project uses stdlib `testing` only.

- Go code: there is no `make test` target on purpose. New dependencies need JLK's OK; the charmbracelet packages already in `go.sum` may be used directly.

## Configuration

### operatorrc.yaml

Defines command targets (format, check, build, custom) and behavior:

```yaml
format:
  - ["go", "fmt", "./..."]

check:
  - ["go", "vet", "./..."]

build:
  - ["go", "build"]

install:
  1: ["operator", "build"]    # Sequential: run "build" first
  2: ["go", "install", "."]    # Then install

# Nested config reference: run the "build" target from ./frontend/operatorrc.yaml,
# with commands executing in ./frontend/ as their working directory.
all:
  - "@frontend:build"
  - ["operator", "build"]

lint_cycles: 3      # Retry format/check loops (default 3)
review_cycles: 3    # Retry review refinement (default 3)
classify_attempts: 3 # Retry classification of review output (default 3)
```

Targets are either:
- **Parallel** (list): all commands run concurrently
- **Sequential** (integer-keyed map): commands run one at a time, stopping on first failure

The `format` and `check` commands are required. All other keys become available targets via `operator <name>`.

**Nested config references** use the syntax `"@<path>:<target>"` as a quoted string entry in a target list (parallel or sequential). The path is relative to the current config file's directory — no leading `./` needed, though `../` works for parent-relative paths. The referenced directory must contain its own valid `operatorrc.yaml`. Commands from the nested target run with their working directory set to that directory, so relative paths in those commands resolve correctly. Nesting is recursive — a nested config can itself reference further nested configs. Circular references are detected and reported as errors.

## Common tasks

**Run a target:**
```bash
operator build              # Run the "build" target
operator build -j           # JSON output
operator build -x           # XML output
```

**Run in interactive mode:**
```bash
operator work . --interactive
```

**Format and lint (if configured):**
```bash
operator format
operator check
```

## Notes for future work

- The Agent interface abstracts over different LLM clients. Currently only Claude is implemented; Codex placeholder exists in `internal/agent/codex/`.
- Prompt content lives in `internal/cmd/*/prompts/` as markdown files.
- The config loader searches cwd first, then git root, allowing flexible deployment (per-project or monorepo-wide config).
- `harness.ts` at the repo root is a superseded Bun/TypeScript prototype of the plan → review → lint → commit → merge loop this Go tool now implements. It's not built or run as part of the project — don't treat it as a live entry point. It predates and is unrelated to the current TypeScript Claude Code launcher (`src/`, `plugin/`) described in Status above — both happen to be TS-at-root, but only the latter is the active direction.
