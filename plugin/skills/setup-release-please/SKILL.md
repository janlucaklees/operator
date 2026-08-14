---
name: setup-release-please
description: Set up Release Please (GitHub Actions, single unified version) in a project, plus a commit-msg hook enforcing the Conventional Commits header Release Please depends on. Defaults to lefthook, but detects and can work with an already-installed hook manager (husky, pre-commit, simple-git-hooks, overcommit, native git hooks) instead of forcing a migration. Use when asked to set up automated releases/versioning, "add release please", "configure semantic release", or similar for a given repo. Always confirms the primary language with the user before writing any config — never assumes it silently.
---

# Setup Release Please

Sets up [Release Please](https://github.com/googleapis/release-please) for a
target repo: GitHub Actions workflow, config + manifest for a single unified
version across every language present, and a commit-msg hook that gates
commits on the Conventional Commits header Release Please parses.

Fixed for this skill, not configurable per run:

- **CI**: GitHub Actions only.
- **Versioning shape**: one unified version for the whole repo (single
  `packages["."]` entry + `extra-files` for secondary ecosystems). Never
  independent per-package versioning.
- **Git hooks**: [lefthook](https://github.com/evilmartians/lefthook) by
  default. If the repo already has a different hook manager installed, the
  user chooses between migrating to lefthook or integrating the check into
  what's already there — see step 8.

Explicitly out of scope — do not do these as part of this skill:

- Writing or editing commit-message documentation/SOP for the target repo.
  A separate commit skill (respecting Release Please's notation) covers that.
- Deploy or Docker-image-publish workflows.
- Installing any hook manager's binary or adding it as a project dependency —
  document the requirement, don't run installers or touch the target
  project's dependency manifest.
- Removing or disabling an existing hook manager on the user's behalf —
  point at what needs to go (`references/hook-manager-map.md`), let the user
  do the removal.

## Steps

**1. Locate the repo and default branch**

```
git rev-parse --show-toplevel
git symbolic-ref refs/remotes/origin/HEAD   # or ask if this fails / no remote yet
```

**2. Detect ecosystems present**

Scan the repo root and one level into common subdirs (`frontend/`,
`backend/`, `server/`, `api/`, `web/`, ...) for the manifest files listed in
`references/release-type-map.md` (`package.json`, `pyproject.toml`,
`Cargo.toml`, `pom.xml`, `composer.json`, `go.mod`, `*.gemspec`, `*.csproj`,
`build.gradle*`, etc).

**3. Confirm the primary language — always, no exceptions**

Present what was detected and your best guess at the primary language, and
get explicit confirmation (or a correction) from the user before writing
anything. If detection is ambiguous (multiple strong candidates, or nothing
recognizable), say so and ask directly. Never proceed on an assumption here
— this decision drives the `release-type` for the whole repo.

**4. Resolve release-types**

Using `references/release-type-map.md`:

- Primary language → its `release-type` (fall back to `simple` if
  unsupported by Release Please).
- Every other detected ecosystem → an `extra-files` entry syncing its
  version field, per the recipe in the table. If a secondary ecosystem's
  recipe requires guessing at a file/pattern (e.g. Ruby, Gradle), confirm
  the exact path with the user rather than assuming.

**5. Determine the seed version**

- If the primary manifest already has a version field, use it.
- Also check `git tag` for existing `vX.Y.Z` tags — if present and higher
  than the manifest's version, flag the mismatch and ask which is correct.
- Greenfield repo, no version anywhere, no tags: ask, don't default silently
  (a reasonable suggestion is `0.1.0`, but confirm).

**6. Write config + manifest**

Copy from `assets/` into the target repo root, filling placeholders:

- `assets/release-please-config.json` → `release-please-config.json`
  (fill `release-type`; if there are no secondary ecosystems, remove the
  `extra-files` key entirely rather than leaving an empty/placeholder array)
- `assets/release-please-manifest.json` → `.release-please-manifest.json`
  (fill the seed version)

**7. Write the workflow**

Copy `assets/workflows/release-please.yml` →
`.github/workflows/release-please.yml` (create the directory if needed),
filling the default branch name.

Flag as a manual follow-up (do not attempt it yourself): if any other
workflow needs to trigger off the tag Release Please creates, the repo needs
a PAT stored as a secret (e.g. `RELEASE_PLEASE_TOKEN`) — the default
`GITHUB_TOKEN` cannot trigger downstream workflows from the tag it pushes.
If nothing downstream depends on the tag, the default token is fine and this
can be skipped.

**8. Confirm the hook manager situation**

Scan for hints — never branch on these alone, they're context for the
question you ask next:

- `lefthook.yml` at repo root
- `.husky/` directory, or `"husky"` in `package.json`
  dependencies/devDependencies/scripts
- `.pre-commit-config.yaml` at repo root
- `"simple-git-hooks"` key in `package.json`
- `.overcommit.yml` at repo root
- `git config core.hooksPath` set to something other than `.git/hooks`
- Non-`.sample` files already present in `.git/hooks/`

State what was found (or that nothing was found), and ask the user to
confirm which hook manager, if any, is actually in use. If something
unfamiliar turns up that isn't in `references/hook-manager-map.md`, treat it
the same way — say so and ask rather than guessing.

Based on the answer:

- **Nothing in use** → continue to step 9, install lefthook fresh.
- **lefthook already in use** → continue to step 9; only the new block gets
  appended, nothing else touched.
- **A different manager confirmed** → stop before writing anything hook-related
  and let the user choose:
  1. **Migrate to lefthook** (recommended) — the user removes/disables the
     old manager themselves, per the removal steps in
     `references/hook-manager-map.md` for that manager (don't do this for
     them — it usually means editing a dependency manifest). Once they
     confirm it's gone, continue to step 9.
  2. **Integrate into the current setup** — leave the existing manager in
     place; use that manager's recipe in `references/hook-manager-map.md` to
     add the Conventional Commits check natively. Skip step 9.

**9. Write the lefthook commit-msg hook** (lefthook path only)

- No `lefthook.yml` in the target repo yet → copy `assets/lefthook.yml` in
  as-is.
- `lefthook.yml` already exists → open it and add only the `commit-msg` →
  `conventional-commit-format` block from the template into it. Leave every
  other hook already configured there untouched.
- If the target repo already has its own commit-type documentation (e.g. a
  commit-format SOP), align the hook's allowed-types list with that doc
  instead of the template's default list — the hook should enforce what the
  repo actually documents, not override it.
- Tell the user: install the `lefthook` binary for their platform, then run
  `lefthook install`. Do not run installers or edit the dependency manifest
  yourself.

**9a. Write the native commit-msg check** (integrate-into-current-setup path only)

Follow the recipe for the confirmed manager in
`references/hook-manager-map.md`. Every recipe wires the manager's
commit-msg hook up to run `assets/conventional-commit-check.sh` (copy that
script into the target repo first, e.g. under `scripts/`, and make it
executable) — apply the same allowed-types alignment against the repo's own
commit-format docs as in step 9 if such docs exist. Tell the user about any
install/reinstall command that manager needs (e.g. `simple-git-hooks` needs
`npx simple-git-hooks` re-run after editing `package.json`) — don't run it
yourself.

**10. Wire the hook install into the project's setup procedure**

Look for a documented setup/bootstrap procedure a new contributor would run:
a Makefile/justfile target (`setup`, `install`, `bootstrap`), a script
(`scripts/setup.sh`, `bootstrap.sh`), or a README "Setup"/"Getting Started"
section.

- Procedure exists → add the relevant install step to it, matching the
  existing style (another line in the target/script, another step in the
  README): `lefthook install` on the lefthook path, or the manager's own
  install/reinstall command on the native-integration path.
- No procedure found → nothing to wire in; the manual note from step 9/9a is
  the only guidance given.

**11. Report back**

Short summary: files written/edited, which hook path was taken (lefthook
fresh install / lefthook migration / integrated into `<manager>`), and the
manual follow-ups outstanding (PAT secret if needed, old hook manager
removal if migrating, binary install + hook-install command if no setup
procedure absorbed it).
