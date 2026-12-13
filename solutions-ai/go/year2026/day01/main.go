// Day 1 of 2026: Dusty Shed.
package main

import (
	"fmt"
	"os"

	"github.com/NicoVIII/advent-of-code/solutions-ai/go/year2026/day01/inventory"
)

func solve(input string) (string, error) {
	ids, err := inventory.ParseIDs(input)
	if err != nil {
		return "", err
	}
	products, err := inventory.FindProducts(ids)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d\n%d\n", products.MostCommon, products.LeastCommon), nil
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
