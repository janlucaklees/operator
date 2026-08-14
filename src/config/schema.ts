/**
 * The `operator.config.ts` config format.
 *
 * A target is a plain tree of nodes: a `cmd` leaf runs one command, a `group`
 * node runs its children either sequentially or in parallel. Because the
 * config is real TypeScript, nesting is just function composition and
 * cross-file references are just imports — there is exactly one mechanism
 * for both, unlike the old YAML format's split same-config/nested-config
 * syntax.
 */

import { isAbsolute, resolve } from "node:path";
import { validateConfig } from "./validate";

export interface CmdNode {
  kind: "cmd";
  cmd: string[];
  cwd: string;
  label: string;
}

export interface GroupNode {
  kind: "group";
  mode: "sequential" | "parallel";
  children: TargetNode[];
  label?: string;
}

export type TargetNode = CmdNode | GroupNode;

/** Builds a spawn command for the workspace's editor/terminal/agent, given the new workspace's path and name. */
export type SpawnBuilder = (ctx: { path: string; name: string }) => string[];

/** Builds the terminal's spawn command, given the workspace context and the already-built agent command. */
export type TerminalSpawnBuilder = (ctx: {
  path: string;
  name: string;
  agentCmd: string[];
}) => string[];

export interface WorkspaceSpawnConfig {
  /** Defaults to `["zeditor", "-n", path]`. */
  editor?: SpawnBuilder;
  /** Defaults to `["claude", "--plugin-dir", <operator plugin path>]`, run with cwd set to the workspace path. */
  agent?: SpawnBuilder;
  /** Defaults to `["footclient", "--no-wait", "--working-directory", path, ...agentCmd]`. */
  terminal?: TerminalSpawnBuilder;
}

export interface OperatorConfig {
  targets: Record<string, TargetNode>;
  workspace?: WorkspaceSpawnConfig;
}

export interface CmdOptions {
  /** Relative to the directory `makeHelpers()` was created with, or absolute. Defaults to that directory. */
  cwd?: string;
  /** Defaults to the joined command string. Used for display in the execution UI. */
  label?: string;
}

export interface GroupOptions {
  label?: string;
}

/**
 * Creates `cmd`/`sequential`/`parallel`/`defineConfig` helpers bound to a config file's
 * directory, so every `cmd()` defined in that file defaults to running in that directory —
 * this replaces the old Go implementation's post-hoc tree-walk that stamped working
 * directories onto inlined nested-config commands after the fact.
 *
 * Usage: `const { cmd, sequential, parallel, defineConfig } = makeHelpers(import.meta.dir);`
 */
export function makeHelpers(dir: string) {
  function cmd(args: string[], opts: CmdOptions = {}): CmdNode {
    if (args.length === 0) {
      throw new Error("cmd() requires at least one argument (the executable)");
    }
    return {
      kind: "cmd",
      cmd: args,
      cwd: opts.cwd ? resolveCwd(dir, opts.cwd) : dir,
      label: opts.label ?? args.join(" "),
    };
  }

  function sequential(
    children: TargetNode[],
    opts: GroupOptions = {},
  ): GroupNode {
    return { kind: "group", mode: "sequential", children, label: opts.label };
  }

  function parallel(
    children: TargetNode[],
    opts: GroupOptions = {},
  ): GroupNode {
    return { kind: "group", mode: "parallel", children, label: opts.label };
  }

  function defineConfig(config: OperatorConfig): OperatorConfig {
    validateConfig(config);
    return config;
  }

  return { cmd, sequential, parallel, defineConfig };
}

function resolveCwd(dir: string, cwd: string): string {
  return isAbsolute(cwd) ? cwd : resolve(dir, cwd);
}
