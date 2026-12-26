#!/usr/bin/env bash
# Install the sample feed plugin into a Hermes profile.
# Usage: install_hermes.sh <profile> <core-parent>   (HERMES_HOME must be set)
set -euo pipefail
profile="$1"
core_parent="$2"
here="$(cd "$(dirname "$0")/.." && pwd)"
profile_dir="${HERMES_HOME:?set HERMES_HOME}/profiles/${profile}"
[ -d "$profile_dir" ] || { echo "no Hermes profile ${profile}" >&2; exit 1; }
core="${core_parent}/sample-feed"
mkdir -p "$core" "$profile_dir/skills/research/feed-recon"
cp -R "$here/core/." "$core/"
sed "s|{{CORE_PATH}}|${core}|g" "$here/skills/feed-recon/SKILL.md" \
  > "$profile_dir/skills/research/feed-recon/SKILL.md"
