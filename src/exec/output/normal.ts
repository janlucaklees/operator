/**
 * Live multi-window execution UI: an animated, in-place-redrawing status list on
 * a real TTY (spinner + elapsed time per command, full output dumped for any
 * failure once everything settles), or a raw streaming passthrough on non-TTY
 * (e.g. piped output, CI logs) — mirrors the Go implementation's TTY/non-TTY
 * split in `internal/ui/windowset.go`.
 */

import type { Window, WindowStatus } from "../window";
import type { OutputStrategy } from "./types";

const SPINNER = ["⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"];
const REDRAW_INTERVAL_MS = 120;

export function createNormalOutput(): OutputStrategy {
  return process.stdout.isTTY
    ? createAnimatedOutput()
    : createPassthroughOutput();
}

function statusSymbol(status: WindowStatus, frame: number): string {
  switch (status) {
    case "pending":
      return "·";
    case "running":
      return SPINNER[frame % SPINNER.length]!;
    case "passed":
      return "\x1b[32m✓\x1b[0m";
    case "failed":
      return "\x1b[31m✗\x1b[0m";
    case "skipped":
      return "\x1b[33m–\x1b[0m";
  }
}

function createAnimatedOutput(): OutputStrategy {
  const order: Window[] = [];
  const known = new Set<string>();
  let frame = 0;
  let linesDrawn = 0;
  let timer: ReturnType<typeof setInterval> | null = null;

  function redraw(): void {
    if (linesDrawn > 0) process.stdout.write(`\x1b[${linesDrawn}A`);
    for (const w of order) {
      const elapsed = w.startedAt
        ? ((w.finishedAt ?? Date.now()) - w.startedAt) / 1000
        : null;
      const suffix = elapsed !== null ? ` (${elapsed.toFixed(1)}s)` : "";
      process.stdout.write(
        `\x1b[2K${statusSymbol(w.status, frame)} ${w.label}${suffix}\n`,
      );
    }
    linesDrawn = order.length;
  }

  function ensureTimer(): void {
    if (timer) return;
    timer = setInterval(() => {
      frame++;
      redraw();
    }, REDRAW_INTERVAL_MS);
  }

  return {
    onUpdate(window) {
      if (!known.has(window.id)) {
        known.add(window.id);
        order.push(window);
      }
      ensureTimer();
    },
    finish(result) {
      if (timer) {
        clearInterval(timer);
        timer = null;
      }
      redraw();
      for (const w of result.windows) {
        if (w.status === "failed") {
          process.stdout.write(
            `\n\x1b[31m── ${w.label} (exit ${w.exitCode}) ──\x1b[0m\n`,
          );
          process.stdout.write(w.coloredText() + "\n");
        }
      }
      process.stdout.write(
        result.success
          ? "\n\x1b[32mAll targets passed.\x1b[0m\n"
          : "\n\x1b[31mSome targets failed.\x1b[0m\n",
      );
    },
  };
}

function createPassthroughOutput(): OutputStrategy {
  const printedLines = new Map<string, number>();
  const announced = new Set<string>();

  function flush(window: Window): void {
    const lines = window.plainText().split("\n");
    const completeCount =
      window.status === "running" ? lines.length - 1 : lines.length;
    const already = printedLines.get(window.id) ?? 0;
    for (let i = already; i < completeCount; i++) {
      process.stdout.write(`[${window.label}] ${lines[i]}\n`);
    }
    printedLines.set(window.id, Math.max(already, completeCount));
  }

  return {
    onUpdate(window) {
      if (!announced.has(window.id) && window.status === "running") {
        announced.add(window.id);
        process.stdout.write(`[${window.label}] $ ${window.cmd.join(" ")}\n`);
      }
      flush(window);
    },
    finish(result) {
      for (const w of result.windows) {
        flush(w);
        if (w.status === "failed")
          process.stdout.write(`[${w.label}] FAILED (exit ${w.exitCode})\n`);
        else if (w.status === "skipped")
          process.stdout.write(`[${w.label}] SKIPPED (dependency failed)\n`);
      }
      process.stdout.write(
        result.success ? "All targets passed.\n" : "Some targets failed.\n",
      );
    },
  };
}
