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

// fakeLab moves into a temporary module with an SSH key and a playbook, and
// leaves only a fake podman and podman-compose on PATH. The latter prints each
// argument in brackets and exits with $FAKE_EXIT.
func fakeLab(t *testing.T) {
	t.Helper()
	bin, root := t.TempDir(), t.TempDir()
	files := map[string]string{
		filepath.Join(bin, "podman"):                         "#!/bin/sh\nexit 0\n",
		filepath.Join(bin, "podman-compose"):                 "#!/bin/sh\nprintf '[%s]' \"$@\"\nexit ${FAKE_EXIT:-0}\n",
		filepath.Join(root, compose.SSHKey):                  "key",
		filepath.Join(root, compose.SSHKey+".pub"):           "key",
		filepath.Join(root, "playbooks", "00_ping.yml"):      "",
		filepath.Join(root, "playbooks", "dir.yml", "empty"): "",
	}
	for path, content := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	t.Chdir(root)
}

const forge = "[-f][compose.yml][run][--rm][--no-deps][--entrypoint]"

func TestForgeCommands(t *testing.T) {
	const ping = forge + "[ansible][forge][-i][inventory/lab/hosts.yml][-m][ansible.builtin.ping][all]"
	const playbook = forge + "[ansible-playbook][forge][-i][inventory/lab/hosts.yml]"
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"ping"}, ping},
		{[]string{"ping", "-v", "--limit", "a b"}, ping + "[-v][--limit][a b]"},
		{[]string{"facts", "--check"}, playbook + "[playbooks/01_facts.yml][--check]"},
		{[]string{"play", "playbooks/00_ping.yml"}, playbook + "[playbooks/00_ping.yml]"},
		{[]string{"play", "playbooks/00_ping.yml", "--help", "--", "x"}, playbook + "[playbooks/00_ping.yml][--help][--][x]"},
	} {
		t.Run(strings.Join(test.args, " "), func(t *testing.T) {
			fakeLab(t)
			got, err := run(test.args...)
			if err != nil || got != test.want {
				t.Errorf("got %q, %v; want %q", got, err, test.want)
			}
		})
	}
}

func TestPlayAbsolutePath(t *testing.T) {
	fakeLab(t)
	path, err := filepath.Abs("playbooks/00_ping.yml")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := run("play", path); err != nil || !strings.HasSuffix(got, "["+path+"]") {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestPlayErrors(t *testing.T) {
	for _, test := range []struct {
		args []string
		want []string
	}{
		{[]string{"play"}, []string{"usage: ./lab play PLAYBOOK [ARGS...]", "for example"}},
		{[]string{"play", "nope.yml"}, []string{"playbook not found: nope.yml", "relative to"}},
		{[]string{"play", "playbooks/dir.yml"}, []string{"playbook not found"}},
		{[]string{"play", "-v"}, []string{"playbook not found: -v", "before any options"}},
		{[]string{"play", ""}, []string{"playbook not found"}},
	} {
		fakeLab(t)
		got, err := run(test.args...)
		if err == nil || got != "" {
			t.Errorf("%q: got output %q, error %v", test.args, got, err)
			continue
		}
		for _, want := range test.want {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%q: error %q lacks %q", test.args, err, want)
			}
		}
	}
}

func TestForgeCommandsExitStatus(t *testing.T) {
	for _, args := range [][]string{{"ping"}, {"facts"}, {"play", "playbooks/00_ping.yml"}} {
		fakeLab(t)
		t.Setenv("FAKE_EXIT", "4")
		_, err := run(args...)
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 4 {
			t.Errorf("%q: got %v", args, err)
		}
	}
}
