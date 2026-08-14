/**
 * New TypeScript target config — parallel to (not yet replacing) operatorrc.yaml,
 * which the Go binary still reads. Both configs stay in sync until a deliberate
 * cutover. Commit-message format is enforced by lefthook's commit-msg hook
 * (lefthook.yml), not by a pre-commit target here.
 */

import { makeHelpers } from "./src/config";

const { defineConfig, cmd, sequential, parallel } = makeHelpers(
  import.meta.dir,
);

const format = cmd(
  [
    "bunx",
    "prettier",
    "--write",
    "plugin/**/*.json",
    "plugin/**/*.md",
    "README.md",
  ],
  {
    label: "format-plugin",
  },
);
const check = cmd(
  [
    "bunx",
    "prettier",
    "--check",
    "plugin/**/*.json",
    "plugin/**/*.md",
    "README.md",
  ],
  {
    label: "check-plugin",
  },
);


// Build/install for the new TS CLI itself, mirroring the Go build/install
// targets above. Named "-ts" (not "build"/"install") since those names are
// already taken by the Go equivalents in this same config. Installs as
// "operator-ts" (not "operator") so it can be tested side by side with the
// Go binary on PATH without shadowing it.
//
// Regenerates plugin.generated.ts before compiling — Bun's --compile has no
// working directory-embedding flag, so the compiled binary only gets
// plugin/'s files if they were freshly (re-)embedded via generate-plugin-embeds.ts
// first. See src/cli/plugin.ts for how the compiled binary reads them back.
const generateEmbeds = cmd(["bun", "run", "src/cli/generate-plugin-embeds.ts"], {
  label: "generate-plugin-embeds",
});
const build = sequential(
  [
    generateEmbeds,
    cmd(["bun", "build", "./src/cli.ts", "--compile", "--outfile", "dist/operator"]),
  ],
  { label: "build-ts" },
);
const install = sequential(
  [build, cmd(["mv", "dist/operator", `${process.env.HOME}/.cache/.bun/bin/operator-ts`])],
  { label: "install-ts" },
);

export default defineConfig({
  targets: {
    format,
    check,
    build,
    install
  },
});
