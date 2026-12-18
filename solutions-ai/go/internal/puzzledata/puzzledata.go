// Package puzzledata reads the inputs and recorded answers that the tests compare with from the
// private puzzle-data clone at the repository root.
package puzzledata

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func dayDir(year, day string) string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("puzzledata: cannot locate its own source file")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "..", "puzzle-data", year, "puzzles", day)
}

// Read returns the content of a file of a day's puzzle data, e.g. "example-input.txt", and fails
// the test when it can't be read.
func Read(t *testing.T, year, day, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(dayDir(year, day), name))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}
