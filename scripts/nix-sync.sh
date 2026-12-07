#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'EOF'
Usage: nix-sync [projector options...]

Clone missing repositories and pull existing repositories listed in the
"nix" project of the Projector configuration.

Run this command from the ~/nix workspace root.

Options are passed through to projector, for example:
  nix-sync --dry-run
  nix-sync --verbose
EOF
}

if [[ ${1:-} == "-h" || ${1:-} == "--help" ]]; then
  usage
  exit 0
fi

workspace_root="$HOME/nix"
if [[ ! -d "$workspace_root" ]]; then
  echo "Error: expected workspace directory at $workspace_root" >&2
  exit 1
fi

current_dir="$(pwd -P)"
workspace_dir="$(cd "$workspace_root" && pwd -P)"
if [[ "$current_dir" != "$workspace_dir" ]]; then
  echo "Error: run nix-sync from the workspace root: $workspace_dir" >&2
  exit 1
fi

exec projector --project nix "$@"
