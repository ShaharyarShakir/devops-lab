// Package doctor checks the host's prerequisites. It changes nothing.
package doctor

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Host is what doctor reads from the machine.
type Host struct {
	OSRelease func() (io.ReadCloser, error)
	LookPath  func(name string) (string, error)
	// Rootless returns podman's "Rootless=..." line, or "" if unknown.
	Rootless func() string
}

var tools = []string{"podman", "podman-compose", "ssh", "ssh-keygen"}

// required tools make doctor fail; the others are only reported.
var required = []string{"podman", "podman-compose"}

// Run prints the report and returns an error if a required tool is missing.
func Run(w io.Writer, h Host) error {
	fmt.Fprintf(w, "OS: %s\n", osName(h))

	found := map[string]bool{}
	for _, tool := range tools {
		if path, err := h.LookPath(tool); err == nil {
			found[tool] = true
			fmt.Fprintln(w, path)
		}
	}
	if line := h.Rootless(); line != "" {
		fmt.Fprintln(w, line)
	}

	for _, tool := range required {
		if !found[tool] {
			return errors.New(tool + " is required; install it with your package manager and make sure it is on PATH")
		}
	}
	return nil
}

func osName(h Host) string {
	const fallback = "Linux"
	f, err := h.OSRelease()
	if err != nil {
		return fallback
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if value, ok := strings.CutPrefix(scanner.Text(), "PRETTY_NAME="); ok {
			if value = strings.Trim(value, `"'`); value != "" {
				return value
			}
		}
	}
	return fallback
}
