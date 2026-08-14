---
name: setup-release-please
description: Set up Release Please (GitHub Actions, single unified version) in a project, plus a lefthook commit-msg hook enforcing the Conventional Commits header Release Please depends on. Use when asked to set up automated releases/versioning, "add release please", "configure semantic release", or similar for a given repo. Always confirms the primary language with the user before writing any config — never assumes it silently.
---

# Setup Release Please

Sets up [Release Please](https://github.com/googleapis/release-please) for a
target repo: GitHub Actions workflow, config + manifest for a single unified
version across every language present, and a lefthook `commit-msg` hook that
gates commits on the Conventional Commits header Release Please parses.

Fixed for this skill, not configurable per run:

- **CI**: GitHub Actions only.
- **Versioning shape**: one unified version for the whole repo (single
  `packages["."]` entry + `extra-files` for secondary ecosystems). Never
  independent per-package versioning.
- **Git hooks**: [lefthook](https://github.com/evilmartians/lefthook) only.

Explicitly out of scope — do not do these as part of this skill:

- Writing or editing commit-message documentation/SOP for the target repo.
  A separate commit skill (respecting Release Please's notation) covers that.
- Deploy or Docker-image-publish workflows.
- Installing the `lefthook` binary or adding it as a project dependency —
  document the requirement, don't run installers or touch the target
  project's dependency manifest.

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

**8. Write the lefthook commit-msg hook**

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

**9. Report back**

Short summary: files written/edited, and the manual follow-ups outstanding
(PAT secret if needed, lefthook binary install + `lefthook install`).
