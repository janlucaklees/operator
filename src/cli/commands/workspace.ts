import { loadConfig, ConfigNotFoundError } from "../../config";
import { repoRoot } from "../../workspace/git";
import { createWorkspace } from "../../workspace/create";
import {
  removeWorkspace,
  WorkspaceDirtyError,
  WorkspaceNotFoundError,
} from "../../workspace/remove";
import { listWorkspaces } from "../../workspace/list";
import type { WorkspaceSpawnConfig } from "../../config/schema";
import type { ParsedArgs } from "../args";

async function optionalSpawnConfig(): Promise<
  WorkspaceSpawnConfig | undefined
> {
  try {
    const { config } = await loadConfig();
    return config.workspace;
  } catch (err) {
    if (err instanceof ConfigNotFoundError) return undefined;
    throw err;
  }
}

export async function workspaceCreateCommand(name: string): Promise<number> {
  const root = await repoRoot();
  const spawnConfig = await optionalSpawnConfig();
  const result = await createWorkspace({ repoRoot: root, name, spawnConfig });
  console.log(
    `${result.reused ? "Reused" : "Created"} workspace "${name}" at ${result.path} (branch ${result.branch})`,
  );
  return 0;
}

export async function workspaceRemoveCommand(
  name: string,
  args: ParsedArgs,
): Promise<number> {
  const root = await repoRoot();
  try {
    const result = await removeWorkspace({
      repoRoot: root,
      name,
      force: Boolean(args.flags.force),
      deleteBranch: Boolean(args.flags["delete-branch"]),
    });
    console.log(`Removed workspace "${name}" (${result.path}).`);
    if (!result.branchDeleted) {
      console.log(
        `Branch "${result.branch}" was left in place. Delete it with: git branch -d ${result.branch}`,
      );
    }
    return 0;
  } catch (err) {
    if (
      err instanceof WorkspaceNotFoundError ||
      err instanceof WorkspaceDirtyError
    ) {
      console.error(err.message);
      return 1;
    }
    throw err;
  }
}

export async function workspaceListCommand(args: ParsedArgs): Promise<number> {
  const root = await repoRoot();
  const workspaces = await listWorkspaces(root);

  if (args.flags.json) {
    console.log(JSON.stringify(workspaces, null, 2));
    return 0;
  }

  if (workspaces.length === 0) {
    console.log("No workspaces found.");
    return 0;
  }

  for (const w of workspaces) {
    console.log(
      `${w.dirty ? "*" : " "} ${w.name.padEnd(24)} ${w.branch.padEnd(30)} ${w.head}  ${w.path}`,
    );
  }
  return 0;
}
