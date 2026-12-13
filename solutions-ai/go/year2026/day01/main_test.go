package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const puzzleDir = "../../../../puzzle-data/2026/puzzles/01"

func readPuzzleFile(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(puzzleDir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestSolve(t *testing.T) {
	for _, name := range []string{"example", "puzzle"} {
		t.Run(name, func(t *testing.T) {
			// Arrange
			input := readPuzzleFile(t, name+"-input.txt")
			want := readPuzzleFile(t, name+"-output.txt")

			// Act
			got, err := solve(input)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if strings.TrimSpace(got) != strings.TrimSpace(want) {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}
