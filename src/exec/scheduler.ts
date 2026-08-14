/**
 * Runs an ExecUnit graph respecting `dependsOn` edges. A unit whose dependencies
 * didn't all pass is marked "skipped" and never spawned — this is what makes
 * "sequential" mean sequential (a later step never starts after an earlier one
 * fails) while a sibling parallel branch still runs and reports fully, matching
 * the Go implementation's `Run()` semantics (full-set settle, not early-exit).
 */

import type { ExecUnit } from "./plan";
import { Window } from "./window";
import { bunPtyAdapter, type PtyAdapter } from "./pty";

export interface RunResult {
  windows: Window[];
  success: boolean;
}

export interface SchedulerOptions {
  adapter?: PtyAdapter;
  cols?: number;
  rows?: number;
  /** Fired whenever a window's state changes (started, received data, finished, or skipped). */
  onUpdate?: (window: Window) => void;
}

export async function runUnits(
  units: ExecUnit[],
  opts: SchedulerOptions = {},
): Promise<RunResult> {
  const adapter = opts.adapter ?? bunPtyAdapter;
  const cols = opts.cols ?? 80;
  const rows = opts.rows ?? 24;

  const windows = new Map<string, Window>();
  for (const unit of units) {
    windows.set(unit.id, new Window(unit.id, unit.label, unit.cmd, unit.cwd));
  }

  const running = new Map<string, Promise<boolean>>();

  function runUnit(unit: ExecUnit): Promise<boolean> {
    const existing = running.get(unit.id);
    if (existing) return existing;

    const promise = (async (): Promise<boolean> => {
      const depsOk = await Promise.all(unit.dependsOn.map(runUnit));
      const window = windows.get(unit.id)!;

      if (depsOk.some((ok) => !ok)) {
        window.status = "skipped";
        opts.onUpdate?.(window);
        return false;
      }

      window.status = "running";
      window.startedAt = Date.now();
      opts.onUpdate?.(window);

      const exitCode = await new Promise<number>((resolveExit) => {
        const handle = adapter.spawn({
          cmd: unit.cmd,
          cwd: unit.cwd,
          cols,
          rows,
        });
        handle.onData((chunk) => {
          window.feed(chunk);
          opts.onUpdate?.(window);
        });
        handle.onExit((code) => resolveExit(code));
      });

      window.exitCode = exitCode;
      window.status = exitCode === 0 ? "passed" : "failed";
      window.finishedAt = Date.now();
      opts.onUpdate?.(window);
      return exitCode === 0;
    })();

    running.set(unit.id, promise);
    return promise;
  }

  await Promise.all(units.map(runUnit));

  const allWindows = [...windows.values()];
  return {
    windows: allWindows,
    success: allWindows.every((w) => w.status === "passed"),
  };
}
