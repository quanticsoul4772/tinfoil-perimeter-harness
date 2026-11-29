#!/usr/bin/env bash
# Writes the two uncommitted workspace files for spec 003 (research.md R-01; decisions.md D-PL-01, D-PL-05,
# D-AN-01) under .scratch/, with absolute paths:
#   .scratch/go.work.003          sdkcore, sdkharness, harness and the Perimeter modules the SDK, attestation and
#                                 MCP groups use
#   .scratch/go.work.003-tinfoil  sdkcore, sdktinfoil, harness and only the Perimeter root, connector/web,
#                                 connector/slots and connector/credential modules: connector/tinfoil and
#                                 cmd/perimeter require tinfoil-go v0.17.0-rc.3, which requires openai-go v3.80.0,
#                                 and the Tinfoil SDK group pins openai-go v3.42.0
# spec 002's go.work is not touched.
# Usage: scripts/make-go-work-003.sh <perimeter-checkout-dir>
set -euo pipefail
checkout="${1:?usage: make-go-work-003.sh <perimeter-checkout-dir>}"
checkout="$(cd "$checkout" && pwd)" # absolute, whatever form the argument takes
root="$(cd "$(dirname "$0")/.." && pwd)"
mkdir -p "$root/.scratch"

# Native paths: on Windows the go command compares workspace module directories with the working directory as
# strings, so forward-slash paths in go.work do not match directory patterns such as ./sdkcore/....
native() { if command -v cygpath >/dev/null 2>&1; then cygpath -w "$1"; else printf '%s' "$1"; fi; }

write_work() {
	local file="$1"
	shift
	{
		printf 'go 1.27.3\n\nuse (\n'
		for dir in "$@"; do
			printf '\t%s\n' "$(native "$dir")"
		done
		printf ')\n'
	} > "$file"
}

write_work "$root/.scratch/go.work.003" \
	"$root/sdkcore" "$root/sdkharness" "$root/harness" \
	"$checkout" "$checkout/connector/web" "$checkout/connector/slots" "$checkout/connector/credential" \
	"$checkout/connector/tinfoil" "$checkout/connector/mcp" "$checkout/cmd/perimeter"

write_work "$root/.scratch/go.work.003-tinfoil" \
	"$root/sdkcore" "$root/sdktinfoil" "$root/harness" \
	"$checkout" "$checkout/connector/web" "$checkout/connector/slots" "$checkout/connector/credential"

echo "wrote $root/.scratch/go.work.003 and $root/.scratch/go.work.003-tinfoil"
