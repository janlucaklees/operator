#!/bin/sh
# Enforces a Conventional Commits header on the commit message file passed
# as $1. Shared check body for every hook manager recipe in
# references/hook-manager-map.md — lefthook runs the equivalent logic
# inline via assets/lefthook.yml instead of calling this script.
set -e

MSG_FILE="$1"
HEADER=$(head -n1 "$MSG_FILE")

# Commits created by a local `git merge` never carry a type prefix; skip them.
case "$HEADER" in
  "Merge "*) exit 0 ;;
esac

if ! echo "$HEADER" | grep -qE '^(feat|fix|chore|docs|style|refactor|perf|test|build|ci|revert)(\([a-zA-Z0-9_./-]+\))?!?: .+'; then
  echo "✗ Commit header doesn't match Conventional Commits format."
  echo "  Got:      $HEADER"
  echo "  Expected: <type>(<scope>)!: <subject>"
  echo "  Types:    feat fix chore docs style refactor perf test build ci revert"
  exit 1
fi
