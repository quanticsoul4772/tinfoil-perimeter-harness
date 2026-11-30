#!/usr/bin/env bash
# Test for scripts/run-all.sh: with no arguments it prints a usage line and exits 2.
root="$(cd "$(dirname "$0")/.." && pwd)"
out="$(bash "$root/scripts/run-all.sh" 2>&1)"
status=$?
if [ "$status" -ne 2 ]; then
	echo "FAIL: exit status $status, want 2"
	exit 1
fi
case "$out" in
	*usage:*) ;;
	*)
		echo "FAIL: no usage line in output: $out"
		exit 1
		;;
esac
echo "PASS: usage line printed, exit status 2"
