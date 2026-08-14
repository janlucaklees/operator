/**
 * Thin wrapper over the `git` binary (via Bun.spawn — no git library dependency,
 * same approach the Go implementation uses via `exec.Command("git", ...)`).
 */

export interface WorktreeEntry {
  path: string;
  branch: string | null;
  head: string;
  bare: boolean;
  detached: boolean;
}

export async function repoRoot(cwd: string = process.cwd()): Promise<string> {
  const proc = Bun.spawn(["git", "rev-parse", "--show-toplevel"], {
    cwd,
    stdout: "pipe",
    stderr: "pipe",
  });
  const [out, code] = await Promise.all([
    new Response(proc.stdout).text(),
    proc.exited,
  ]);
  if (code !== 0)
    throw new Error(
      `not inside a git repository (run from within one): ${cwd}`,
    );
  return out.trim();
}

export async function listWorktrees(
  repoRoot: string,
): Promise<WorktreeEntry[]> {
  const proc = Bun.spawn(["git", "worktree", "list", "--porcelain"], {
    cwd: repoRoot,
    stdout: "pipe",
    stderr: "pipe",
  });
  const [out, code, err] = await Promise.all([
    new Response(proc.stdout).text(),
    proc.exited,
    new Response(proc.stderr).text(),
  ]);
  if (code !== 0) throw new Error(`git worktree list failed: ${err.trim()}`);
  return parsePorcelain(out);
}

export async function branchExists(
  repoRoot: string,
  branch: string,
): Promise<boolean> {
  const proc = Bun.spawn(["git", "rev-parse", "--verify", "--quiet", branch], {
    cwd: repoRoot,
    stdout: "ignore",
    stderr: "ignore",
  });
  return (await proc.exited) === 0;
}

export async function addWorktree(
  repoRoot: string,
  path: string,
  branch: string,
  createBranch: boolean,
): Promise<void> {
  const args = createBranch
    ? ["worktree", "add", path, "-b", branch]
    : ["worktree", "add", path, branch];
  const proc = Bun.spawn(["git", ...args], {
    cwd: repoRoot,
    stdout: "inherit",
    stderr: "pipe",
  });
  const [code, err] = await Promise.all([
    proc.exited,
    new Response(proc.stderr).text(),
  ]);
  if (code !== 0)
    throw new Error(err.trim() || `git worktree add failed (exit ${code})`);
}

export async function removeWorktree(
  repoRoot: string,
  path: string,
  force: boolean,
): Promise<void> {
  const args = force
    ? ["worktree", "remove", "--force", path]
    : ["worktree", "remove", path];
  const proc = Bun.spawn(["git", ...args], {
    cwd: repoRoot,
    stdout: "inherit",
    stderr: "pipe",
  });
  const [code, err] = await Promise.all([
    proc.exited,
    new Response(proc.stderr).text(),
  ]);
  if (code !== 0)
    throw new Error(err.trim() || `git worktree remove failed (exit ${code})`);
}

export async function deleteBranch(
  repoRoot: string,
  branch: string,
  force: boolean,
): Promise<void> {
  const proc = Bun.spawn(["git", "branch", force ? "-D" : "-d", branch], {
    cwd: repoRoot,
    stdout: "inherit",
    stderr: "pipe",
  });
  const [code, err] = await Promise.all([
    proc.exited,
    new Response(proc.stderr).text(),
  ]);
  if (code !== 0)
    throw new Error(err.trim() || `git branch delete failed (exit ${code})`);
}

export async function isDirty(worktreePath: string): Promise<boolean> {
  const proc = Bun.spawn(["git", "status", "--porcelain"], {
    cwd: worktreePath,
    stdout: "pipe",
    stderr: "pipe",
  });
  const [out, code, err] = await Promise.all([
    new Response(proc.stdout).text(),
    proc.exited,
    new Response(proc.stderr).text(),
  ]);
  if (code !== 0) throw new Error(err.trim() || "git status failed");
  return out.trim().length > 0;
}

function parsePorcelain(text: string): WorktreeEntry[] {
  const entries: WorktreeEntry[] = [];
  let current: Partial<WorktreeEntry> | null = null;

  for (const line of text.split("\n")) {
    if (line.startsWith("worktree ")) {
      if (current) entries.push(finalize(current));
      current = { path: line.slice("worktree ".length) };
    } else if (current && line.startsWith("HEAD ")) {
      current.head = line.slice("HEAD ".length);
    } else if (current && line.startsWith("branch ")) {
      current.branch = line
        .slice("branch ".length)
        .replace(/^refs\/heads\//, "");
    } else if (current && line === "bare") {
      current.bare = true;
    } else if (current && line === "detached") {
      current.detached = true;
    }
  }
  if (current) entries.push(finalize(current));
  return entries;
}

function finalize(entry: Partial<WorktreeEntry>): WorktreeEntry {
  return {
    path: entry.path ?? "",
    branch: entry.branch ?? null,
    head: entry.head ?? "",
    bare: entry.bare ?? false,
    detached: entry.detached ?? false,
  };
}
