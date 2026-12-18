// Package testrepo drives a built script against a throwaway git repository.
package testrepo

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Environment is this process's environment without git's variables. A hook sets them for the
// repository being committed to, and they would point every git call at it instead of the
// throwaway one.
func Environment() []string {
	var environment []string
	for _, variable := range os.Environ() {
		if !strings.HasPrefix(variable, "GIT_") {
			environment = append(environment, variable)
		}
	}
	return environment
}

// Build compiles the package in the working directory, which is the one under test, into a
// temporary directory. The caller removes that directory, the executable's parent.
func Build(name string) (string, error) {
	directory, err := os.MkdirTemp("", name)
	if err != nil {
		return "", err
	}
	program := filepath.Join(directory, name)
	build := exec.Command("go", "build", "-o", program, ".")
	build.Stderr = os.Stderr
	return program, build.Run()
}

type Repository struct {
	t    *testing.T
	Root string
}

func New(t *testing.T) Repository {
	repository := Repository{t, t.TempDir()}
	repository.Git("init", "--quiet", "--initial-branch=main")
	repository.Git("config", "user.name", "Test")
	repository.Git("config", "user.email", "test@example.com")
	repository.Git("config", "commit.gpgsign", "false")
	return repository
}

func (repository Repository) Git(arguments ...string) string {
	repository.t.Helper()
	command := exec.Command("git", append([]string{"-C", repository.Root}, arguments...)...)
	command.Env = Environment()
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		repository.t.Fatalf("git %s: %v: %s", strings.Join(arguments, " "), err, stderr.String())
	}
	return string(output)
}

func (repository Repository) Write(path, content string) {
	repository.t.Helper()
	file := filepath.Join(repository.Root, path)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		repository.t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		repository.t.Fatal(err)
	}
}

func (repository Repository) Read(path string) string {
	repository.t.Helper()
	content, err := os.ReadFile(filepath.Join(repository.Root, path))
	if err != nil {
		repository.t.Fatal(err)
	}
	return string(content)
}

type Result struct {
	Stdout, Stderr string
	ExitCode       int
}

// Run starts the program in the repository's root, with extra variables added to Environment.
func (repository Repository) Run(program string, variables []string, arguments ...string) Result {
	repository.t.Helper()
	command := exec.Command(program, arguments...)
	command.Dir = repository.Root
	command.Env = append(Environment(), variables...)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		repository.t.Fatal(err)
	}
	return Result{stdout.String(), stderr.String(), command.ProcessState.ExitCode()}
}
