import { describe, expect, test } from "bun:test";
import { planTarget } from "./plan";
import { makeHelpers } from "../config/schema";

const { cmd, sequential, parallel } = makeHelpers("/repo");

describe("planTarget", () => {
  test("a single cmd produces one unit with no dependencies", () => {
    const units = planTarget("build", cmd(["go", "build"]));
    expect(units).toHaveLength(1);
    expect(units[0]!.dependsOn).toEqual([]);
    expect(units[0]!.cmd).toEqual(["go", "build"]);
  });

  test("sequential chains each step to depend on the previous one", () => {
    const units = planTarget(
      "install",
      sequential([cmd(["a"]), cmd(["b"]), cmd(["c"])]),
    );
    expect(units).toHaveLength(3);
    const [a, b, c] = units;
    expect(a!.dependsOn).toEqual([]);
    expect(b!.dependsOn).toEqual([a!]);
    expect(c!.dependsOn).toEqual([b!]);
  });

  test("parallel gives every child the same (empty) dependencies", () => {
    const units = planTarget(
      "all",
      parallel([cmd(["a"]), cmd(["b"]), cmd(["c"])]),
    );
    expect(units).toHaveLength(3);
    for (const u of units) expect(u.dependsOn).toEqual([]);
  });

  test("parallel-of-sequential: each branch is internally ordered, branches are independent", () => {
    const node = parallel([
      sequential([cmd(["a1"]), cmd(["a2"])]),
      sequential([cmd(["b1"]), cmd(["b2"])]),
    ]);
    const units = planTarget("mix", node);
    expect(units).toHaveLength(4);
    const byCmd = Object.fromEntries(units.map((u) => [u.cmd[0], u]));
    expect(byCmd.a1!.dependsOn).toEqual([]);
    expect(byCmd.a2!.dependsOn).toEqual([byCmd.a1]);
    expect(byCmd.b1!.dependsOn).toEqual([]);
    expect(byCmd.b2!.dependsOn).toEqual([byCmd.b1]);
  });

  test("sequential-of-parallel: each stage's units all depend on the entire previous stage", () => {
    const node = sequential([
      parallel([cmd(["a1"]), cmd(["a2"])]),
      parallel([cmd(["b1"]), cmd(["b2"])]),
    ]);
    const units = planTarget("mix", node);
    const byCmd = Object.fromEntries(units.map((u) => [u.cmd[0], u]));
    expect(byCmd.a1!.dependsOn).toEqual([]);
    expect(byCmd.a2!.dependsOn).toEqual([]);
    expect(byCmd.b1!.dependsOn).toEqual(
      expect.arrayContaining([byCmd.a1, byCmd.a2]),
    );
    expect(byCmd.b2!.dependsOn).toEqual(
      expect.arrayContaining([byCmd.a1, byCmd.a2]),
    );
    expect(byCmd.b1!.dependsOn).toHaveLength(2);
  });

  test("deeply nested mixed groups (parallel > sequential > parallel) compose correctly", () => {
    const node = parallel([
      sequential([cmd(["x"]), parallel([cmd(["y1"]), cmd(["y2"])])]),
      cmd(["z"]),
    ]);
    const units = planTarget("deep", node);
    const byCmd = Object.fromEntries(units.map((u) => [u.cmd[0], u]));
    expect(byCmd.x!.dependsOn).toEqual([]);
    expect(byCmd.y1!.dependsOn).toEqual([byCmd.x]);
    expect(byCmd.y2!.dependsOn).toEqual([byCmd.x]);
    expect(byCmd.z!.dependsOn).toEqual([]); // independent top-level parallel branch
  });

  test("unit ids are unique and stable per position in the tree", () => {
    const node = parallel([sequential([cmd(["a"]), cmd(["b"])]), cmd(["c"])]);
    const units = planTarget("t", node);
    const ids = units.map((u) => u.id);
    expect(new Set(ids).size).toBe(ids.length);
  });
});
