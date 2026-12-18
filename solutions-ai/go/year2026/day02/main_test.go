package main

import (
	"strings"
	"testing"

	"github.com/NicoVIII/advent-of-code/solutions-ai/go/internal/puzzledata"
)

// The examples each cover one part; the recorded output marks the other part's line with "-".
var cases = []string{
	"example1-1", "example1-2", "example1-3", "example1-4",
	"example2-1", "example2-2", "example2-3", "example2-4",
	"puzzle",
}

func TestSolve(t *testing.T) {
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			input := puzzledata.Read(t, "2026", "02", name+"-input.txt")
			want := strings.Split(puzzledata.Read(t, "2026", "02", name+"-output.txt"), "\n")

			// Act
			got := strings.Split(solve(input), "\n")

			// Assert
			for part := range 2 {
				if want[part] != "-" && got[part] != want[part] {
					t.Errorf("part %d: got %s, want %s", part+1, got[part], want[part])
				}
			}
		})
	}
}
