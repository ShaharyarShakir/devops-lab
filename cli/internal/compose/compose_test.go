package compose

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeCompose writes a podman-compose that prints its arguments and exits with code.
func fakeCompose(t *testing.T, code string) Env {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "podman-compose")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho \"$PWD $*\"\nexit "+code+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	key := filepath.Join(root, SSHKey)
	if err := os.MkdirAll(filepath.Dir(key), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(key, []byte("key"), 0o600); err != nil {
		t.Fatal(err)
	}
	return Env{Root: root, In: strings.NewReader(""), Out: &bytes.Buffer{}, Err: &bytes.Buffer{},
		LookPath: func(string) (string, error) { return script, nil }}
}

func TestRunForge(t *testing.T) {
	env := fakeCompose(t, "0")
	if err := RunForge(env, "ansible-inventory", "-i", "x", "--graph", "web"); err != nil {
		t.Fatal(err)
	}
	want := env.Root + " -f compose.yml run --rm --no-deps --entrypoint ansible-inventory forge -i x --graph web\n"
	if got := env.Out.(*bytes.Buffer).String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRunForgeExitStatus(t *testing.T) {
	err := RunForge(fakeCompose(t, "3"), "ansible-inventory")
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 3 {
		t.Fatalf("got %v", err)
	}
}

func TestRunForgeErrors(t *testing.T) {
	env := fakeCompose(t, "0")
	env.LookPath = func(string) (string, error) { return "", exec.ErrNotFound }
	if err := RunForge(env, "x"); err == nil || !strings.Contains(err.Error(), "podman-compose is required") {
		t.Errorf("got %v", err)
	}
	env = fakeCompose(t, "0")
	os.Remove(filepath.Join(env.Root, SSHKey))
	if err := RunForge(env, "x"); err == nil || !strings.Contains(err.Error(), "./lab up") {
		t.Errorf("got %v", err)
	}
}
