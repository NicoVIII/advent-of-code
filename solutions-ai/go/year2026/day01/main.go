package main

import (
	"fmt"

	"github.com/NicoVIII/advent-of-code/solutions-ai/go/internal/cli"
	"github.com/NicoVIII/advent-of-code/solutions-ai/go/year2026/day01/inventory"
)

func solve(input string) string {
	ids := inventory.Parse(input)
	return fmt.Sprintf("%d\n%d\n", inventory.MostCommonProduct(ids), inventory.LeastCommonProduct(ids))
}

func main() {
	cli.Run(solve)
}
