import { describe, expect, test } from "bun:test";
import { makeHelpers } from "./schema";
import { ConfigValidationError } from "./validate";

describe("makeHelpers", () => {
  const { cmd, sequential, parallel, defineConfig } = makeHelpers("/repo");

  test("cmd() defaults cwd to the helpers' bound directory", () => {
    const node = cmd(["go", "build"]);
    expect(node.cwd).toBe("/repo");
    expect(node.label).toBe("go build");
  });

  test("cmd() resolves a relative cwd override against the bound directory", () => {
    const node = cmd(["bun", "test"], { cwd: "./frontend" });
    expect(node.cwd).toBe("/repo/frontend");
  });

  test("cmd() keeps an absolute cwd override as-is", () => {
    const node = cmd(["x"], { cwd: "/elsewhere" });
    expect(node.cwd).toBe("/elsewhere");
  });

  test("cmd() rejects an empty command", () => {
    expect(() => cmd([])).toThrow();
  });

  test("cmd() honors an explicit label", () => {
    expect(cmd(["go", "vet", "./..."], { label: "check" }).label).toBe("check");
  });

  test("sequential()/parallel() carry their mode and children", () => {
    const s = sequential([cmd(["a"]), cmd(["b"])]);
    expect(s.mode).toBe("sequential");
    expect(s.children).toHaveLength(2);

    const p = parallel([cmd(["a"]), cmd(["b"])]);
    expect(p.mode).toBe("parallel");
  });

  test("defineConfig accepts a well-formed config and returns it unchanged", () => {
    const config = defineConfig({ targets: { build: cmd(["go", "build"]) } });
    expect(config.targets.build).toBeDefined();
  });

  test("defineConfig validates arbitrarily nested trees", () => {
    const config = defineConfig({
      targets: {
        all: parallel([sequential([cmd(["a"]), cmd(["b"])]), cmd(["c"])]),
      },
    });
    expect(config.targets.all!.kind).toBe("group");
  });

  test("defineConfig rejects a target that isn't a cmd()/sequential()/parallel() node", () => {
    expect(() =>
      defineConfig({ targets: { bad: { foo: "bar" } as never } }),
    ).toThrow(ConfigValidationError);
  });

  test("defineConfig rejects a group with an empty children array", () => {
    expect(() =>
      defineConfig({
        targets: { bad: { kind: "group", mode: "parallel", children: [] } },
      }),
    ).toThrow(ConfigValidationError);
  });

  test("defineConfig rejects an unknown group mode", () => {
    expect(() =>
      defineConfig({
        targets: {
          bad: {
            kind: "group",
            mode: "random" as never,
            children: [cmd(["a"])],
          },
        },
      }),
    ).toThrow(ConfigValidationError);
  });

  test("defineConfig rejects a non-function workspace spawn builder", () => {
    expect(() =>
      defineConfig({
        targets: { build: cmd(["a"]) },
        workspace: { editor: "not-a-function" as never },
      }),
    ).toThrow(ConfigValidationError);
  });

  test("defineConfig accepts a config with no targets object entries but rejects a non-object targets", () => {
    expect(defineConfig({ targets: {} }).targets).toEqual({});
    expect(() => defineConfig({ targets: [] as never })).toThrow(
      ConfigValidationError,
    );
  });
});
