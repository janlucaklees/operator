import type { Window } from "../window";
import type { RunResult } from "../scheduler";

export interface OutputStrategy {
  /** Called on every window state change while the run is in progress. */
  onUpdate(window: Window): void;
  /** Called once, after every unit has settled. */
  finish(result: RunResult): void;
}

export interface RunSummary {
  target: string;
  success: boolean;
  totalCommands: number;
  failedCount: number;
  skippedCount: number;
  durationMs: number;
}

export function summarize(target: string, result: RunResult): RunSummary {
  const started = result.windows
    .map((w) => w.startedAt)
    .filter((t): t is number => t !== null);
  const finished = result.windows
    .map((w) => w.finishedAt)
    .filter((t): t is number => t !== null);
  const durationMs =
    started.length && finished.length
      ? Math.max(...finished) - Math.min(...started)
      : 0;
  return {
    target,
    success: result.success,
    totalCommands: result.windows.length,
    failedCount: result.windows.filter((w) => w.status === "failed").length,
    skippedCount: result.windows.filter((w) => w.status === "skipped").length,
    durationMs,
  };
}
