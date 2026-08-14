/**
 * Isolates the PTY library behind a small adapter interface, so the choice of
 * implementation (currently bun-pty; spiked and confirmed to survive
 * `bun build --compile` into a standalone binary) is a contained swap if that
 * ever changes.
 */

import { spawn as spawnPty } from "bun-pty";

export interface PtySpawnOptions {
  cmd: string[];
  cwd: string;
  cols: number;
  rows: number;
  env?: Record<string, string>;
}

export interface PtyHandle {
  onData(cb: (chunk: string) => void): void;
  onExit(cb: (exitCode: number) => void): void;
  resize(cols: number, rows: number): void;
  kill(signal?: string): void;
}

export interface PtyAdapter {
  spawn(opts: PtySpawnOptions): PtyHandle;
}

export const bunPtyAdapter: PtyAdapter = {
  spawn(opts: PtySpawnOptions): PtyHandle {
    const [file, ...args] = opts.cmd;
    if (!file)
      throw new Error("PtySpawnOptions.cmd must have at least one element");
    const pty = spawnPty(file, args, {
      name: "xterm-256color",
      cols: opts.cols,
      rows: opts.rows,
      cwd: opts.cwd,
      env: opts.env ?? (process.env as Record<string, string>),
    });
    return {
      onData(cb) {
        pty.onData(cb);
      },
      onExit(cb) {
        pty.onExit(({ exitCode }) => cb(exitCode));
      },
      resize(cols, rows) {
        pty.resize(cols, rows);
      },
      kill(signal) {
        pty.kill(signal);
      },
    };
  },
};
