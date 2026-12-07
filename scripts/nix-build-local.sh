#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'EOF'
Usage: nix-build-local <host> [nix build arguments...]

Build a NixOS system from local sibling repositories.
Run this command from the root of nix-core.

Examples:
  nix-build-local pc-th
  nix-build-local lp-lecoo --show-trace
EOF
}

if [[ ${1:-} == "-h" || ${1:-} == "--help" ]]; then
  usage
  exit 0
fi
if [[ $# -lt 1 ]]; then
  usage >&2
  exit 2
fi

host="$1"
shift

if [[ ! -f flake.nix || ! -d hosts ]]; then
  echo "Error: run nix-build-local from the nix-core repository root." >&2
  exit 1
fi

core_root="$(pwd -P)"
repo_root="$(dirname "$core_root")"
local_inputs=(nix-home nix-hyprland nix-bin nix-neovim nix-ks3-infra)
override_args=()

for input in "${local_inputs[@]}"; do
  repo_path="$repo_root/$input"
  if [[ ! -f "$repo_path/flake.nix" ]]; then
    echo "Error: expected local flake at $repo_path" >&2
    exit 1
  fi
  override_args+=(--override-input "$input" "path:$repo_path")
done

exec nix build ".#nixosConfigurations.$host.config.system.build.toplevel" "${override_args[@]}" "$@"
