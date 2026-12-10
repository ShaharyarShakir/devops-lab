package commands

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeTools puts only a fake podman and podman-compose on PATH and moves into
// an empty module folder. Like the real one with compose.yml, the fake
// podman-compose refuses to load without the required variables.
func fakeTools(t *testing.T) {
	t.Helper()
	bin := t.TempDir()
	scripts := map[string]string{
		"podman": "#!/bin/sh\nexit 0\n",
		"podman-compose": `#!/bin/sh
: "${SEMAPHORE_ADMIN_PASSWORD:?}" "${SEMAPHORE_ACCESS_KEY_ENCRYPTION:?}" "${STUDIO_PASSWORD:?}"
echo "$*"
exit "${FAKE_EXIT:-0}"
`,
	}
	for name, script := range scripts {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	for _, name := range []string{"SEMAPHORE_ADMIN_PASSWORD", "SEMAPHORE_ACCESS_KEY_ENCRYPTION", "STUDIO_PASSWORD", "FAKE_EXIT"} {
		t.Setenv(name, "")
	}
	t.Chdir(t.TempDir())
}

func TestStatusWithoutDotEnv(t *testing.T) {
	fakeTools(t)
	// Extra arguments are ignored, as in the Bash command.
	out, err := run("status", "--all", "web")
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if want := "-f compose.yml ps\n"; out != want {
		t.Errorf("got %q, want %q", out, want)
	}
	// status only reads: no SSH key, no .env.
	if files, err := os.ReadDir("."); err != nil || len(files) != 0 {
		t.Errorf("module folder changed: %v %v", files, err)
	}
}

func TestStatusExitStatus(t *testing.T) {
	fakeTools(t)
	t.Setenv("FAKE_EXIT", "3")
	_, err := run("status")
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 3 {
		t.Fatalf("got %v", err)
	}
}

func TestStatusRequiresTools(t *testing.T) {
	fakeTools(t)
	t.Setenv("PATH", t.TempDir())
	if _, err := run("status"); err == nil || !strings.Contains(err.Error(), "podman is required") {
		t.Errorf("got %v", err)
	}
}
