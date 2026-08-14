import { describe, expect, test } from "bun:test";
import { existsSync, readFileSync } from "node:fs";
import { isAbsolute, join } from "node:path";
import { resolvePluginDir, PluginNotFoundError } from "./plugin";

describe("resolvePluginDir", () => {
  test("resolves to an absolute path, version-scoped for dev/test runs", () => {
    const dir = resolvePluginDir();
    expect(isAbsolute(dir)).toBe(true);
    expect(dir.endsWith("operator-plugin-dev")).toBe(true);
  });

  test("extracted tree contains the plugin manifest and matches real content", () => {
    const dir = resolvePluginDir();
    const manifestPath = join(dir, ".claude-plugin", "plugin.json");
    expect(existsSync(manifestPath)).toBe(true);

    const extracted = readFileSync(manifestPath, "utf8");
    const source = readFileSync(
      join(import.meta.dir, "..", "..", "plugin", ".claude-plugin", "plugin.json"),
      "utf8",
    );
    expect(extracted).toBe(source);
  });

  test("re-extracts to the same path on every call (stable, not per-invocation)", () => {
    const first = resolvePluginDir();
    const second = resolvePluginDir();
    expect(second).toBe(first);
  });
});

describe("PluginNotFoundError", () => {
  test("is a distinguishable Error subclass", () => {
    const err = new PluginNotFoundError("test");
    expect(err).toBeInstanceOf(Error);
    expect(err).toBeInstanceOf(PluginNotFoundError);
  });
});
