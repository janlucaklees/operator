/**
 * Locates and imports `operator.config.ts`: cwd first, then git root — mirrors
 * the Go implementation's `config.Load()` search order.
 */

import { join, dirname } from "node:path";
import { pathToFileURL } from "node:url";
import type { OperatorConfig } from "./schema";

export const CONFIG_FILENAME = "operator.config.ts";

export class ConfigNotFoundError extends Error {}

export interface LoadedConfig {
  config: OperatorConfig;
  path: string;
  /** Directory containing the config file — the natural root for relative target lookups. */
  dir: string;
}

export async function loadConfig(
  startDir: string = process.cwd(),
): Promise<LoadedConfig> {
  const cwdCandidate = join(startDir, CONFIG_FILENAME);
  if (await Bun.file(cwdCandidate).exists()) {
    return await importConfig(cwdCandidate);
  }

  const gitRoot = await findGitRoot(startDir);
  if (gitRoot && gitRoot !== startDir) {
    const rootCandidate = join(gitRoot, CONFIG_FILENAME);
    if (await Bun.file(rootCandidate).exists()) {
      return await importConfig(rootCandidate);
    }
  }

  throw new ConfigNotFoundError(
    `No ${CONFIG_FILENAME} found in ${startDir}${gitRoot ? ` or git root (${gitRoot})` : ""}.`,
  );
}

/** Loads a config from an explicit directory, bypassing cwd/git-root search. Used for workspace-scoped setup targets. */
export async function loadConfigFromDir(dir: string): Promise<LoadedConfig> {
  const candidate = join(dir, CONFIG_FILENAME);
  if (!(await Bun.file(candidate).exists())) {
    throw new ConfigNotFoundError(`No ${CONFIG_FILENAME} found in ${dir}.`);
  }
  return await importConfig(candidate);
}

async function importConfig(path: string): Promise<LoadedConfig> {
  const mod = (await import(pathToFileURL(path).href)) as { default?: unknown };
  if (!mod.default) {
    throw new ConfigNotFoundError(
      `${path} must have a default export (wrap it in defineConfig({...})).`,
    );
  }
  return { config: mod.default as OperatorConfig, path, dir: dirname(path) };
}

async function findGitRoot(startDir: string): Promise<string | null> {
  const proc = Bun.spawn(["git", "rev-parse", "--show-toplevel"], {
    cwd: startDir,
    stdout: "pipe",
    stderr: "ignore",
  });
  const exitCode = await proc.exited;
  if (exitCode !== 0) return null;
  return (await new Response(proc.stdout).text()).trim();
}
