/**
 * Structured XML output — failures-only by default, same philosophy and
 * `<command cmd="..." exit_code="N"><stdout>...</stdout></command>` shape as the
 * Go implementation (stdout content uses real newlines, not entity-escaped, to
 * stay readable for an AI consumer — matches what `operator-check-fix` expects).
 */

import type { OutputStrategy } from "./types";
import { summarize } from "./types";

export function createXmlOutput(
  target: string,
  opts: { full?: boolean } = {},
): OutputStrategy {
  return {
    onUpdate() {},
    finish(result) {
      const summary = summarize(target, result);
      const commands = result.windows.filter(
        (w) => opts.full || w.status !== "passed",
      );
      const body = commands
        .map(
          (w) =>
            `  <command cmd=${attr(w.cmd.join(" "))} status=${attr(w.status)} exit_code=${attr(String(w.exitCode ?? ""))}>\n` +
            `    <stdout>${w.fullOutput()}</stdout>\n` +
            `  </command>`,
        )
        .join("\n");
      process.stdout.write(
        `<result target=${attr(summary.target)} success=${attr(String(summary.success))} ` +
          `total_commands=${attr(String(summary.totalCommands))} failed_count=${attr(String(summary.failedCount))} ` +
          `skipped_count=${attr(String(summary.skippedCount))} duration_ms=${attr(String(summary.durationMs))}>\n` +
          (body ? body + "\n" : "") +
          `</result>\n`,
      );
    },
  };
}

function attr(value: string): string {
  return `"${value.replace(/&/g, "&amp;").replace(/"/g, "&quot;")}"`;
}
