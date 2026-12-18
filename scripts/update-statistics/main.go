// Command update-statistics writes docs/statistics.md from the solutions tracked in a repository.
//
// Usage: update-statistics [repository root]
//
// Without an argument it works on the repository the working directory is in. It expects
// <root folder>/<language>/.../<year>/.../<day>, where a year is "2024" or "year2024" and a day is
// "02" or "day02", as a folder or as a file name.
package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/NicoVIII/advent-of-code/scripts/internal/git"
)

const pagePath = "docs/statistics.md"

const symlinkMode = "120000"

var folders = []struct{ title, folder string }{
	{"Handwritten", "solutions"},
	{"AI", "solutions-ai"},
}

// trackedFiles lists the tracked files without symlinks, which lead to the puzzle data.
func trackedFiles(root, folder string) ([]string, error) {
	output, err := git.Run(root, "ls-files", "--stage", "-z", "--", folder+"/")
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, entry := range strings.Split(output, "\x00") {
		meta, path, found := strings.Cut(entry, "\t")
		if found && !strings.HasPrefix(meta, symlinkMode) {
			paths = append(paths, path)
		}
	}
	return paths, nil
}

func countLines(path string) (int, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	lines := bytes.FieldsFunc(content, func(r rune) bool { return r == '\n' || r == '\r' })
	count := 0
	for _, line := range lines {
		if len(bytes.Trim(line, " \t\v\f")) > 0 {
			count++
		}
	}
	return count, nil
}

func readCodeFiles(root string, paths []string) ([]codeFile, error) {
	var files []codeFile
	for _, path := range paths {
		location, isCode := locate(path)
		if !isCode {
			continue
		}
		lines, err := countLines(filepath.Join(root, path))
		if err != nil {
			return nil, err
		}
		files = append(files, codeFile{location, lines})
	}
	return files, nil
}

func repositoryRoot() (string, error) {
	if len(os.Args) > 1 {
		return os.Args[1], nil
	}
	return git.Root()
}

func run() error {
	root, err := repositoryRoot()
	if err != nil {
		return err
	}
	var sections []section
	for _, folder := range folders {
		paths, err := trackedFiles(root, folder.folder)
		if err != nil {
			return err
		}
		files, err := readCodeFiles(root, paths)
		if err != nil {
			return err
		}
		for _, language := range languagesWithoutDays(paths, files) {
			fmt.Fprintf(os.Stderr, "::warning::No days found in %s/%s\n", folder.folder, language)
		}
		sections = append(sections, section{folder.title, files})
	}
	target := filepath.Join(root, pagePath)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, []byte(page(sections)), 0o644)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
