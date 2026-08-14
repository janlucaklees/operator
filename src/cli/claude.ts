/**
 * Launches the installed `claude` CLI with Operator's bundled plugin loaded,
 * forwarding all arguments unchanged. This is a thin passthrough — no
 * argument parsing, no extra UI, no session management of our own.
 */

import { spawnSync } from "node:child_process";

export function buildClaudeCommand(
  pluginDir: string,
  args: string[],
): string[] {
  return ["claude", "--plugin-dir", pluginDir, ...args];
}

/** Runs claude with stdio inherited (fully interactive) and returns its exit code. */
export function runClaude(pluginDir: string, args: string[]): number {
  const [bin, ...rest] = buildClaudeCommand(pluginDir, args);
  const result = spawnSync(bin!, rest, { stdio: "inherit" });

  if (result.error) {
    if ((result.error as NodeJS.ErrnoException).code === "ENOENT") {
      console.error(
        "claude was not found on PATH. Install Claude Code first: https://claude.com/claude-code",
      );
    } else {
      console.error(result.error.message);
    }
    return 1;
  }

  return result.status ?? 1;
}
