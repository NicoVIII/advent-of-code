package main

import (
	"fmt"
	"strconv"
	"strings"
)

type language struct {
	// The folder of the language's project in solutions-ai.
	folder string
	name   string
	// One day's solution, relative to the language's project, as formats of year and day. The
	// first is the path a solved day always has.
	paths []string
}

type puzzle struct {
	language language
	year     int
	day      int
}

var (
	gleam = language{"gleam", "Gleam", []string{
		"src/year%[1]d/day%02[2]d.gleam",
		"src/year%[1]d/day%02[2]d",
		"test/year%[1]d/day%02[2]d_test.gleam",
		"test/year%[1]d/day%02[2]d",
	}}
	golang    = language{"go", "Go", []string{"year%[1]d/day%02[2]d/main.go", "year%[1]d/day%02[2]d"}}
	languages = []language{gleam, golang}
)

// A language the maintainer also solves by hand gets a puzzle only after the handwritten solution
// exists, so the two stay independent. Any other language gets every puzzle that has a handwritten
// solution in some language.
var puzzles = []puzzle{
	{gleam, 2026, 1},
	{golang, 2026, 1},
	{gleam, 2026, 2},
	{golang, 2026, 2},
}

func parsePuzzle(argument string) (puzzle, error) {
	parts := strings.Split(argument, "/")
	if len(parts) != 3 {
		return puzzle{}, fmt.Errorf("expected language/year/day, e.g. gleam/2026/01, got %q", argument)
	}
	year, yearErr := strconv.ParseUint(parts[1], 10, 16)
	day, dayErr := strconv.ParseUint(parts[2], 10, 8)
	if yearErr != nil || dayErr != nil {
		return puzzle{}, fmt.Errorf("expected language/year/day, e.g. gleam/2026/01, got %q", argument)
	}
	folders := make([]string, len(languages))
	for index, language := range languages {
		if language.folder == parts[0] {
			return puzzle{language, int(year), int(day)}, nil
		}
		folders[index] = language.folder
	}
	return puzzle{}, fmt.Errorf("unknown language %q, expected one of %s", parts[0], strings.Join(folders, ", "))
}

func (puzzle puzzle) project() string {
	return "solutions-ai/" + puzzle.language.folder
}

func (puzzle puzzle) solutionPaths() []string {
	paths := make([]string, len(puzzle.language.paths))
	for index, format := range puzzle.language.paths {
		paths[index] = puzzle.project() + "/" + fmt.Sprintf(format, puzzle.year, puzzle.day)
	}
	return paths
}

func (puzzle puzzle) label() string {
	return fmt.Sprintf("%d day %02d in %s", puzzle.year, puzzle.day, puzzle.language.name)
}
