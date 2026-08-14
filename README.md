# Operator

`operator` is a thin launcher for [Claude Code](https://claude.com/claude-code)
that loads a bundled, version-controlled plugin — so any project directory
gets Operator's skills without copying anything into `~/.claude`, the
project itself, or any other unmanaged config location.

This lives alongside the (unrelated, untouched) Go `operator` CLI in this
same repo root. Ignore `internal/`, `main.go`, `go.mod`, etc. for the
purposes of this TypeScript CLI.

## What it does

```bash
operator [...args]
```

resolves the absolute path to Operator's bundled plugin (`plugin/`, shipped
inside this package) and runs:

```bash
claude --plugin-dir <absolute-path-to-plugin> [...args]
```

- stdin/stdout/stderr are inherited, so Claude runs as a normal interactive
  session — no extra UI, no agent loop of Operator's own.
- the current working directory is untouched, so Claude operates on
  whatever project you ran `operator` from.
- Claude's exit code is passed through.
- all arguments you give `operator` are forwarded to `claude` unchanged, e.g.:

  ```bash
  operator                # plain interactive session
  operator --model opus   # forwarded to claude
  operator --continue     # forwarded to claude
  ```

This is not the Claude Agent SDK and does not talk to the Anthropic API
directly — it shells out to the real `claude` CLI, so usage stays on your
existing Claude subscription.

## Structure

    plugin/
      .claude-plugin/plugin.json   # plugin manifest
      skills/                      # version-controlled skills, one directory per skill
        commit/                    # stage + commit the current thread's work
        setup-release-please/      # set up Release Please + a lefthook commit-msg gate
        operator-check/            # example skill used to verify plugin discovery

Skills use the [Agent Skills](https://docs.claude.com/en/docs/claude-code/skills)
format (`SKILL.md` with `name`/`description` frontmatter, optional
`references/`, `assets/`).

## Plugin resolution

`operator`'s plugin directory is resolved relative to its own installed
module location (`import.meta.url`), never `process.cwd()` or a hardcoded
path. This makes it work the same way whether `operator` is:

- run directly from this repo during development
- installed globally
- installed via npm/pnpm
- symlinked by a package manager (module loaders resolve symlinks before
  setting `import.meta.url`, so the resolved path always points at the real
  installed location)

See `src/cli/plugin.ts` (`resolvePluginDir`) and `src/cli/claude.ts`.

## Installation

```bash
bun install
bun link      # or: npm install -g .
```

`operator` requires the `claude` CLI to already be installed and
authenticated (Claude subscription or API key, same as any normal Claude
Code usage) — see Claude Code's own setup docs for that.

## Commit hooks

Commit messages are checked against Conventional Commits (required by
Release Please) via a [lefthook](https://github.com/evilmartians/lefthook)
`commit-msg` hook. Install the `lefthook` binary for your platform, then
run once per clone:

```bash
lefthook install
```

## Other commands

Target-running and workspace management are unaffected and stay behind
explicit subcommands (they do **not** run through the bare `operator`
invocation, which is reserved for launching Claude):

```bash
operator run <target> [-j|--json] [-x|--xml] [--full]
operator workspace create <name>
operator workspace remove <name> [--force] [--delete-branch]
operator workspace list [--json]
```

`operator workspace create` opens a new git worktree and spawns an editor +
terminal running `claude --plugin-dir <operator plugin>` in it by default,
configurable via `operator.config.ts`'s `workspace` section.

## Adding new skills

Create `plugin/skills/<your-skill-name>/SKILL.md` with `name` and
`description` frontmatter plus instructions in the body. Claude Code
discovers it on next `operator` invocation — no registration step needed.
See the existing skills as templates.

## Verifying the bundled plugin loads

Run `operator` in any directory and ask it to run the `operator-check`
skill (or invoke it directly, e.g. `/operator-check` if your Claude Code
version supports skill slash-invocation). It should respond with exactly:

    operator-check: ok (loaded from plugin/skills/operator-check/SKILL.md)

If you see that, the bundled plugin is being discovered correctly.
