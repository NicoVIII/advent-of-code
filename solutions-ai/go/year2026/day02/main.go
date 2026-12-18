package main

import (
	"fmt"
	"os"

	"github.com/NicoVIII/advent-of-code/solutions-ai/go/year2026/day02/robot"
)

func solve(input string) string {
	program := robot.Parse(input)
	return fmt.Sprintf("%d\n%d\n", robot.Distance(program), robot.GreedyDistance(program))
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: day02 <input file>")
		os.Exit(2)
	}
	input, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(solve(string(input)))
}
