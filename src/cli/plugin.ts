/**
 * Resolves the absolute path to Operator's bundled Claude Code plugin.
 *
 * Two source modes:
 * - Source/dev (`bun run`/`bun link`): `plugin/` is a real sibling directory,
 *   resolved relative to this module's own location via `import.meta.url`.
 * - Compiled (`bun build --compile`): Bun's virtual filesystem has no real
 *   `plugin/` directory to resolve a relative path against, and Bun has no
 *   working directory-embedding flag (`--asset`/`compile.assets` are
 *   documented but not functional as of Bun 1.3.11–1.3.14, verified
 *   directly). Individual files are embedded via `with { type: "file" }`
 *   imports instead — see `generate-plugin-embeds.ts` / `plugin.generated.ts`.
 *
 * Either way, `claude` runs as a separate child process that can't see Bun's
 * virtual filesystem, so the plugin is always materialized to a real,
 * version-scoped directory under the OS temp dir before being handed to
 * `--plugin-dir`. Extraction always runs (no reuse-if-exists check) so the
 * same code path is exercised in both modes, including under `bun test`.
 */

import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  renameSync,
  rmSync,
  statSync,
  writeFileSync,
} from "node:fs";
import { dirname, join, resolve } from "node:path";
import { tmpdir } from "node:os";
import { fileURLToPath } from "node:url";
import pkg from "../../package.json";
import { embeddedPluginFiles } from "./plugin.generated";

export class PluginNotFoundError extends Error {}

const PLUGIN_MANIFEST_RELPATH = ".claude-plugin/plugin.json";

export function resolvePluginDir(): string {
  const compiled = Bun.embeddedFiles.length > 0;
  const source = compiled ? embeddedSource() : devSource();

  if (source.size === 0) {
    throw new PluginNotFoundError(
      compiled
        ? "Operator's compiled binary has no embedded plugin files. It may have been built without running generate-plugin-embeds.ts first."
        : `Operator's bundled plugin directory was not found at ${devPluginDir()}.`,
    );
  }

  const version = compiled ? pkg.version : "dev";
  const target = join(tmpdir(), `operator-plugin-${version}`);
  extractAtomically(source, target);
  verifyExtraction(target, source.size);

  return target;
}

function devPluginDir(): string {
  const here = dirname(fileURLToPath(import.meta.url));
  // src/cli/plugin.ts -> src/cli -> src -> package root -> plugin
  return resolve(here, "..", "..", "plugin");
}

/** plugin/-relative path -> absolute path to read real file content from. */
function devSource(): Map<string, string> {
  const dir = devPluginDir();
  const files = new Map<string, string>();
  if (!existsSync(dir)) return files;

  for (const rel of readdirSync(dir, { recursive: true }) as string[]) {
    const abs = join(dir, rel);
    if (statSync(abs).isFile()) {
      files.set(rel.split("\\").join("/"), abs);
    }
  }
  return files;
}

/** plugin/-relative path -> embedded (`/$bunfs/...`) path to read content from. */
function embeddedSource(): Map<string, string> {
  return new Map(Object.entries(embeddedPluginFiles));
}

/**
 * Writes `source` into a fresh staging dir, then swaps it into place at
 * `target`. `renameSync` only succeeds onto an empty/missing path, so any
 * previous extraction at `target` is removed first — this leaves a brief
 * window where `target` doesn't exist, but never a torn/partial write of
 * individual files, which was the actual failure mode being guarded against.
 */
function extractAtomically(source: Map<string, string>, target: string): void {
  const staging = mkdtempSync(join(tmpdir(), "operator-plugin-staging-"));

  for (const [relPath, absSourcePath] of source) {
    const dest = join(staging, relPath);
    mkdirSync(dirname(dest), { recursive: true });
    writeFileSync(dest, readFileSync(absSourcePath));
  }

  rmSync(target, { recursive: true, force: true });
  renameSync(staging, target);
}

function verifyExtraction(target: string, expectedCount: number): void {
  const manifestPath = join(target, PLUGIN_MANIFEST_RELPATH);
  const actualCount = (readdirSync(target, { recursive: true }) as string[]).filter(
    (rel) => statSync(join(target, rel)).isFile(),
  ).length;

  if (!existsSync(manifestPath) || actualCount !== expectedCount) {
    throw new PluginNotFoundError(
      `Operator's extracted plugin at ${target} looks incomplete (expected ` +
        `${expectedCount} files, found ${actualCount}, or missing ${PLUGIN_MANIFEST_RELPATH}).`,
    );
  }
}
