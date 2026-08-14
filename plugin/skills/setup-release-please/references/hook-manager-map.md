# Hook Manager Map

Used by step 8 (and 9/9a) of the main skill: recognizing which hook manager
a repo already has, and — per manager — how to either remove it (migrate to
lefthook) or wire the Conventional Commits check into it natively (integrate
path).

The check itself is shared across every manager:
`assets/conventional-commit-check.sh`. It reads the commit message file path
from `$1`, lets `Merge ` commits through unchanged, and rejects any header
that doesn't match:

```
^(feat|fix|chore|docs|style|refactor|perf|test|build|ci|revert)(\([a-zA-Z0-9_./-]+\))?!?: .+
```

For the integrate path, copy this script into the target repo (e.g.
`scripts/conventional-commit-check.sh`) and make it executable before
wiring any recipe below to it.

## lefthook

Handled directly by step 9 of the main skill — not covered here.

## husky

- **Detection**: `.husky/` directory, or `"husky"` in `package.json`
  dependencies/devDependencies, or a `"prepare": "husky"` (or
  `husky install`) script.
- **Integrate**: create `.husky/commit-msg` (executable) that calls
  `scripts/conventional-commit-check.sh "$1"`. If `.husky/commit-msg`
  already exists, append the call rather than overwriting it.
- **Migrate off (user does this)**: delete `.husky/`, remove the `"husky"`
  dependency and the `prepare` script from `package.json`.

## pre-commit (Python)

- **Detection**: `.pre-commit-config.yaml` at repo root.
- **Integrate**: add a `repo: local` hook entry:
  ```yaml
  - repo: local
    hooks:
      - id: conventional-commit-format
        name: Conventional Commit format
        entry: scripts/conventional-commit-check.sh
        language: script
        stages: [commit-msg]
  ```
- **Migrate off (user does this)**: run `pre-commit uninstall
  --hook-type commit-msg` (or `pre-commit uninstall` for all hook types),
  then remove `.pre-commit-config.yaml` or just the commit-msg entries from
  it if other hook types stay in use.

## simple-git-hooks

- **Detection**: `"simple-git-hooks"` key in `package.json`.
- **Integrate**: add `"commit-msg": "sh scripts/conventional-commit-check.sh $1"`
  under the existing `simple-git-hooks` key. Tell the user to re-run
  `npx simple-git-hooks` afterward — don't run it yourself.
- **Migrate off (user does this)**: remove the `"simple-git-hooks"` key from
  `package.json` and the `simple-git-hooks` dependency, then re-run
  `npx simple-git-hooks` (or manually delete the installed hook files under
  `.git/hooks/`) so stale hooks don't linger.

## overcommit (Ruby)

- **Detection**: `.overcommit.yml` at repo root.
- **Integrate**: overcommit has no built-in Conventional Commits check.
  Point the user at adding a custom `CommitMsg` hook
  (`.git-hooks/commit_msg/conventional_commit.rb`) enabled via
  `.overcommit.yml`, that shells out to
  `scripts/conventional-commit-check.sh $1`. Flag this file for the user to
  review before relying on it — it's Ruby glue, not a straight copy like the
  other recipes.
- **Migrate off (user does this)**: run `overcommit --uninstall`, then
  remove `.overcommit.yml`.

## Native / custom git hooks

- **Detection**: non-`.sample` files already present in `.git/hooks/`, or
  `git config core.hooksPath` set to something other than `.git/hooks`.
- **Integrate**: append a call to
  `scripts/conventional-commit-check.sh "$1"` to the existing `commit-msg`
  file (create it, executable, if absent) at whatever path `core.hooksPath`
  points to, or `.git/hooks/commit-msg` if unset. Never overwrite an
  existing hook file's contents — append.
- **Migrate off (user does this)**: delete or empty the `commit-msg` file at
  that path, and unset `core.hooksPath` if it was pointed somewhere other
  than `.git/hooks` (`git config --unset core.hooksPath`).

## Unrecognized manager

If a repo shows clear signs of hook management (an unfamiliar config file,
an unusual `core.hooksPath`) that isn't one of the above, don't guess —
report what was found and ask the user directly how they'd like to proceed.
