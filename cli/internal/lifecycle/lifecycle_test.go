package lifecycle

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/labtest"
)

// fake is a module copy with a key pair and a podman-compose that logs each
// call. As the real one, it fails if a variable of compose.yml is unset.
type fake struct {
	env      compose.Env
	out, err *bytes.Buffer
	log      string
}

func newFake(t *testing.T, script string) fake {
	t.Helper()
	for _, name := range []string{"SEMAPHORE_ADMIN_PASSWORD", "SEMAPHORE_ACCESS_KEY_ENCRYPTION", studioPassword} {
		t.Setenv(name, "")
	}
	f := fake{out: &bytes.Buffer{}, err: &bytes.Buffer{}, log: filepath.Join(t.TempDir(), "calls")}
	t.Setenv("CALLS", f.log)
	bin := filepath.Join(t.TempDir(), "podman-compose")
	if script == "" {
		script = `echo "$* studio=$STUDIO_PASSWORD" >>"$CALLS"
if [ ! -f .env ]; then
  : "${SEMAPHORE_ADMIN_PASSWORD:?}" "${SEMAPHORE_ACCESS_KEY_ENCRYPTION:?}" "${STUDIO_PASSWORD:?}"
fi`
	}
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	root := labtest.Module(t, "")
	key := filepath.Join(root, compose.SSHKey)
	if err := os.MkdirAll(filepath.Dir(key), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{key, key + ".pub"} {
		if err := os.WriteFile(path, []byte("key"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	f.env = compose.Env{Root: root, In: strings.NewReader(""), Out: f.out, Err: f.err,
		LookPath: func(string) (string, error) { return bin, nil }}
	return f
}

func (f fake) calls(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(f.log)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return string(data)
}

func (f fake) dotenv(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(f.env.Root, ".env")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestUpWithoutDotenv(t *testing.T) {
	f := newFake(t, "")
	if err := Up(f.env); err != nil {
		t.Fatal(err)
	}
	want := "-f compose.yml up -d --build atlas beacon ledger vaultbox studio=unused\n" +
		"-f compose.yml ps studio=unused\n"
	if got := f.calls(t); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if _, err := os.Stat(filepath.Join(f.env.Root, ".env")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("up touched .env: %v", err)
	}
	if f.err.Len() != 0 {
		t.Errorf("unexpected warning: %s", f.err)
	}
}

func TestUpHosts(t *testing.T) {
	for name, tc := range map[string]struct {
		config, want string
		warns        bool
	}{
		"configured": {"hosts:\n  zed: {port: 2231}\n  box: {port: 2230}\n", "box zed", false},
		"invalid":    {"hosts: [", "atlas beacon ledger vaultbox", true},
		"empty":      {"hosts: {}\n", "atlas beacon ledger vaultbox", true},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFake(t, "")
			labtest.WriteConfig(t, f.env.Root, tc.config)
			if err := Up(f.env); err != nil {
				t.Fatal(err)
			}
			if want := "up -d --build " + tc.want + " studio="; !strings.Contains(f.calls(t), want) {
				t.Errorf("got %q, want %q", f.calls(t), want)
			}
			if warned := f.err.Len() > 0; warned != tc.warns {
				t.Errorf("warnings: %q", f.err)
			}
		})
	}
}

func TestExitStatus(t *testing.T) {
	f := newFake(t, `echo "$*" >>"$CALLS"; exit 3`)
	f.dotenv(t, "STUDIO_PASSWORD=x\n")
	for name, run := range map[string]func(compose.Env) error{"up": Up, "studio": Studio} {
		os.Remove(f.log)
		var exit *exec.ExitError
		if err := run(f.env); !errors.As(err, &exit) || exit.ExitCode() != 3 {
			t.Errorf("%s: got %v", name, err)
		}
		if strings.Contains(f.calls(t), " ps") {
			t.Errorf("%s: went on after a failure: %q", name, f.calls(t))
		}
	}
	if strings.Contains(f.out.String(), "http://") {
		t.Errorf("printed URLs after a failure: %s", f.out)
	}
}

func TestStudioGeneratesPassword(t *testing.T) {
	for name, before := range map[string]string{
		"absent": "SEMAPHORE_ADMIN_PASSWORD=a",
		"empty":  "STUDIO_PASSWORD=\n",
	} {
		t.Run(name, func(t *testing.T) {
			f := newFake(t, "")
			path := f.dotenv(t, before)
			if err := Studio(f.env); err != nil {
				t.Fatal(err)
			}
			after := read(t, path)
			match := regexp.MustCompile(`^\nSTUDIO_PASSWORD=([0-9a-f]{48})\n$`).FindStringSubmatch(strings.TrimPrefix(after, before))
			if !strings.HasPrefix(after, before) || match == nil {
				t.Fatal("expected the old content followed by a 48 hex character password")
			}
			if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
				t.Errorf("mode: %v %v", info.Mode(), err)
			}
			if strings.Contains(f.out.String()+f.err.String(), match[1]) {
				t.Error("the password was printed")
			}
			// compose must read .env, not get a placeholder that overrides it.
			if want := "up -d --build atlas beacon ledger vaultbox studio studio=\n"; !strings.Contains(f.calls(t), want) {
				t.Errorf("got %q", f.calls(t))
			}
			for _, want := range []string{"Generated STUDIO_PASSWORD", "http://127.0.0.1:8443", "http://127.0.0.1:3000"} {
				if !strings.Contains(f.out.String(), want) {
					t.Errorf("output lacks %q: %s", want, f.out)
				}
			}
			if err := Studio(f.env); err != nil {
				t.Fatal(err)
			}
			if read(t, path) != after {
				t.Error("a second run changed .env")
			}
		})
	}
}

func TestStudioKeepsPassword(t *testing.T) {
	for _, content := range []string{"STUDIO_PASSWORD=mine\n", "export STUDIO_PASSWORD=mine\n"} {
		f := newFake(t, "")
		path := f.dotenv(t, content)
		if err := Studio(f.env); err != nil {
			t.Fatal(err)
		}
		if got := read(t, path); got != content {
			t.Errorf("changed %q to %q", content, got)
		}
	}
}

func TestStudioRequiresDotenv(t *testing.T) {
	f := newFake(t, "")
	err := Studio(f.env)
	if err == nil || !strings.Contains(err.Error(), ".env is missing") {
		t.Fatalf("got %v", err)
	}
	if got := f.calls(t); got != "" {
		t.Errorf("compose ran: %q", got)
	}
}

func TestMissingToolsWriteNothing(t *testing.T) {
	f := newFake(t, "")
	path := f.dotenv(t, "")
	f.env.LookPath = func(string) (string, error) { return "", exec.ErrNotFound }
	for _, run := range []func(compose.Env) error{Up, Studio} {
		if err := run(f.env); err == nil || !strings.Contains(err.Error(), "is required") {
			t.Errorf("got %v", err)
		}
	}
	if read(t, path) != "" {
		t.Error(".env was changed")
	}
}
