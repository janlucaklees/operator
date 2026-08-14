/**
 * New TypeScript target config — parallel to (not yet replacing) operatorrc.yaml,
 * which the Go binary still reads and which .husky/pre-commit still invokes via
 * `operator check-pi`. Both configs stay in sync until a deliberate cutover.
 */

import { makeHelpers } from "./src/config";

const { defineConfig, cmd, sequential, parallel } = makeHelpers(
  import.meta.dir,
);

const format = cmd(["go", "fmt", "./..."]);
const check = cmd(["go", "vet", "./..."]);
const build = cmd(["go", "build"]);
const install = sequential([build, cmd(["go", "install", "."])]);
const tidy = cmd(["go", "mod", "tidy"]);

const formatPi = cmd(
  [
    "bunx",
    "prettier",
    "--write",
    ".pi/**/*.json",
    ".agents/**/*.md",
    "README.md",
  ],
  {
    label: "format-pi",
  },
);
const checkPi = cmd(
  [
    "bunx",
    "prettier",
    "--check",
    ".pi/**/*.json",
    ".agents/**/*.md",
    "README.md",
  ],
  {
    label: "check-pi",
  },
);

// Demonstrates arbitrary mixed nesting: format the Go and Pi/TS sides in
// parallel, each still a single command here — this is the shape the old YAML
// config couldn't express without promoting every sub-step to its own named
// top-level target.
const formatAll = parallel([format, formatPi], { label: "format-all" });
const checkAll = parallel([check, checkPi], { label: "check-all" });

// Build/install for the new TS CLI itself, mirroring the Go build/install
// targets above. Named "-ts" (not "build"/"install") since those names are
// already taken by the Go equivalents in this same config. Installs as
// "operator-ts" (not "operator") so it can be tested side by side with the
// Go binary on PATH without shadowing it.
const buildTs = cmd(["bun", "build", "./src/cli.ts", "--compile", "--outfile", "dist/operator"], {
  label: "build-ts",
});
const installTs = sequential(
  [buildTs, cmd(["cp", "dist/operator", `${process.env.HOME}/.cache/.bun/bin/operator-ts`])],
  { label: "install-ts" },
);

export default defineConfig({
  targets: {
    format,
    check,
    build,
    install,
    tidy,
    "format-pi": formatPi,
    "check-pi": checkPi,
    "format-all": formatAll,
    "check-all": checkAll,
    "build-ts": buildTs,
    "install-ts": installTs,
  },
});
