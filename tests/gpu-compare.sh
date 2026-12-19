#!/bin/sh
# Compares what tests/gpu-compare.cx printed in the browser with chaosrack's
# Go (pkg/dynamics). The GPU steps in f32 and chaosrack in f64, so on a
# chaotic flow the two part in time.
#
# The first 100 steps of each flow must stay within 1e-4 of the reference,
# relative to the coordinate's size where it is over 1. An RK4 step in f32
# rounds each coordinate by a few units of 6e-8 relative, so 100 steps
# gather a few times 1e-5 at most, times the growth of a chaotic error over
# 100 steps, which is under 2 for these flows at their step sizes. GLSL's
# sin, which Thomas takes, is not correctly rounded, which is why Thomas
# parts most (3.6e-5 on an Intel HD 4000).
#
# The box of runs 2 to 10 of 20000 points must lie within 3% of the
# reference's extent along each axis of the box of the reference's steps
# 20001 to 200000, the same span of the flow from its start. The two paths
# have parted by then, so only the attractor they cover can agree.
# Usage: tests/gpu-compare.sh OUTPUT
set -e
output=$(realpath "$1")
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failed=0
number=0
for model in lorenz rossler thomas aizawa; do
	(cd tests/flowreference && GOWORK=off go run . "$model" 200000) > "$work/go.txt"
	awk -v m="$number" '$1 == "short" && $2 == m { print $3; print $4; print $5 }' "$output" > "$work/short.txt"
	if ! head -n 300 "$work/go.txt" | paste - "$work/short.txt" | awk -v name="$model" '
		{ d = $1 - $2; if (d < 0) d = -d; s = $1 < 0 ? -$1 : $1; if (s < 1) s = 1; r = d / s; if (r > worst) { worst = r; at = int((NR - 1) / 3) + 1 } }
		END { printf "%s: first 100 steps within %.2g of the reference, worst at step %d\n", name, worst, at; exit !(NR == 300 && worst <= 1e-4) }'; then
		failed=1
	fi
	awk -v m="$number" '$1 == "box" && $2 == m { print $3, $4, $5, $6, $7, $8 }' "$output" > "$work/box.txt"
	if ! awk 'NR > 60000 { a = (NR - 1) % 3; if (!(a in low) || $1 < low[a]) low[a] = $1; if (!(a in high) || $1 > high[a]) high[a] = $1 }
		END { print low[0], low[1], low[2], high[0], high[1], high[2] }' "$work/go.txt" | cat - "$work/box.txt" | awk -v name="$model" '
		NR == 1 { for (i = 1; i <= 6; i++) ref[i] = $i }
		NR == 2 { for (i = 1; i <= 6; i++) gpu[i] = $i }
		END {
			if (NR != 2) { print name ": no box"; exit 1 }
			worst = 0
			for (i = 1; i <= 6; i++) {
				a = (i - 1) % 3 + 1; extent = ref[a + 3] - ref[a]
				d = gpu[i] - ref[i]; if (d < 0) d = -d
				if (d / extent > worst) worst = d / extent
			}
			printf "%s: box (%.3f %.3f %.3f)..(%.3f %.3f %.3f), reference (%.3f %.3f %.3f)..(%.3f %.3f %.3f), off by %.2f%% of the extent at most\n", name, gpu[1], gpu[2], gpu[3], gpu[4], gpu[5], gpu[6], ref[1], ref[2], ref[3], ref[4], ref[5], ref[6], worst * 100
			exit !(worst <= 0.03)
		}'; then
		failed=1
	fi
	number=$((number + 1))
done
exit $failed
