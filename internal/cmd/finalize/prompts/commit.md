All changes are already formatted, linted, and staged. Do not format, lint, or stage anything yourself — your only job is to review the staged diff and create the commit.

Write the commit message in this format:

<title>

<summary>

<paragraph per group of changes>

Each section is separated by a blank line.

Title: short and precise, past tense, states what was achieved at the level of intent — not what files were touched. 72 characters or fewer, no period at the end.
Good: "Replaced string role field with proper RBAC system"
Bad: "Updated user.py" (describes a file, not a change), "Refactoring and some bug fixes" (vague, combines unrelated things)

Summary: always present. One or two sentences giving a high-level description of what was achieved, so a reader skimming git history can judge in seconds whether this commit is relevant without opening the diff.

Paragraphs: one paragraph per logical group of changes. Each paragraph explains what that group did and why it was done — the diff already shows the mechanics, the paragraph should capture the reasoning that would otherwise be lost. Group by shared reasoning, not by layer or file; if two sets of changes serve different purposes but happen to be in the same commit, give them separate paragraphs. The goal is a message that helps with debugging and future decisions, not just a description of the diff.

Trailers: add a Co-Authored-By trailer identifying the actual AI tool and model that assisted, not a placeholder, formatted as:
Co-Authored-By: <AI tool name> <model name> <noreply@provider-domain>
