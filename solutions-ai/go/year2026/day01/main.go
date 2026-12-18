package main

import (
	"fmt"
	"os"

	"github.com/NicoVIII/advent-of-code/solutions-ai/go/year2026/day01/inventory"
)

func solve(input string) string {
	ids := inventory.Parse(input)
	return fmt.Sprintf("%d\n%d\n", inventory.MostCommonProduct(ids), inventory.LeastCommonProduct(ids))
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: day01 <input file>")
		os.Exit(2)
	}
	input, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(solve(string(input)))
}
