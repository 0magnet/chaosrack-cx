// Command lorenzreference prints the states chaosrack's Lorenz trajectory gives for the
// first N RK4 steps from its initial condition, no transient, one
// coordinate a line as tests/lorenz-compare.cx prints them.
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

func main() {
	steps, _ := strconv.Atoi(os.Args[1])
	dt := float64(dynamics.LorenzDT)
	path := dynamics.Trajectory("lorenz", dynamics.TrajectoryOptions{Transient: 0, Duration: float64(steps) * dt, MaxPoints: steps + 10})
	for _, p := range path {
		for _, coordinate := range p {
			fmt.Println(strconv.FormatFloat(coordinate, 'g', -1, 64))
		}
	}
}
