Commit the staged changes with the `sop:commit` skill. It defines the message format; follow it.

Three things differ from a normal commit:

- Everything is already formatted, linted and staged, and all of it belongs in this commit. Do not format, lint, stage or unstage anything.
- Nobody can answer questions. Where the diff does not show the reason for a change, keep the message short instead of guessing.
- Do not push. This run has no permission for it; whoever started `finalize` pushes.

If you do not have that skill, write a Conventional Commits message: a type prefix and an imperative title of at most 72 characters, a short summary, then the reasons. Never use `--no-verify`.
