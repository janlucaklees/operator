/**
 * `operator workspace list` — enumerates existing workspaces for the repo, new
 * relative to the Go implementation (which only had create/remove).
 */

import { workspaceNameFromBranch } from "./paths";
import * as git from "./git";

export interface WorkspaceInfo {
  name: string;
  branch: string;
  path: string;
  head: string;
  dirty: boolean;
}

export async function listWorkspaces(
  repoRoot: string,
): Promise<WorkspaceInfo[]> {
  const worktrees = await git.listWorktrees(repoRoot);
  const results: WorkspaceInfo[] = [];

  for (const w of worktrees) {
    const name = w.branch ? workspaceNameFromBranch(w.branch) : null;
    if (!name || !w.branch) continue;
    results.push({
      name,
      branch: w.branch,
      path: w.path,
      head: w.head.slice(0, 8),
      dirty: await git.isDirty(w.path),
    });
  }

  return results;
}
