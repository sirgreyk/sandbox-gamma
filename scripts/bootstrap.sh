#!/usr/bin/env bash
# Checks that the toolchains needed by this repo are installed.
set -euo pipefail

required=(cargo go php)
missing=0

for tool in "${required[@]}"; do
  if command -v "$tool" >/dev/null 2>&1; then
    printf '✅ %-6s %s\n' "$tool" "$("$tool" --version 2>&1 | head -n1)"
  else
    printf '❌ %-6s not found\n' "$tool"
    missing=$((missing + 1))
  fi
done

if (( missing > 0 )); then
  echo "Missing $missing tool(s). See README for install instructions." >&2
  exit 1
fi

echo "All good — run 'make test'."
