package commands

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
)

// fakeForge puts a fake podman and podman-compose on PATH and moves into a
// temporary module with an SSH key. The fake prints one argument per line and
// exits with $FAKE_STATUS.
func fakeForge(t *testing.T) {
	t.Helper()
	bin, root := t.TempDir(), t.TempDir()
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\"\nexit ${FAKE_STATUS:-0}\n"
	for _, name := range []string{"podman", "podman-compose"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	key := filepath.Join(root, compose.SSHKey)
	if err := os.MkdirAll(filepath.Dir(key), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{key, key + ".pub"} {
		if err := os.WriteFile(path, []byte("key"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	t.Chdir(root)
}

// forged is what the fake prints for tool run in the forge container with args.
func forged(tool string, args ...string) string {
	all := append([]string{"-f", "compose.yml", "run", "--rm", "--no-deps", "--entrypoint", tool, "forge"}, args...)
	return strings.Join(all, "\n") + "\n"
}

func TestPassthrough(t *testing.T) {
	fakeForge(t)
	args := []string{"--help", "-v", "--", "a b", "", "--nope=1", "help"}
	tools := map[string]string{"lint": "ansible-lint", "ansible-lint": "ansible-lint", "ansible-new": "ansible-new", "ansiblex": "ansiblex"}
	for _, tool := range ansibleTools {
		tools[tool] = tool
	}
	for name, tool := range tools {
		for _, extra := range [][]string{nil, args, {"-h"}, {"--", "--help"}} {
			out, err := run(append([]string{name}, extra...)...)
			if err != nil {
				t.Fatalf("%s %q: %v", name, extra, err)
			}
			if want := forged(tool, extra...); out != want {
				t.Errorf("%s %q: got %q, want %q", name, extra, out, want)
			}
		}
	}
}

func TestExec(t *testing.T) {
	fakeForge(t)
	for _, args := range [][]string{{"ls"}, {"ls", "--help", "--", "-l"}, {"--help"}, {"--", "ls"}, {"exec", "exec"}} {
		out, err := run(append([]string{"exec"}, args...)...)
		if err != nil {
			t.Fatalf("%q: %v", args, err)
		}
		if want := forged(args[0], args[1:]...); out != want {
			t.Errorf("%q: got %q, want %q", args, out, want)
		}
	}
}

func TestExecWithoutCommand(t *testing.T) {
	fakeForge(t)
	out, err := run("exec")
	if err == nil || !strings.Contains(err.Error(), "usage: ./lab exec COMMAND") {
		t.Fatalf("got %v", err)
	}
	if out != "" {
		t.Errorf("nothing should have run, got %q", out)
	}
}

func TestPassthroughExitStatus(t *testing.T) {
	fakeForge(t)
	t.Setenv("FAKE_STATUS", "4")
	for _, args := range [][]string{{"ansible"}, {"ansible-new"}, {"lint"}, {"exec", "false"}} {
		_, err := run(args...)
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 4 {
			t.Errorf("%q: got %v", args, err)
		}
	}
}
