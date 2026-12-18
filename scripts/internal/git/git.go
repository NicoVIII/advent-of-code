// Package git runs git on a repository for the scripts.
package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Run runs git in root and returns its output, or an error that carries what git printed.
func Run(root string, arguments ...string) (string, error) {
	command := exec.Command("git", append([]string{"-C", root}, arguments...)...)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(arguments, " "), err, stderr.String())
	}
	return string(output), nil
}

// Root returns the root of the repository the working directory is in.
func Root() (string, error) {
	output, err := Run(".", "rev-parse", "--show-toplevel")
	return strings.TrimSpace(output), err
}
