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
	if err := os.WriteFile(key+".pub", []byte("key"), 0o644); err != nil {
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
	if err := RunForge(env, "x"); err == nil || !strings.Contains(err.Error(), "is required") {
		t.Errorf("got %v", err)
	}
}

func TestEnsureKey(t *testing.T) {
	env := fakeCompose(t, "0")
	os.Remove(filepath.Join(env.Root, SSHKey+".pub"))
	env.LookPath = exec.LookPath
	if _, err := exec.LookPath("ssh-keygen"); err != nil {
		t.Skip("ssh-keygen not on PATH")
	}
	private := filepath.Join(env.Root, SSHKey)
	if err := EnsureKey(env); err != nil { // the public half is missing
		t.Fatal(err)
	}
	first, err := os.ReadFile(private)
	if err != nil || string(first) == "key" {
		t.Fatalf("key not replaced: %v", err)
	}
	if err := EnsureKey(env); err != nil {
		t.Fatal(err)
	}
	if second, _ := os.ReadFile(private); string(second) != string(first) {
		t.Error("an existing key pair was replaced")
	}
}

func TestPlaceholders(t *testing.T) {
	for _, name := range required {
		t.Setenv(name, "")
	}
	root := t.TempDir()
	if got := placeholders(root); len(got) != len(required) {
		t.Errorf("without .env: %v", got)
	}
	dotenv := "SEMAPHORE_ADMIN_PASSWORD=a\nexport STUDIO_PASSWORD=b\nSEMAPHORE_ACCESS_KEY_ENCRYPTION=\n"
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte(dotenv), 0o600); err != nil {
		t.Fatal(err)
	}
	got := placeholders(root)
	if len(got) != 1 || got[0] != "SEMAPHORE_ACCESS_KEY_ENCRYPTION=unused" {
		t.Errorf("got %v", got)
	}
}
