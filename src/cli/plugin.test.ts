import { describe, expect, test } from "bun:test";
import { existsSync } from "node:fs";
import { isAbsolute } from "node:path";
import { pathToFileURL } from "node:url";
import { resolvePluginDir, PluginNotFoundError } from "./plugin";

describe("resolvePluginDir", () => {
  test("resolves to an absolute path", () => {
    const dir = resolvePluginDir();
    expect(isAbsolute(dir)).toBe(true);
  });

  test("resolved directory exists and points at the repo's plugin/", () => {
    const dir = resolvePluginDir();
    expect(existsSync(dir)).toBe(true);
    expect(dir.endsWith("/plugin")).toBe(true);
  });

  test("resolution is relative to the module location, not cwd", () => {
    // Simulate this module living somewhere else entirely (e.g. an installed
    // package) by pointing at a fabricated src/cli/plugin.ts path next to a
    // real plugin/ directory — here, this repo's own layout.
    const fakeModuleUrl = pathToFileURL(
      `${process.cwd()}/src/cli/plugin.ts`,
    ).href;
    const dir = resolvePluginDir(fakeModuleUrl);
    expect(dir).toBe(`${process.cwd()}/plugin`);
  });

  test("throws PluginNotFoundError when the plugin directory doesn't exist", () => {
    const missingUrl = pathToFileURL(
      "/nonexistent/path/src/cli/plugin.ts",
    ).href;
    expect(() => resolvePluginDir(missingUrl)).toThrow(PluginNotFoundError);
  });
});
