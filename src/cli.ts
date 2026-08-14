#!/usr/bin/env bun
import { parseArgs } from "./cli/args";
import { runCommand } from "./cli/commands/run";
import {
  workspaceCreateCommand,
  workspaceRemoveCommand,
  workspaceListCommand,
} from "./cli/commands/workspace";
import { ConfigNotFoundError } from "./config";
import { resolvePluginDir } from "./cli/plugin";
import { runClaude } from "./cli/claude";

async function main(): Promise<number> {
  const argv = process.argv.slice(2);
  const [command, ...rest] = argv;

  if (command === "help") {
    printUsage();
    return 0;
  }

  if (command === "workspace") {
    const [sub, ...subRest] = rest;
    const args = parseArgs(subRest);
    switch (sub) {
      case "create": {
        const name = args.positional[0];
        if (!name) {
          console.error("Usage: operator workspace create <name>");
          return 1;
        }
        return workspaceCreateCommand(name);
      }
      case "remove": {
        const name = args.positional[0];
        if (!name) {
          console.error(
            "Usage: operator workspace remove <name> [--force] [--delete-branch]",
          );
          return 1;
        }
        return workspaceRemoveCommand(name, args);
      }
      case "list":
        return workspaceListCommand(args);
      default:
        console.error(
          `Unknown workspace subcommand "${sub ?? ""}". Use create, remove, or list.`,
        );
        return 1;
    }
  }

  if (command === "run") {
    const args = parseArgs(rest);
    const target = args.positional[0];
    if (!target) {
      console.error(
        "Usage: operator run <target> [-j|--json] [-x|--xml] [--full]",
      );
      return 1;
    }
    return runCommand(target, args);
  }

  // Anything else — including no args at all — launches Claude Code with
  // Operator's bundled plugin loaded, forwarding argv unchanged.
  return runClaude(resolvePluginDir(), argv);
}

function printUsage(): void {
  console.log(`operator — Claude Code launcher with Operator's bundled plugin

Usage:
  operator [...args]          launch claude --plugin-dir <operator plugin> [...args]
  operator run <target> [-j|--json] [-x|--xml] [--full]
  operator workspace create <name>
  operator workspace remove <name> [--force] [--delete-branch]
  operator workspace list [--json]
`);
}

main()
  .then((code) => process.exit(code))
  .catch((err: unknown) => {
    if (err instanceof ConfigNotFoundError) {
      console.error(err.message);
    } else {
      console.error(err instanceof Error ? err.message : String(err));
    }
    process.exit(1);
  });
