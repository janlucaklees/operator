/**
 * Flattens a (possibly arbitrarily nested) TargetNode tree into a graph of
 * ExecUnits with explicit dependency edges. Because the config tree is already
 * fully expanded by construction (no string references left to resolve, unlike
 * the Go implementation's two-phase expand-then-schedule), this is a single pass.
 *
 * A `sequential` group chains each child's terminal units into the next child's
 * `dependsOn` — sequential execution is expressed as parallel execution with a
 * linear dependency chain, so `parallel` and `sequential` compose to arbitrary
 * depth for free.
 */

import type { TargetNode } from "../config/schema";

export interface ExecUnit {
  id: string;
  cmd: string[];
  cwd: string;
  label: string;
  dependsOn: ExecUnit[];
}

export function planTarget(name: string, node: TargetNode): ExecUnit[] {
  const units: ExecUnit[] = [];
  build(node, name, []);
  return units;

  function build(
    node: TargetNode,
    path: string,
    dependsOn: ExecUnit[],
  ): ExecUnit[] {
    if (node.kind === "cmd") {
      const unit: ExecUnit = {
        id: path,
        cmd: node.cmd,
        cwd: node.cwd,
        label: node.label,
        dependsOn,
      };
      units.push(unit);
      return [unit];
    }

    if (node.mode === "parallel") {
      const terminals: ExecUnit[] = [];
      node.children.forEach((child, i) => {
        terminals.push(...build(child, `${path}.${i}`, dependsOn));
      });
      return terminals;
    }

    // sequential: each child depends on the full terminal set of the previous child
    let current = dependsOn;
    let terminals: ExecUnit[] = [];
    node.children.forEach((child, i) => {
      terminals = build(child, `${path}.${i}`, current);
      current = terminals;
    });
    return terminals;
  }
}
