// Command flowreference prints the states chaosrack's trajectory of a flow
// gives for the first N RK4 steps from its initial condition, no transient,
// one coordinate a line as tests/flow-compare.cx prints them.
// Usage: flowreference model steps
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

func main() {
	model := os.Args[1]
	steps, _ := strconv.Atoi(os.Args[2])
	dt, _, ok := dynamics.FlowFor(model)
	if !ok {
		fmt.Fprintln(os.Stderr, "no flow", model)
		os.Exit(1)
	}
	// Half a step more than asked, so Duration/dt cannot round down a step.
	path := dynamics.Trajectory(model, dynamics.TrajectoryOptions{Transient: 0, Duration: (float64(steps) + 0.5) * dt, MaxPoints: steps + 10})
	if len(path) < steps {
		fmt.Fprintln(os.Stderr, "only", len(path), "steps")
		os.Exit(1)
	}
	for _, p := range path[:steps] {
		for _, coordinate := range p {
			fmt.Println(strconv.FormatFloat(coordinate, 'g', -1, 64))
		}
	}
}
