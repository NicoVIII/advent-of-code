package main

import (
	"testing"

	"github.com/NicoVIII/advent-of-code/solutions-ai/go/internal/puzzledata"
)

func TestSolve(t *testing.T) {
	for _, name := range []string{"example", "puzzle"} {
		t.Run(name, func(t *testing.T) {
			// Arrange
			input := puzzledata.Read(t, "2026", "01", name+"-input.txt")
			want := puzzledata.Read(t, "2026", "01", name+"-output.txt")

			// Act
			got := solve(input)

			// Assert
			if got != want {
				t.Errorf("got\n%s\nwant\n%s", got, want)
			}
		})
	}
}
