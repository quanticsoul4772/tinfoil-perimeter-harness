#!/usr/bin/env bash
# Writes an uncommitted go.work at the repository root that uses the harness module and the
# Perimeter checkout's modules, so their relative replace directives apply (research.md R-01).
# Usage: scripts/make-go-work.sh <perimeter-checkout-dir>
set -euo pipefail
checkout="${1:?usage: make-go-work.sh <perimeter-checkout-dir>}"
root="$(cd "$(dirname "$0")/.." && pwd)"
if command -v cygpath >/dev/null 2>&1; then
  checkout="$(cygpath -m "$checkout")"
fi
cat > "$root/go.work" <<EOF
go 1.27.3

use (
	./harness
	$checkout
	$checkout/connector/web
	$checkout/connector/slots
	$checkout/connector/credential
	$checkout/cmd/perimeter
)
EOF
echo "wrote $root/go.work"
