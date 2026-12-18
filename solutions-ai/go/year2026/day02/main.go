package main

import (
	"fmt"

	"github.com/NicoVIII/advent-of-code/solutions-ai/go/internal/cli"
	"github.com/NicoVIII/advent-of-code/solutions-ai/go/year2026/day02/robot"
)

func solve(input string) string {
	program := robot.Parse(input)
	return fmt.Sprintf("%d\n%d\n", robot.Distance(program), robot.GreedyDistance(program))
}

func main() {
	cli.Run(solve)
}
