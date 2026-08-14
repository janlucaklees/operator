/**
 * Structured JSON output — failures-only by default (token efficiency for AI
 * consumption), matching the shape the existing `operator-check-fix` Claude Code
 * skill already parses from the Go implementation: `{"commands": [...]}`.
 * `--full` opts into including passed commands too.
 */

import type { OutputStrategy } from "./types";
import { summarize } from "./types";

export function createJsonOutput(
  target: string,
  opts: { full?: boolean } = {},
): OutputStrategy {
  return {
    onUpdate() {},
    finish(result) {
      const commands = result.windows
        .filter((w) => opts.full || w.status !== "passed")
        .map((w) => ({
          command: w.cmd,
          label: w.label,
          status: w.status,
          exit_code: w.exitCode,
          output: w.fullOutput(),
        }));
      const summary = summarize(target, result);
      process.stdout.write(
        JSON.stringify(
          {
            summary: {
              target: summary.target,
              success: summary.success,
              total_commands: summary.totalCommands,
              failed_count: summary.failedCount,
              skipped_count: summary.skippedCount,
              duration_ms: summary.durationMs,
            },
            commands,
          },
          null,
          2,
        ) + "\n",
      );
    },
  };
}
