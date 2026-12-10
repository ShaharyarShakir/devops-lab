package hostcmd

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/labtest"
)

// TestMain doubles as a lab process that runs Shell, so that a test can let it
// be replaced by a fake ssh.
func TestMain(m *testing.M) {
	if root := os.Getenv("SHELL_TEST_ROOT"); root != "" {
		err := Shell(Env{Root: root}, SSH{LookPath: exec.LookPath, Exec: syscall.Exec}, os.Getenv("SHELL_TEST_HOST"))
		os.Stderr.WriteString("ssh did not replace the process: ")
		if err != nil {
			os.Stderr.WriteString(err.Error())
		}
		os.Exit(99)
	}
	os.Exit(m.Run())
}

func shellModule(t *testing.T, config string) string {
	t.Helper()
	root := labtest.Module(t, "")
	if config != "" {
		labtest.WriteConfig(t, root, config)
	}
	writeKey(t, root, "key")
	return root
}

func writeKey(t *testing.T, root, content string) {
	t.Helper()
	key := filepath.Join(root, compose.SSHKey)
	if err := os.MkdirAll(filepath.Dir(key), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(key, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// fakeSSH records the command line Shell would run.
func fakeSSH(argv *[]string) SSH {
	return SSH{
		LookPath: func(name string) (string, error) { return "/fake/" + name, nil },
		Exec: func(_ string, args, _ []string) error {
			*argv = args
			return nil
		},
	}
}

func TestShellPorts(t *testing.T) {
	const moved = "hosts:\n  atlas: {port: 2300}\n  web: {port: 2231}\n"
	for _, tc := range []struct{ name, config, host, port string }{
		{"default configuration is created", "", "beacon", "2227"},
		{"configured port wins", moved, "atlas", "2300"},
		{"added host", moved, "web", "2231"},
		{"atlas fallback", "hosts: {}\n", "atlas", "2226"},
		{"beacon fallback", moved, "beacon", "2227"},
		{"ledger fallback", moved, "ledger", "2228"},
		{"vaultbox fallback", moved, "vaultbox", "2229"},
		{"fallback with a broken configuration", "hosts: [\n", "atlas", "2226"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := shellModule(t, tc.config)
			var argv []string
			if err := Shell(Env{Root: root}, fakeSSH(&argv), tc.host); err != nil {
				t.Fatal(err)
			}
			want := []string{"ssh", "-i", filepath.Join(root, compose.SSHKey), "-p", tc.port,
				"-o", "StrictHostKeyChecking=no", "-o", "UserKnownHostsFile=/dev/null", "learner@127.0.0.1"}
			if !slices.Equal(argv, want) {
				t.Errorf("got  %q\nwant %q", argv, want)
			}
		})
	}
}

func TestShellErrors(t *testing.T) {
	missing := func(string) (string, error) { return "", errors.New("not found") }
	for _, tc := range []struct {
		name, config, host, want string
		prepare                  func(t *testing.T, root string, ssh *SSH)
	}{
		{name: "no host", want: "usage: ./lab shell HOST"},
		{name: "unknown host", host: "nope", want: "usage: ./lab shell HOST"},
		{name: "broken configuration", config: "hosts: [\n", host: "web", want: "hosts.yml"},
		{name: "no key", host: "atlas", want: "run ./lab up first", prepare: func(t *testing.T, root string, _ *SSH) {
			if err := os.Remove(filepath.Join(root, compose.SSHKey)); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "empty key", host: "atlas", want: "run ./lab up first", prepare: func(t *testing.T, root string, _ *SSH) {
			writeKey(t, root, "")
		}},
		{name: "no ssh", host: "atlas", want: "install OpenSSH", prepare: func(_ *testing.T, _ string, ssh *SSH) {
			ssh.LookPath = missing
		}},
		{name: "ssh cannot start", host: "atlas", want: "reinstall OpenSSH", prepare: func(_ *testing.T, _ string, ssh *SSH) {
			ssh.Exec = func(string, []string, []string) error { return errors.New("exec format error") }
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := shellModule(t, tc.config)
			var argv []string
			ssh := fakeSSH(&argv)
			if tc.prepare != nil {
				tc.prepare(t, root, &ssh)
			}
			err := Shell(Env{Root: root}, ssh, tc.host)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got error %v, want it to contain %q", err, tc.want)
			}
			if argv != nil {
				t.Errorf("ssh ran: %q", argv)
			}
		})
	}
}

func TestShellHandsOverToSSH(t *testing.T) {
	root := shellModule(t, "")
	bin := t.TempDir()
	script := "#!/bin/sh\nread line\necho \"got $line\"\necho warning >&2\nexit 42\n"
	if err := os.WriteFile(filepath.Join(bin, "ssh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "PATH="+bin, "SHELL_TEST_ROOT="+root, "SHELL_TEST_HOST=atlas")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader("hello\n"), &out, &errOut

	var exit *exec.ExitError
	if err := cmd.Run(); !errors.As(err, &exit) || exit.ExitCode() != 42 {
		t.Fatalf("got %v, want exit status 42; stderr: %s", err, errOut.String())
	}
	if out.String() != "got hello\n" || errOut.String() != "warning\n" {
		t.Errorf("stdout %q, stderr %q", out.String(), errOut.String())
	}
}
