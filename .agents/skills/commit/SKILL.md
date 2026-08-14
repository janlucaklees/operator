---
name: commit
description: Stage and commit the work from the current thread. Use when the user says "commit", "stage and commit", "commit my changes", "commit what you did", or any equivalent. Stages precisely what was worked on in this conversation — never blindly. Runs pre-commit hooks. If anything fails, reports and stops. Does nothing else.
---

## What this skill does

Exactly one thing: stage the files worked on in this thread and create a commit with a properly formatted message. No fixing, no follow-up, no post-commit actions.

## Why the message matters

A commit message's job is to aid debugging later. When something breaks and
the fix requires reading git history, the message is what tells a future
reader — human or agent — what changed and **why**, so they can tell correct
logic from a mistake. A message that only restates the diff is worthless for
that; the diff already shows the mechanics. Write every summary and paragraph
with that future debugging session in mind.

## Step 1 — Identify what to stage

Run `git status` first. Read the conversation history to understand what was worked on in this thread. Then stage accordingly:

- **If the working tree is clean relative to this thread** — all modified files belong to this commit and there's nothing unrelated going on — staging everything at once is fine.
- **If there are other changes present** (ongoing work, pre-existing edits, files from a different task) — be precise: stage only what belongs here, at whatever granularity that requires (individual files, or individual hunks within a file if part of a file was worked on and part wasn't).

The goal is a commit that contains exactly the work done in this thread, nothing more. The staging command that achieves that is the right one — there's no preferred command.

When in doubt about whether something belongs: **ask**. This is the default.

## Step 2 — Draft the commit message

Follow this format exactly:

```
<title>

<summary>

<paragraph per group of changes>

Co-Authored-By: Claude Code <model-name> <noreply@anthropic.com>
```

### Title

Starts with a Conventional Commits type prefix, followed by a short
precise description in past tense. States what was achieved at the level
of **intent** — not which files were touched. 72 characters or fewer
(including the prefix). No period.

Format: `<type>[!]: <description>`

| Type       | Use for                               | Version bump |
| ---------- | ------------------------------------- | ------------ |
| `feat`     | New feature                           | MINOR        |
| `fix`      | Bug fix                               | PATCH        |
| `perf`     | Performance improvement               | none         |
| `chore`    | Maintenance, tooling, dependencies    | none         |
| `docs`     | Documentation only                    | none         |
| `refactor` | Code restructure, no behavior change  | none         |
| `test`     | Tests only                            | none         |
| `style`    | Formatting, no logic change           | none         |
| `build`    | Build system or external dependencies | none         |
| `ci`       | CI/CD pipeline changes                | none         |
| `revert`   | Reverts a previous commit             | none         |

Append `!` after any type for a breaking change (→ MAJOR bump): `feat!`, `fix!`.

```
# Good
feat: add ICF check session list to no-study-selected state
fix: ticket query returning closed tickets for MedOps users
chore: remove deprecated role seeding helper

# Bad
Connected ICF check page to the backend  ← missing type prefix
feat: Updated user.py                    ← describes a file, not a change
fix: refactoring and some bug fixes      ← vague, mixes unrelated things
```

### Line length

Every line in the commit message — title, summary, and paragraphs — must be 80 characters or fewer. Hard-wrap body lines at 80 characters; do not let them run long. The title has a stricter cap (72 chars, above) because git log indents it.

### Summary

Always present. One or two sentences giving a high-level description of what was achieved. Its purpose: let a reader skimming git history judge in seconds whether this commit is relevant to what they're looking for.

### Paragraphs

One paragraph per logical group of changes. Explains what changed **and why** — the reasoning that would otherwise be lost. The diff shows the mechanics; the paragraph captures the intent. Group by shared reasoning, not by layer or file.

**Never invent the why.** The reasoning has to come from the conversation —
what the user asked for, a bug they described, a decision made along the way.
If the thread doesn't make the reason clear, don't guess at one to fill the
paragraph. **Ask the user instead.** A fabricated rationale is worse than a
short, honest one, because it actively misleads whoever reads the history
later trying to debug something.

### Co-Authored-By trailer

Always include when this commit was written with AI assistance. Use the model name from your system prompt — not a placeholder.

Example: `Co-Authored-By: Claude Code claude-sonnet-4-6 <noreply@anthropic.com>`

## Step 3 — Stage and commit

```bash
git add <file1> <file2> ...
git commit -m "$(cat <<'EOF'
<title>

<summary>

<paragraph(s)>

Co-Authored-By: Claude Code <model-name> <noreply@anthropic.com>
EOF
)"
```

**Never use `--no-verify`.** No exceptions — not even when hook failures are
pre-existing or unrelated to the staged changes. If the hook blocks the
commit, stop and report. Never bypass.

## If the commit fails

Report the specific failure to the user and stop. Do not retry blindly, do
not bypass the hook, and do not attempt a fix unless the user asks. If the
project defines its own recovery command for hook failures (check its
CLAUDE.md or equivalent), use that instead of re-running the failing
command directly — repeated raw re-runs tend to truncate the real error.
