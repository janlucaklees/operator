/**
 * `operator workspace create <name>` — create-or-reuse a worktree/branch, then
 * spawn the editor/terminal/agent for it. Spawn commands are configurable via
 * `operator.config.ts`'s optional `workspace` section (defaulting to zeditor +
 * footclient + `claude --plugin-dir <operator plugin>`).
 */

import { resolveWorkspace, type WorkspaceLocation } from "./paths";
import * as git from "./git";
import type { WorkspaceSpawnConfig } from "../config/schema";
import { resolvePluginDir } from "../cli/plugin";

export interface CreateOptions {
  repoRoot: string;
  name: string;
  spawnConfig?: WorkspaceSpawnConfig;
}

export interface CreateResult {
  path: string;
  branch: string;
  reused: boolean;
}

export async function createWorkspace(
  opts: CreateOptions,
): Promise<CreateResult> {
  const loc = resolveWorkspace(opts.repoRoot, opts.name);

  const worktrees = await git.listWorktrees(opts.repoRoot);
  const reused = worktrees.some((w) => w.path === loc.path);

  if (!reused) {
    const hasBranch = await git.branchExists(opts.repoRoot, loc.branch);
    await git.addWorktree(opts.repoRoot, loc.path, loc.branch, !hasBranch);
  }

  spawnWorkspace(loc, opts.spawnConfig);

  return { path: loc.path, branch: loc.branch, reused };
}

function spawnWorkspace(
  loc: WorkspaceLocation,
  spawnConfig?: WorkspaceSpawnConfig,
): void {
  const ctx = { path: loc.path, name: loc.name };
  const editorCmd = (spawnConfig?.editor ?? defaultEditor)(ctx);
  const agentCmd = (spawnConfig?.agent ?? defaultAgent)(ctx);
  const terminalCmd = (spawnConfig?.terminal ?? defaultTerminal)({
    ...ctx,
    agentCmd,
  });

  spawnDetached(editorCmd);
  spawnDetached(terminalCmd);
}

function defaultEditor(ctx: { path: string }): string[] {
  return ["zeditor", "-n", ctx.path];
}

function defaultAgent(_ctx: { path: string }): string[] {
  return ["claude", "--plugin-dir", resolvePluginDir()];
}

function defaultTerminal(ctx: { path: string; agentCmd: string[] }): string[] {
  return [
    "footclient",
    "--no-wait",
    "--working-directory",
    ctx.path,
    ...ctx.agentCmd,
  ];
}

function spawnDetached(cmd: string[]): void {
  const [file, ...args] = cmd;
  if (!file) return;
  try {
    const proc = Bun.spawn([file, ...args], {
      stdio: ["ignore", "ignore", "ignore"],
      detached: true,
    });
    proc.unref();
  } catch (err) {
    console.error(
      `Failed to spawn "${cmd.join(" ")}": ${(err as Error).message}`,
    );
  }
}
