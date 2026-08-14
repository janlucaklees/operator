/**
 * Shared workspace path/branch derivation — fixes the Go implementation's
 * duplicated formula (start.go and remove.go each independently reimplemented
 * this) by giving every caller a single source of truth.
 */

import { basename, dirname, join } from "node:path";

export interface WorkspaceLocation {
  name: string;
  path: string;
  branch: string;
}

export const WORKSPACE_BRANCH_PREFIX = "workspace/";

/** One workspace = one sibling directory `<repoDirName>.workspace-<name>` = one branch `workspace/<name>`. */
export function resolveWorkspace(
  repoRoot: string,
  name: string,
): WorkspaceLocation {
  const repoName = basename(repoRoot);
  const parentDir = dirname(repoRoot);
  return {
    name,
    path: join(parentDir, `${repoName}.workspace-${name}`),
    branch: `${WORKSPACE_BRANCH_PREFIX}${name}`,
  };
}

/** Extracts the workspace name from a branch, if it follows the `workspace/<name>` convention. */
export function workspaceNameFromBranch(branch: string): string | null {
  return branch.startsWith(WORKSPACE_BRANCH_PREFIX)
    ? branch.slice(WORKSPACE_BRANCH_PREFIX.length)
    : null;
}
