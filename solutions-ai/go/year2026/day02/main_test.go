package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	puzzleDir = "../../../../puzzle-data/2026/puzzles/02"
	// unknownAnswer stands in a recorded output for a part the puzzle gives no answer for.
	unknownAnswer = "-"
)

func readPuzzleFile(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(puzzleDir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestSolve(t *testing.T) {
	names := []string{
		"example1-1", "example1-2", "example1-3", "example1-4",
		"example2-1", "example2-2", "example2-3", "example2-4",
		"puzzle",
	}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			// Arrange
			input := readPuzzleFile(t, name+"-input.txt")
			want := strings.Fields(readPuzzleFile(t, name+"-output.txt"))

			// Act
			output, err := solve(input)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Fields(output)
			if len(got) != len(want) {
				t.Fatalf("got %q, want %q", got, want)
			}
			for index, answer := range want {
				if answer != unknownAnswer && got[index] != answer {
					t.Errorf("part %d: got %s, want %s", index+1, got[index], answer)
				}
			}
		})
	}
}
