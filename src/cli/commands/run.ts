import { loadConfig } from "../../config";
import { planTarget } from "../../exec/plan";
import { runUnits } from "../../exec/scheduler";
import { createNormalOutput } from "../../exec/output/normal";
import { createJsonOutput } from "../../exec/output/json";
import { createXmlOutput } from "../../exec/output/xml";
import type { ParsedArgs } from "../args";

export async function runCommand(
  target: string,
  args: ParsedArgs,
): Promise<number> {
  const { config } = await loadConfig();
  const node = config.targets[target];
  if (!node) {
    console.error(`No target "${target}" configured in operator.config.ts.`);
    const available = Object.keys(config.targets);
    console.error(
      `Available targets: ${available.length ? available.join(", ") : "(none)"}`,
    );
    return 1;
  }

  const units = planTarget(target, node);
  const full = Boolean(args.flags.full);

  const strategy =
    args.flags.json || args.flags.j
      ? createJsonOutput(target, { full })
      : args.flags.xml || args.flags.x
        ? createXmlOutput(target, { full })
        : createNormalOutput();

  const result = await runUnits(units, {
    cols: process.stdout.columns ?? 80,
    rows: process.stdout.rows ?? 24,
    onUpdate: (window) => strategy.onUpdate(window),
  });
  strategy.finish(result);

  return result.success ? 0 : 1;
}
