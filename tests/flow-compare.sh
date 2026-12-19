#!/bin/sh
# Compares each flow of flow/flow.cx with chaosrack's Go (pkg/dynamics) for
# the first 20000 RK4 steps from the same initial condition. Every
# coordinate must print the same, digit for digit, on the auto, old and vm
# executors.
# Usage: tests/flow-compare.sh [cx]
set -e
cx=${1:-cx}
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
sources="flow/flow.cx lorenz/lorenz.cx rossler/rossler.cx thomas/thomas.cx aizawa/aizawa.cx"
failed=0
number=0
for model in lorenz rossler thomas aizawa; do
	(cd tests/flowreference && GOWORK=off go run . "$model" 20000) > "$work/go.txt"
	sed "s/^const compareModel = 0$/const compareModel = $number/" tests/flow-compare.cx > "$work/compare.cx"
	for executor in auto old vm; do
		# shellcheck disable=SC2086
		"$cx" --executor "$executor" "$work/compare.cx" $sources > "$work/cx.txt"
		if cmp -s "$work/go.txt" "$work/cx.txt"; then
			echo "$model on $executor: same, $(wc -l < "$work/go.txt") coordinates of 20000 steps"
		else
			echo "$model on $executor: differ from line $(cmp "$work/go.txt" "$work/cx.txt" | awk '{print $NF}')"
			failed=1
		fi
	done
	number=$((number + 1))
done
exit $failed
