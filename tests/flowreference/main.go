// Command flowreference prints the states chaosrack's trajectory of a flow
// gives for the first N RK4 steps from its initial condition, no transient,
// one coordinate a line as tests/flow-compare.cx prints them. With -map it
// prints the first N iterates of a map, x and y, as tests/map-compare.cx
// prints them.
// Usage: flowreference [-map] model steps
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

func main() {
	iterates := flag.Bool("map", false, "the model is a map")
	flag.Parse()
	model := flag.Arg(0)
	steps, _ := strconv.Atoi(flag.Arg(1))
	if *iterates {
		points := dynamics.MapPoints(model, steps)
		if len(points) < steps {
			fmt.Fprintln(os.Stderr, "no map", model)
			os.Exit(1)
		}
		for _, p := range points {
			fmt.Println(strconv.FormatFloat(p[0], 'g', -1, 64))
			fmt.Println(strconv.FormatFloat(p[1], 'g', -1, 64))
		}
		return
	}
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
