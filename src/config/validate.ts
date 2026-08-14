/**
 * Runtime validation for `operator.config.ts` trees, with specific, loud errors.
 *
 * The old Go implementation read `lint_cycles`/etc. via unchecked type assertions
 * (`raw["lint_cycles"].(int)`) and silently kept defaults on the wrong type — this
 * is the fix: every shape mismatch throws a path-annotated error at load time,
 * never a silent fallback.
 */

import type { OperatorConfig, TargetNode } from "./schema";

export class ConfigValidationError extends Error {}

export function validateConfig(
  config: unknown,
): asserts config is OperatorConfig {
  if (typeof config !== "object" || config === null) {
    throw new ConfigValidationError(
      "config must be an object (did you forget to call defineConfig({...})?)",
    );
  }
  const c = config as Record<string, unknown>;

  if (
    typeof c.targets !== "object" ||
    c.targets === null ||
    Array.isArray(c.targets)
  ) {
    throw new ConfigValidationError(
      "config.targets must be an object mapping target names to targets",
    );
  }
  for (const [name, node] of Object.entries(
    c.targets as Record<string, unknown>,
  )) {
    if (!name) {
      throw new ConfigValidationError("target names must be non-empty strings");
    }
    validateNode(node, `targets.${name}`);
  }

  if (c.workspace !== undefined) {
    if (typeof c.workspace !== "object" || c.workspace === null) {
      throw new ConfigValidationError("config.workspace must be an object");
    }
    for (const key of ["editor", "agent", "terminal"] as const) {
      const value = (c.workspace as Record<string, unknown>)[key];
      if (value !== undefined && typeof value !== "function") {
        throw new ConfigValidationError(
          `config.workspace.${key} must be a function`,
        );
      }
    }
  }
}

function validateNode(node: unknown, path: string): asserts node is TargetNode {
  if (typeof node !== "object" || node === null) {
    throw new ConfigValidationError(
      `${path}: expected a node built by cmd()/sequential()/parallel(), got ${describe(node)}`,
    );
  }
  const n = node as Record<string, unknown>;

  if (n.kind === "cmd") {
    if (
      !Array.isArray(n.cmd) ||
      n.cmd.length === 0 ||
      !n.cmd.every((s) => typeof s === "string")
    ) {
      throw new ConfigValidationError(
        `${path}: cmd must be a non-empty array of strings`,
      );
    }
    if (typeof n.cwd !== "string" || n.cwd.length === 0) {
      throw new ConfigValidationError(
        `${path}: cwd must be a non-empty string (this should be set automatically by cmd() — did you construct this node by hand?)`,
      );
    }
    if (typeof n.label !== "string" || n.label.length === 0) {
      throw new ConfigValidationError(
        `${path}: label must be a non-empty string`,
      );
    }
    return;
  }

  if (n.kind === "group") {
    if (n.mode !== "sequential" && n.mode !== "parallel") {
      throw new ConfigValidationError(
        `${path}: mode must be "sequential" or "parallel", got ${describe(n.mode)}`,
      );
    }
    if (!Array.isArray(n.children) || n.children.length === 0) {
      throw new ConfigValidationError(
        `${path}: children must be a non-empty array`,
      );
    }
    n.children.forEach((child, i) =>
      validateNode(child, `${path}.children[${i}]`),
    );
    return;
  }

  throw new ConfigValidationError(
    `${path}: expected kind "cmd" or "group" (built by cmd()/sequential()/parallel()), got ${describe(n.kind)}`,
  );
}

function describe(value: unknown): string {
  if (value === null) return "null";
  if (value === undefined) return "undefined";
  if (Array.isArray(value)) return "an array";
  return typeof value === "object"
    ? "an object"
    : `${typeof value} ${JSON.stringify(value)}`;
}
