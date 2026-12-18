package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/NicoVIII/advent-of-code/scripts/internal/testrepo"
)

var program string

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func must2[T any](value T, err error) T {
	must(err)
	return value
}

// fakeClaude stands in for claude: it solves the puzzle its prompt names by committing the day's
// entry file, or with FAKE_CLAUDE=idle answers without writing anything.
func fakeClaude() {
	prompt := os.Args[slices.Index(os.Args, "-p")+1]
	match := regexp.MustCompile(`^Solve (\d+) day (\d+) in (\w+)\.$`).FindStringSubmatch(prompt)
	year, day, language := match[1], match[2], match[3]
	if os.Getenv("FAKE_CLAUDE") != "idle" {
		entry := map[string]string{
			"Gleam": fmt.Sprintf("solutions-ai/gleam/src/year%s/day%s.gleam", year, day),
			"Go":    fmt.Sprintf("solutions-ai/go/year%s/day%s/main.go", year, day),
		}[language]
		must(os.MkdirAll(filepath.Dir(entry), 0o755))
		must(os.WriteFile(entry, []byte("new\n"), 0o644))
		must(exec.Command("git", "add", entry).Run())
		message := fmt.Sprintf("Add the AI solution of %s day %s in %s", year, day, language)
		must(exec.Command("git", "commit", "--quiet", "-m", message).Run())
	}
	fmt.Println(`{"type": "result", "is_error": false}`)
}

// The test binary is also the stand-in for claude, linked into PATH under that name.
func TestMain(m *testing.M) {
	if filepath.Base(os.Args[0]) == "claude" {
		fakeClaude()
		return
	}
	built, err := testrepo.Build("regenerate-ai-solutions")
	must(err)
	program = built
	must(os.Symlink(must2(os.Executable()), filepath.Join(filepath.Dir(program), "claude")))
	code := m.Run()
	os.RemoveAll(filepath.Dir(program))
	os.Exit(code)
}

func commit(repository testrepo.Repository, paths ...string) {
	for _, path := range paths {
		repository.Write(path, "old\n")
	}
	repository.Git("add", "--all")
	repository.Git("commit", "--quiet", "-m", "Old solutions")
}

func regenerateWith(repository testrepo.Repository, claude string, puzzles ...string) testrepo.Result {
	path := "PATH=" + filepath.Dir(program) + string(os.PathListSeparator) + os.Getenv("PATH")
	return repository.Run(program, []string{path, "FAKE_CLAUDE=" + claude}, puzzles...)
}

func TestReplacesEachSolutionWithANewOne(t *testing.T) {
	// Arrange
	repository := testrepo.New(t)
	commit(repository,
		"solutions-ai/gleam/src/year2026/day01.gleam",
		"solutions-ai/gleam/src/year2026/day01/parser.gleam",
		"solutions-ai/gleam/test/year2026/day01_test.gleam",
		"solutions-ai/go/year2026/day01/main.go",
		"solutions-ai/go/year2026/day01/parser/parser.go",
	)
	// Act
	result := regenerateWith(repository, "solve", "gleam/2026/01", "go/2026/01")
	// Assert
	if result.ExitCode != 0 {
		t.Fatalf("regenerate-ai-solutions failed: %s", result.Stderr)
	}
	files := strings.Fields(repository.Git("ls-files", "solutions-ai"))
	expectedFiles := []string{"solutions-ai/gleam/src/year2026/day01.gleam", "solutions-ai/go/year2026/day01/main.go"}
	if !slices.Equal(files, expectedFiles) {
		t.Errorf("expected the files %v, got %v", expectedFiles, files)
	}
	if content := repository.Read("solutions-ai/gleam/src/year2026/day01.gleam"); content != "new\n" {
		t.Errorf("expected the new solution, got %q", content)
	}
	subjects := strings.Split(strings.TrimSpace(repository.Git("log", "--format=%s", "-3")), "\n")
	expectedSubjects := []string{
		"Add the AI solution of 2026 day 01 in Go",
		"Add the AI solution of 2026 day 01 in Gleam",
		"Remove the AI solutions of 2 puzzles to regenerate them",
	}
	if !slices.Equal(subjects, expectedSubjects) {
		t.Errorf("expected the commits %q, got %q", expectedSubjects, subjects)
	}
	body := strings.TrimSpace(repository.Git("log", "--format=%b", "-1", "HEAD~2"))
	expectedBody := "- 2026 day 01 in Gleam\n- 2026 day 01 in Go"
	if body != expectedBody {
		t.Errorf("expected the deletion to list %q, got %q", expectedBody, body)
	}
	if _, err := os.Stat(filepath.Join(repository.Root, "regenerate-logs/2026-01-gleam.jsonl")); err != nil {
		t.Errorf("expected a transcript: %v", err)
	}
}

