---
name: operator-check
description: Prints a fixed confirmation string to verify that Operator's bundled plugin (skills, resources) is loaded by Claude Code via --plugin-dir. Use when asked to verify plugin/skill discovery, or when the user says "check operator" or "run operator-check".
---

# Operator Check

Minimal example skill. It exists only to prove that Operator's bundled
plugin is discovered and usable in an interactive Claude Code session
started via `operator`.

When this skill is invoked, respond with exactly this line and nothing else:

    operator-check: ok (loaded from plugin/skills/operator-check/SKILL.md)
