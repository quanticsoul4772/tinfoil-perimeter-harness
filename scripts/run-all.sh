#!/usr/bin/env bash
# Runs the workspace scripts, the three builds, the three test runs and the three runs of the harness, in that
# order, from the repository root. Exits with the highest exit status of the three runs. A workspace script, build
# or test run that fails stops the script with its own exit status.
# Usage: scripts/run-all.sh <perimeter-checkout> <out-dir>
if [ "$#" -ne 2 ]; then
	echo "usage: scripts/run-all.sh <perimeter-checkout> <out-dir>" >&2
	exit 2
fi
export PERIMETER_CHECKOUT="$1"
export OUT="$2"
export GO="${GO:-go}"
cd "$(dirname "$0")/.." || exit 2

step() {
	echo "+ $*"
	"$@"
}

setup() {
	step "$@"
	status=$?
	if [ "$status" -ne 0 ]; then
		echo "step failed with exit status $status: $*" >&2
		exit "$status"
	fi
}

setup scripts/make-go-work.sh "$PERIMETER_CHECKOUT"
setup scripts/make-go-work-003.sh "$PERIMETER_CHECKOUT"

setup env GOWORK="$PWD/go.work" "$GO" build -o .scratch/bin/ ./harness/cmd/failclosed
setup env GOWORK="$PWD/.scratch/go.work.003-tinfoil" "$GO" build -o .scratch/bin/ ./sdktinfoil/cmd/sdkcheck-tinfoil
setup env GOWORK="$PWD/.scratch/go.work.003" "$GO" build -o .scratch/bin/ ./sdkharness/cmd/sdkcheck

setup env GOWORK="$PWD/go.work" "$GO" test -count=1 ./harness/...
setup env GOWORK="$PWD/.scratch/go.work.003-tinfoil" "$GO" test -count=1 ./sdktinfoil/...
setup env GOWORK="$PWD/.scratch/go.work.003" "$GO" test -count=1 ./sdkcore/... ./sdkharness/...

highest=0
for cmd in failclosed sdkcheck-tinfoil sdkcheck; do
	step .scratch/bin/$cmd run --perimeter "$PERIMETER_CHECKOUT" --out "$OUT"
	status=$?
	echo "exit status $status: $cmd"
	if [ "$status" -gt "$highest" ]; then
		highest=$status
	fi
done
exit "$highest"
