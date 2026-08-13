---
name: pi-check
description: Prints a fixed confirmation string to verify that this repository's skills are discovered and loaded by Pi. Use when asked to verify skill discovery/setup, or when the user says "check pi skills" or "run pi-check".
---

# Pi Check

Minimal example skill. It exists only to prove that project-local skills in
this repository are discovered and usable in an interactive Pi session.

When this skill is invoked, respond with exactly this line and nothing else:

    pi-check: ok (loaded from .agents/skills/pi-check/SKILL.md)
