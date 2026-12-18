package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NicoVIII/advent-of-code/scripts/internal/testrepo"
)

var program string

func TestMain(m *testing.M) {
	built, err := testrepo.Build("update-statistics")
	if err != nil {
		panic(err)
	}
	program = built
	code := m.Run()
	os.RemoveAll(filepath.Dir(program))
	os.Exit(code)
}

func add(repository testrepo.Repository, paths ...string) {
	for _, path := range paths {
		repository.Write(path, "code\n")
	}
}

// generate returns the page and the warnings.
func generate(t *testing.T, repository testrepo.Repository) (string, string) {
	t.Helper()
	repository.Git("add", "--all")
	result := repository.Run(program, nil, repository.Root)
	if result.ExitCode != 0 {
		t.Fatalf("update-statistics failed: %s", result.Stderr)
	}
	return repository.Read("docs/statistics.md"), result.Stderr
}

func assertContains(t *testing.T, text, part string) {
	t.Helper()
	if !strings.Contains(text, part) {
		t.Errorf("expected to find\n%s\nin\n%s", part, text)
	}
}

func TestCountsADayOnceForEveryWayToNameIt(t *testing.T) {
	// Arrange
	repository := testrepo.New(t)
	add(repository,
		"solutions/fsharp/2022/01/Program.fs",
		"solutions/fsharp/2022/01/Helper.fs",
		"solutions/gleam/src/year2022/day01.gleam",
		"solutions/gleam/src/year2022/day01/parser.gleam",
		"solutions/gleam/src/year2022/day02.gleam",
		"solutions/gleam/2023/day25/src/day25.gleam",
	)
	// Act
	page, warnings := generate(t, repository)
	// Assert
	assertContains(t, page, "| | 2022 | 2023 |\n")
	assertContains(t, page, "| F# | 1 |  |\n")
	assertContains(t, page, "| Gleam | 2 | 1 |\n")
	assertContains(t, page, "| **Any language** | 2 | 1 |\n")
	if warnings != "" {
		t.Errorf("expected no warnings, got %q", warnings)
	}
}

func TestIgnoresDaysWithoutSolutionCode(t *testing.T) {
	// Arrange
	repository := testrepo.New(t)
	add(repository,
		"solutions/go/2022/01/main.go",
		"solutions/go/2022/02/README.md",
		"solutions/go/test/2022/day03/some_test.go",
	)
	if err := os.Symlink("../../../puzzle-data/2022", filepath.Join(repository.Root, "solutions/go/2022/04")); err != nil {
		t.Fatal(err)
	}
	// Act
	page, _ := generate(t, repository)
	// Assert
	assertContains(t, page, "| Go | 1 |\n| **Any language** | 1 |\n")
}

func TestSumsNonEmptyLinesPerLanguageAndYear(t *testing.T) {
	// Arrange
	repository := testrepo.New(t)
	repository.Write("solutions/go/2022/01/main.go", "a\n\n  \nb\n")
	repository.Write("solutions/go/2022/shared/grid.go", "a\nb\nc")
	repository.Write("solutions/go/2023/01/main.go", "a\n")
	// Act
	page, _ := generate(t, repository)
	// Assert
	assertContains(t, page, "```mermaid\ntreemap-beta\n\"Go\"\n    \"2022\": 5\n    \"2023\": 1\n```")
	assertContains(t, page, "| Go | 5 | 1 |\n")
}

func TestKeepsHandwrittenAndAISolutionsApart(t *testing.T) {
	// Arrange
	repository := testrepo.New(t)
	add(repository, "solutions-ai/go/year2025/day01/main.go")
	// Act
	page, _ := generate(t, repository)
	// Assert
	handwritten, ai, _ := strings.Cut(page, "## AI\n")
	assertContains(t, handwritten, "## Handwritten\n\nNothing here yet.")
	assertContains(t, ai, "| Go | 1 |\n")
}

func TestWarnsAboutALanguageWithoutRecognisableDays(t *testing.T) {
	// Arrange
	repository := testrepo.New(t)
	add(repository, "solutions/roc/twenty-two/first.roc")
	// Act
	_, warnings := generate(t, repository)
	// Assert
	assertContains(t, warnings, "No days found in solutions/roc")
}
