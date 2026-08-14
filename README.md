# Pi harness prototype

The smallest working prototype of an AI development harness: [Pi](https://pi.dev)
as the runtime, Claude as the model, and this repository's skills as
version-controlled files the interactive session picks up automatically.

No orchestration, subagents, planning system, or custom UI — just Pi
configured to run in this project with one example skill so you can verify
discovery end to end.

This lives alongside the (unrelated, untouched) Go `operator` CLI in this
same repo root. Ignore `internal/`, `main.go`, `go.mod`, etc. for the
purposes of this prototype.

## Structure

```
.pi/settings.json        # project-local Pi config: pins Anthropic/Claude as the default model
.agents/skills/           # version-controlled skills, one directory per skill
  pi-check/SKILL.md       # example skill used to verify discovery works
  setup-release-please/   # sets up Release Please + a lefthook commit-msg gate in a target repo
```

Skills use the [Agent Skills standard](https://pi.dev/docs/latest/skills)
(`SKILL.md` with `name`/`description` frontmatter), so they aren't coupled
to Pi specifically — the same directories are also a valid skills source for
Claude Code.

## Installation

Pi is not vendored into this repo; install it globally once:

```bash
npm install -g --ignore-scripts @earendil-works/pi-coding-agent
# or: bun add -g --ignore-scripts @earendil-works/pi-coding-agent
# or: curl -fsSL https://pi.dev/install.sh | sh
```

## Authentication

Either set an API key before starting pi:

```bash
export ANTHROPIC_API_KEY=sk-ant-...
```

or authenticate interactively on first run with `/login` (Claude Pro/Max
subscription or API key).

## Starting the harness

```bash
cd operator      # this repo
pi
```

`.pi/settings.json` pins the provider/model (`anthropic` /
`claude-sonnet-5`) so you land in a Claude session without picking a model
manually — override anytime with `/model`.

On first run, Pi will ask to **trust this project** because of
`.pi/settings.json` and `.agents/skills/`. Accept it (or pass `--approve`)
so the project-local config and skills actually load.

## Adding new skills

Create `.agents/skills/<your-skill-name>/SKILL.md` with `name` and
`description` frontmatter plus instructions in the body. Pi discovers it on
next start; no registration step needed. See the existing `pi-check` skill
as a template, and [Pi's skills docs](https://pi.dev/docs/latest/skills)
for the full spec (optional `scripts/`, `references/`, `assets/`,
`allowed-tools`, etc.).

## Verifying the example skill

Start `pi` in this directory and ask it to run the `pi-check` skill (or
invoke it directly with `/skill:pi-check`). It should respond with exactly:

```
pi-check: ok (loaded from .agents/skills/pi-check/SKILL.md)
```

If you see that, project-local skill discovery is working.
