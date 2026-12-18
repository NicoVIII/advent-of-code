// Package cli holds the command line handling that every day's program shares.
package cli

import (
	"fmt"
	"os"
	"path/filepath"
)

// Run solves the puzzle input at the path given as only argument and prints the answers. It ends
// the program with exit code 2 on wrong usage and 1 if the input can't be read.
func Run(solve func(input string) string) {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "usage: %s <input file>\n", filepath.Base(os.Args[0]))
		os.Exit(2)
	}
	input, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(solve(string(input)))
}
