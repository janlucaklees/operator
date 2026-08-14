import { describe, expect, test } from "bun:test";
import { runUnits } from "./scheduler";
import type { ExecUnit } from "./plan";
import type { PtyAdapter, PtyHandle } from "./pty";

interface ScriptEntry {
  exitCode: number;
  output?: string;
  delayMs?: number;
}

/** A deterministic, no-real-process PtyAdapter for exercising the scheduler in isolation. */
function fakeAdapter(
  script: Record<string, ScriptEntry>,
  spawnLog: string[],
): PtyAdapter {
  return {
    spawn(opts) {
      const key = opts.cmd.join(" ");
      spawnLog.push(key);
      const entry = script[key] ?? { exitCode: 0 };
      let dataCb: ((chunk: string) => void) | null = null;
      let exitCb: ((code: number) => void) | null = null;
      const handle: PtyHandle = {
        onData(cb) {
          dataCb = cb;
        },
        onExit(cb) {
          exitCb = cb;
        },
        resize() {},
        kill() {},
      };
      // Always defer at least one tick — a real PTY spawn is never synchronous,
      // and firing onExit before the caller registers its listener (as would
      // happen here with a truly synchronous fake) is a bug class worth not
      // reintroducing.
      setTimeout(() => {
        if (entry.output) dataCb?.(entry.output);
        exitCb?.(entry.exitCode);
      }, entry.delayMs ?? 0);
      return handle;
    },
  };
}

function unit(id: string, cmd: string, dependsOn: ExecUnit[] = []): ExecUnit {
  return { id, cmd: cmd.split(" "), cwd: "/tmp", label: id, dependsOn };
}

describe("runUnits", () => {
  test("independent units all run and pass", async () => {
    const spawnLog: string[] = [];
    const a = unit("a", "a");
    const b = unit("b", "b");
    const result = await runUnits([a, b], {
      adapter: fakeAdapter({}, spawnLog),
    });
    expect(result.success).toBe(true);
    expect(result.windows.map((w) => w.status).sort()).toEqual([
      "passed",
      "passed",
    ]);
    expect(spawnLog.sort()).toEqual(["a", "b"]);
  });

  test("a unit only runs after its dependency settles", async () => {
    const order: string[] = [];
    const script: Record<string, ScriptEntry> = {
      a: { exitCode: 0, delayMs: 20 },
      b: { exitCode: 0 },
    };
    const spawnLog: string[] = [];
    const a = unit("a", "a");
    const b = unit("b", "b", [a]);
    const result = await runUnits([a, b], {
      adapter: fakeAdapter(script, spawnLog),
      onUpdate: (w) => {
        if (w.status === "running") order.push(w.id);
      },
    });
    expect(result.success).toBe(true);
    expect(order).toEqual(["a", "b"]);
    expect(spawnLog).toEqual(["a", "b"]);
  });

  test("a failing dependency skips (never spawns) its dependent, without failing an independent sibling", async () => {
    const script: Record<string, ScriptEntry> = { a: { exitCode: 1 } };
    const spawnLog: string[] = [];
    const a = unit("a", "a");
    const b = unit("b", "b", [a]); // depends on failing a
    const c = unit("c", "c"); // independent sibling
    const result = await runUnits([a, b, c], {
      adapter: fakeAdapter(script, spawnLog),
    });

    expect(result.success).toBe(false);
    const byId = Object.fromEntries(result.windows.map((w) => [w.id, w]));
    expect(byId.a!.status).toBe("failed");
    expect(byId.b!.status).toBe("skipped");
    expect(byId.c!.status).toBe("passed");
    expect(spawnLog).not.toContain("b"); // skipped units are never spawned
    expect(spawnLog).toContain("c");
  });

  test("parallel branches genuinely overlap (a slow unit doesn't block a fast independent one)", async () => {
    const script: Record<string, ScriptEntry> = {
      slow: { exitCode: 0, delayMs: 50 },
      fast: { exitCode: 0 },
    };
    const spawnLog: string[] = [];
    const slow = unit("slow", "slow");
    const fast = unit("fast", "fast");
    const finishOrder: string[] = [];
    const result = await runUnits([slow, fast], {
      adapter: fakeAdapter(script, spawnLog),
      onUpdate: (w) => {
        if (w.status === "passed") finishOrder.push(w.id);
      },
    });
    expect(result.success).toBe(true);
    expect(finishOrder).toEqual(["fast", "slow"]);
  });

  test("a dependent with multiple dependencies waits for all of them", async () => {
    const spawnLog: string[] = [];
    const a = unit("a", "a");
    const b = unit("b", "b");
    const c = unit("c", "c", [a, b]);
    const running = new Set<string>();
    let cStartedAfterBoth = false;
    const result = await runUnits([a, b, c], {
      adapter: fakeAdapter({}, spawnLog),
      onUpdate: (w) => {
        if (w.status === "passed") running.add(w.id);
        if (w.id === "c" && w.status === "running") {
          cStartedAfterBoth = running.has("a") && running.has("b");
        }
      },
    });
    expect(result.success).toBe(true);
    expect(cStartedAfterBoth).toBe(true);
  });
});
