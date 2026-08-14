import { describe, expect, test } from "bun:test";
import { buildClaudeCommand } from "./claude";

describe("buildClaudeCommand", () => {
  test("passes --plugin-dir and forwards args unchanged", () => {
    expect(buildClaudeCommand("/abs/plugin", ["--model", "opus"])).toEqual([
      "claude",
      "--plugin-dir",
      "/abs/plugin",
      "--model",
      "opus",
    ]);
  });

  test("with no args, still passes --plugin-dir", () => {
    expect(buildClaudeCommand("/abs/plugin", [])).toEqual([
      "claude",
      "--plugin-dir",
      "/abs/plugin",
    ]);
  });
});