func TestLeavesOtherDaysAndHandwrittenSolutionsAlone(t *testing.T) {
	// Arrange
	repository := testrepo.New(t)
	commit(repository,
		"solutions-ai/gleam/src/year2026/day01.gleam",
		"solutions-ai/gleam/src/year2026/day10.gleam",
		"solutions/gleam/src/year2026/day01.gleam",
	)
	// Act
	result := regenerateWith(repository, "solve", "gleam/2026/01")
	// Assert
	if result.ExitCode != 0 {
		t.Fatalf("regenerate-ai-solutions failed: %s", result.Stderr)
	}
	for _, path := range []string{"solutions-ai/gleam/src/year2026/day10.gleam", "solutions/gleam/src/year2026/day01.gleam"} {
		if content := repository.Read(path); content != "old\n" {
			t.Errorf("expected %s untouched, got %q", path, content)
		}
	}
	expectedSubject := "Remove the AI solution of 2026 day 01 in Gleam to regenerate it"
	if subject := strings.TrimSpace(repository.Git("log", "--format=%s", "-1", "HEAD~1")); subject != expectedSubject {
		t.Errorf("expected the deletion %q, got %q", expectedSubject, subject)
	}
}

// The Go solution is gone although its session never ran: every deletion comes before the first
// session, so no session finds an old solution to take after.
func TestStopsWhenASessionLandsNoSolution(t *testing.T) {
	// Arrange
	repository := testrepo.New(t)
	commit(repository, "solutions-ai/gleam/src/year2026/day01.gleam", "solutions-ai/go/year2026/day01/main.go")
	// Act
	result := regenerateWith(repository, "idle", "gleam/2026/01", "go/2026/01")
	// Assert
	if result.ExitCode == 0 || !strings.Contains(result.Stderr, "landed no solution") {
		t.Errorf("expected it to stop because no solution landed, got %d: %s", result.ExitCode, result.Stderr)
	}
	if _, err := os.Stat(filepath.Join(repository.Root, "solutions-ai/go/year2026/day01/main.go")); !os.IsNotExist(err) {
		t.Errorf("expected the Go solution deleted before the first session, got %v", err)
	}
}

func TestRefusesToDeleteUncommittedWork(t *testing.T) {
	// Arrange
	repository := testrepo.New(t)
	commit(repository, "solutions-ai/gleam/src/year2026/day01.gleam", "solutions-ai/go/year2026/day01/main.go")
	repository.Write("solutions-ai/go/year2026/day01/main.go", "edited\n")
	// Act
	result := regenerateWith(repository, "solve", "gleam/2026/01", "go/2026/01")
	// Assert
	if result.ExitCode == 0 || !strings.Contains(result.Stderr, "uncommitted changes") {
		t.Errorf("expected it to refuse because of uncommitted changes, got %d: %s", result.ExitCode, result.Stderr)
	}
	if content := repository.Read("solutions-ai/go/year2026/day01/main.go"); content != "edited\n" {
		t.Errorf("expected the edit kept, got %q", content)
	}
	if content := repository.Read("solutions-ai/gleam/src/year2026/day01.gleam"); content != "old\n" {
		t.Errorf("expected no solution deleted while another has uncommitted changes, got %q", content)
	}
}
