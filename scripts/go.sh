#!/usr/bin/env bash
# Runs the go command with its temporary files and telemetry directory inside the workspace's
# .scratch folder; only Go's module and build caches are written outside the workspace
# (decisions.md D-I-01 run setup). GOTOOLCHAIN=auto lets go1.23.4 switch to go1.27.3.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
mkdir -p "$root/.scratch/gotmp" "$root/.scratch/appdata" "$root/.scratch/tmp"
to_native() { if command -v cygpath >/dev/null 2>&1; then cygpath -w "$1"; else printf '%s' "$1"; fi; }
export GOTMPDIR="$(to_native "$root/.scratch/gotmp")"
# os.TempDir (used by test binaries and t.TempDir) reads TMP/TEMP on Windows and TMPDIR elsewhere.
export TMP="$(to_native "$root/.scratch/tmp")" TEMP="$(to_native "$root/.scratch/tmp")" TMPDIR="$(to_native "$root/.scratch/tmp")"
export APPDATA="$(to_native "$root/.scratch/appdata")"
export GOTOOLCHAIN=auto
export GOWORK="$(to_native "$root/go.work")"
exec go "$@"
