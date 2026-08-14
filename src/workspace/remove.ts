/**
 * `operator workspace remove <name>` — reverses `create`. Adds real safety
 * checks the Go implementation lacked: refuses to remove a workspace with
 * uncommitted/untracked changes unless `--force`, and leaves the branch alone
 * by default (matching Go) with an explicit opt-in `--delete-branch` to also
 * clean that up.
 */

import { resolveWorkspace } from "./paths";
import * as git from "./git";

export interface RemoveOptions {
  repoRoot: string;
  name: string;
  force?: boolean;
  deleteBranch?: boolean;
}

export interface RemoveResult {
  path: string;
  branch: string;
  branchDeleted: boolean;
}

export class WorkspaceNotFoundError extends Error {}
export class WorkspaceDirtyError extends Error {}

export async function removeWorkspace(
  opts: RemoveOptions,
): Promise<RemoveResult> {
  const loc = resolveWorkspace(opts.repoRoot, opts.name);

  const worktrees = await git.listWorktrees(opts.repoRoot);
  const existing = worktrees.find((w) => w.path === loc.path);
  if (!existing) {
    throw new WorkspaceNotFoundError(
      `No workspace named "${opts.name}" found at ${loc.path}`,
    );
  }

  if (!opts.force && (await git.isDirty(loc.path))) {
    throw new WorkspaceDirtyError(
      `Workspace "${opts.name}" has uncommitted or untracked changes. Commit/stash them, or re-run with --force.`,
    );
  }

  await git.removeWorktree(opts.repoRoot, loc.path, Boolean(opts.force));

  let branchDeleted = false;
  if (opts.deleteBranch) {
    await git.deleteBranch(opts.repoRoot, loc.branch, Boolean(opts.force));
    branchDeleted = true;
  }

  return { path: loc.path, branch: loc.branch, branchDeleted };
}
