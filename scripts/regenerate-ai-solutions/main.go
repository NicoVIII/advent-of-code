// Command regenerate-ai-solutions regenerates AI solutions, each puzzle in a fresh headless Claude
// Code session.
//
// Usage: regenerate-ai-solutions [language/year/day ...]
//
// It works on the repository the working directory is in. Without arguments it regenerates every
// puzzle in puzzles, in order; with arguments only those, e.g. `gleam/2026/01`. It first deletes
// the AI solutions of all selected puzzles in one commit, so that no old solution is left for a
// session to take after. Then it asks a new session at the repository root to solve each puzzle.
// Each session's transcript is kept in regenerate-logs. It stops at the first session that fails
// or doesn't land a solution; running it again with the puzzles left picks up from there.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/NicoVIII/advent-of-code/scripts/internal/git"
)

const logs = "regenerate-logs"

func currentBranch(root string) (string, error) {
	output, err := git.Run(root, "branch", "--show-current")
	return strings.TrimSpace(output), err
}

func ensureClean(root string, puzzle puzzle) error {
	status, err := git.Run(root, "status", "--porcelain", "--", puzzle.project())
	if err != nil {
		return err
	}
	if status != "" {
		return fmt.Errorf("%s has uncommitted changes", puzzle.project())
	}
	return nil
}

// deleteSolution stages the deletion of the puzzle's AI solution and returns the deleted files.
func deleteSolution(root string, puzzle puzzle) ([]string, error) {
	paths := puzzle.solutionPaths()
	if _, err := git.Run(root, append([]string{"rm", "-r", "--quiet", "--ignore-unmatch", "--"}, paths...)...); err != nil {
		return nil, err
	}
	output, err := git.Run(root, append([]string{"diff", "--cached", "--name-only", "--"}, paths...)...)
	if err != nil {
		return nil, err
	}
	return strings.FieldsFunc(output, func(r rune) bool { return r == '\n' }), nil
}

func deletionMessage(deleted []puzzle) string {
	if len(deleted) == 1 {
		return "Remove the AI solution of " + deleted[0].label() + " to regenerate it"
	}
	lines := make([]string, len(deleted))
	for index, puzzle := range deleted {
		lines[index] = "- " + puzzle.label()
	}
	return fmt.Sprintf("Remove the AI solutions of %d puzzles to regenerate them\n\n%s", len(deleted), strings.Join(lines, "\n"))
}

func lastLine(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	lines := strings.Split(strings.TrimRight(string(content), "\r\n"), "\n")
	return lines[len(lines)-1], nil
}

func runSession(root string, puzzle puzzle) error {
	if err := os.MkdirAll(filepath.Join(root, logs), 0o755); err != nil {
		return err
	}
	transcript := filepath.Join(root, logs, fmt.Sprintf("%d-%02d-%s.jsonl", puzzle.year, puzzle.day, puzzle.language.folder))
	output, err := os.Create(transcript)
	if err != nil {
		return err
	}
	defer output.Close()
	prompt := fmt.Sprintf("Solve %d day %02d in %s.", puzzle.year, puzzle.day, puzzle.language.name)
	session := exec.Command("claude", "-p", prompt, "--permission-mode", "auto", "--output-format", "stream-json", "--verbose")
	session.Dir = root
	session.Stdout = output
	session.Stderr = os.Stderr
	failed := fmt.Errorf("the session for %s failed, see %s", puzzle.label(), transcript)
	var exit *exec.ExitError
	if err := session.Run(); errors.As(err, &exit) {
		return failed
	} else if err != nil {
		return err
	}
	line, err := lastLine(transcript)
	if err != nil {
		return err
	}
	var result struct {
		Type    string `json:"type"`
		IsError bool   `json:"is_error"`
	}
	if json.Unmarshal([]byte(line), &result) != nil || result.Type != "result" || result.IsError {
		return failed
	}
	return nil
}

func ensureLanded(root string, puzzle puzzle, branch string) error {
	current, err := currentBranch(root)
	if err != nil {
		return err
	}
	if current != branch {
		return fmt.Errorf("the session for %s didn't return to %s", puzzle.label(), branch)
	}
	if err := ensureClean(root, puzzle); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(root, puzzle.solutionPaths()[0])); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("the session for %s landed no solution on %s", puzzle.label(), branch)
	} else if err != nil {
		return err
	}
	return nil
}

func deleteSolutions(root string, selected []puzzle) error {
	for _, puzzle := range selected {
		if err := ensureClean(root, puzzle); err != nil {
			return err
		}
	}
	var files []string
	var deleted []puzzle
	for _, puzzle := range selected {
		puzzleFiles, err := deleteSolution(root, puzzle)
		if err != nil {
			return err
		}
		if len(puzzleFiles) > 0 {
			files = append(files, puzzleFiles...)
			deleted = append(deleted, puzzle)
		}
	}
	if len(deleted) == 0 {
		return nil
	}
	// Committing the deleted files by name leaves other staged work alone.
	_, err := git.Run(root, append([]string{"commit", "--quiet", "-m", deletionMessage(deleted), "--"}, files...)...)
	return err
}

func solve(root string, puzzle puzzle, branch string) error {
	fmt.Println("Solving " + puzzle.label())
	if err := runSession(root, puzzle); err != nil {
		return err
	}
	return ensureLanded(root, puzzle, branch)
}

func selectedPuzzles(arguments []string) ([]puzzle, error) {
	if len(arguments) == 0 {
		return puzzles, nil
	}
	selected := make([]puzzle, len(arguments))
	for index, argument := range arguments {
		puzzle, err := parsePuzzle(argument)
		if err != nil {
			return nil, err
		}
		selected[index] = puzzle
	}
	return selected, nil
}

func run() error {
	selected, err := selectedPuzzles(os.Args[1:])
	if err != nil {
		return err
	}
	root, err := git.Root()
	if err != nil {
		return err
	}
	branch, err := currentBranch(root)
	if err != nil {
		return err
	}
	if err := deleteSolutions(root, selected); err != nil {
		return err
	}
	for _, puzzle := range selected {
		if err := solve(root, puzzle, branch); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Stopped: "+err.Error())
		os.Exit(1)
	}
}
