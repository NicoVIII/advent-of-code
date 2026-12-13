// Day 2 of 2026: Fulminating Farmland.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/NicoVIII/advent-of-code/solutions-ai/go/year2026/day02/robot"
)

func solve(input string) string {
	program := robot.ParseProgram(strings.TrimRight(input, "\r\n"))
	return fmt.Sprintf("%d\n%d\n", program.Distance(), program.Rearrange().Distance())
}

func run(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("expected the path of the input file as only argument, got %d arguments", len(args))
	}
	input, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	fmt.Print(solve(string(input)))
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
