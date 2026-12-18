#!/bin/sh
# Compares the Lorenz integrator of lorenz/lorenz.cx with chaosrack's Go
# (pkg/dynamics) for the first 20000 RK4 steps from the same initial
# condition. Every coordinate must print the same, digit for digit.
# Usage: tests/lorenz-compare.sh [cx]
set -e
cx=${1:-cx}
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
(cd tests/lorenzreference && GOWORK=off go run . 20000) > "$work/go.txt"
"$cx" tests/lorenz-compare.cx lorenz/lorenz.cx > "$work/cx.txt"
if cmp -s "$work/go.txt" "$work/cx.txt"; then
	echo "same: $(wc -l < "$work/go.txt") coordinates of 20000 steps"
	exit 0
fi
echo "differ from line $(cmp "$work/go.txt" "$work/cx.txt" | awk '{print $NF}')"
exit 1
