// Day 1 of 2025: Secret Entrance.
package main

import (
	"fmt"
	"os"

	"github.com/NicoVIII/advent-of-code/solutions-ai/go/year2025/day01/safe"
)

func solve(input string) (string, error) {
	rotations, err := safe.ParseRotations(input)
	if err != nil {
		return "", err
	}
	passwords := safe.FindPasswords(rotations)
	return fmt.Sprintf("%d\n%d\n", passwords.ZeroStops, passwords.ZeroClicks), nil
}

func run(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("expected the path of the input file as only argument, got %d arguments", len(args))
	}
	input, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	output, err := solve(string(input))
	if err != nil {
		return fmt.Errorf("%s: %w", args[0], err)
	}
	fmt.Print(output)
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
