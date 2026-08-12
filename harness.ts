#!/usr/bin/env bun

import { spawn, spawnSync } from "node:child_process";
import { writeFileSync, existsSync, readFileSync } from "node:fs";

const MAX_REVIEW_CYCLES = 5;
const MAX_LINT_CYCLES = 5;

const REVIEW_FEEDBACK_PROMPT = (findings: string) => `
Codex reviewed your changes and found issues.

Please fix these findings:

${findings}
`;

const LINT_ERRORS_PROMPT = (lintOutput: string) => `
Linting failed.

Please fix the lint errors below:

${lintOutput}
`;

const COMMIT_PROMPT = `
Run final git checks.
Review the current diff.
Create a clean git commit with a good commit message.
`;

// No prompt: interactive session (optionally resuming). With a prompt: non-interactive, streamed live, returns stdout.
async function runClaude(
  prompt?: string,
  continueSession = false,
): Promise<string | undefined> {
  if (prompt === undefined) {
    spawnSync("claude", continueSession ? ["--continue"] : [], {
      stdio: "inherit",
    });
    return undefined;
  }

  const result = await runStreaming("claude", ["-p", prompt]);
  return result.stdout;
}

// Prints output live as it arrives while also capturing it for later inspection.
function runStreaming(
  command: string,
  args: string[],
): Promise<{ stdout: string; stderr: string; status: number | null }> {
  return new Promise((resolve) => {
    const child = spawn(command, args);
    let stdout = "";
    let stderr = "";

    child.stdout.on("data", (chunk: Buffer) => {
      process.stdout.write(chunk);
      stdout += chunk;
    });

    child.stderr.on("data", (chunk: Buffer) => {
      process.stderr.write(chunk);
      stderr += chunk;
    });

    child.on("close", (status) => {
      resolve({ stdout, stderr, status });
    });
  });
}

// // planning and implementation
// console.log('1. Start Claude: plan, approve, implement.');
// await runClaude();

// // Code Review
// for (let i = 1; i <= MAX_REVIEW_CYCLES; i++) {
//   console.log(`2.${i}. Running Codex review...`);

//   const review = await runStreaming('codex', ['review', '--uncommitted']);

//   if (
//     review.stdout.includes('NO_FINDINGS') ||
//     review.stdout.includes('There are no staged, unstaged, or untracked code changes to review.')
//   ) {
//     console.log('Codex found no issues.');
//     break;
//   }

//   console.log('Passing review feedback to Claude...');
//   await runClaude(REVIEW_FEEDBACK_PROMPT(review.stdout), true);
// }

// // Open Claude for human review
// console.log('3. Human review in Claude.');
// await runClaude(undefined, true);

// Format and Lint
for (let i = 1; i <= MAX_LINT_CYCLES; i++) {
  console.log(`4.${i}. Formatting...`);
  spawnSync("make", ["format"]);

  console.log(`4.${i}. Linting...`);

  const lint = await runStreaming("make", ["check"]);

  if (lint.status === 0) {
    console.log("Lint passed.");
    break;
  }

  const lintOutput = `${lint.stdout}\n${lint.stderr}`;

  console.log("Passing lint errors to Claude...");
  await runClaude(LINT_ERRORS_PROMPT(lintOutput), true);
}

// Commit
console.log("5. Commit with Claude.");
await runClaude(COMMIT_PROMPT, true);

// Merge
console.log("6. Merge master.");
spawnSync("git", ["checkout", "master"]);
const merge = spawnSync("git", ["merge", "--no-ff", "-"], { encoding: "utf8" });

if (merge.status !== 0) {
  console.error("Merge conflict. Resolve manually and re-run.");
  console.error(merge.stdout);
  console.error(merge.stderr);
  process.exit(1);
}

console.log("Done.");
