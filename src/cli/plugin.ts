/**
 * Resolves the absolute path to Operator's bundled Claude Code plugin
 * (`plugin/`), relative to this module's own location rather than
 * `process.cwd()` — so it resolves correctly regardless of how `operator`
 * was invoked (dev checkout, global install, npm/pnpm, symlinked bin).
 */

import { existsSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

export class PluginNotFoundError extends Error {}

/** `fromUrl` defaults to this module's own `import.meta.url`; overridable for tests. */
export function resolvePluginDir(fromUrl: string = import.meta.url): string {
  const here = dirname(fileURLToPath(fromUrl));
  // src/cli/plugin.ts -> src/cli -> src -> package root -> plugin
  const pluginDir = resolve(here, "..", "..", "plugin");

  if (!existsSync(pluginDir)) {
    throw new PluginNotFoundError(
      `Operator's bundled plugin directory was not found at ${pluginDir}. ` +
        "The installed package may be missing its plugin/ directory.",
    );
  }

  return pluginDir;
}
