// Package compose runs podman-compose for a module.
package compose

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Env is what running podman-compose uses from the machine.
type Env struct {
	Root     string // the module folder, with compose.yml
	In       io.Reader
	Out, Err io.Writer
	LookPath func(string) (string, error)
}

// SSHKey is the lab key, relative to the module root.
const SSHKey = ".lab/ssh/id_ed25519"

// required are the variables compose.yml refuses to load without, even for
// commands that never start the service using them.
var required = []string{"SEMAPHORE_ADMIN_PASSWORD", "SEMAPHORE_ACCESS_KEY_ENCRYPTION", "STUDIO_PASSWORD"}

// Command returns a podman-compose command for the module, connected to env's
// streams. It requires podman and podman-compose.
func Command(env Env, args ...string) (*exec.Cmd, error) {
	if _, err := lookTools(env); err != nil {
		return nil, err
	}
	pc, err := env.LookPath("podman-compose")
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(pc, append([]string{"-f", "compose.yml"}, args...)...)
	cmd.Dir = env.Root
	cmd.Stdin, cmd.Stdout, cmd.Stderr = env.In, env.Out, env.Err
	cmd.Env = append(os.Environ(), placeholders(env.Root)...)
	return cmd, nil
}

// lookTools checks for podman and podman-compose and returns podman's path.
func lookTools(env Env) (string, error) {
	podman, err := env.LookPath("podman")
	if err != nil {
		return "", errors.New("podman is required; install it with your package manager and make sure it is on PATH (./lab doctor checks)")
	}
	if _, err := env.LookPath("podman-compose"); err != nil {
		return "", errors.New("podman-compose is required; install it with your package manager and make sure it is on PATH (./lab doctor checks)")
	}
	return podman, nil
}

// placeholders gives a dummy value to each required variable that neither the
// environment nor .env sets. A real value is never overridden.
func placeholders(root string) []string {
	data, _ := os.ReadFile(filepath.Join(root, ".env")) // no .env: all are unset
	var vars []string
	for _, name := range required {
		if os.Getenv(name) == "" && !DotenvSets(string(data), name) {
			vars = append(vars, name+"=unused")
		}
	}
	return vars
}

// DotenvSets reports whether the .env content gives name a non-empty value.
func DotenvSets(dotenv, name string) bool {
	for _, line := range strings.Split(dotenv, "\n") {
		line = strings.TrimPrefix(strings.TrimSpace(line), "export ")
		if value, ok := strings.CutPrefix(line, name+"="); ok && value != "" {
			return true
		}
	}
	return false
}

// EnsureKey creates the lab SSH key pair if either half is missing, and
// restores the permissions SSH insists on.
func EnsureKey(env Env) error {
	private := filepath.Join(env.Root, SSHKey)
	public := private + ".pub"
	dir := filepath.Dir(private)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("cannot create %s: %w; check its permissions", dir, err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return fmt.Errorf("cannot protect %s: %w; check its owner", dir, err)
	}
	if !nonEmpty(private) || !nonEmpty(public) {
		keygen, err := env.LookPath("ssh-keygen")
		if err != nil {
			return errors.New("ssh-keygen is required; install OpenSSH with your package manager")
		}
		for _, path := range []string{private, public} {
			if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("cannot replace %s: %w; check its permissions", path, err)
			}
		}
		cmd := exec.Command(keygen, "-q", "-t", "ed25519", "-N", "", "-C", "ansible-lab", "-f", private)
		cmd.Stdout, cmd.Stderr = env.Out, env.Err
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("ssh-keygen failed: %w; see its output above", err)
		}
	}
	for path, mode := range map[string]os.FileMode{private: 0o600, public: 0o644} {
		if err := os.Chmod(path, mode); err != nil {
			return fmt.Errorf("cannot protect %s: %w; check its owner", path, err)
		}
	}
	return nil
}

func nonEmpty(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Size() > 0
}

// CaptureForge runs script with sh in a disposable forge container, with dir
// mounted as the working folder and the given environment, and returns its
// output and exit status.
func CaptureForge(env Env, dir string, vars []string, script string) ([]byte, int, error) {
	var out bytes.Buffer
	env.In, env.Out, env.Err = nil, &out, &out
	args := []string{"run", "--rm", "--no-deps", "-T", "-v", dir + ":/exercise", "-w", "/exercise"}
	for _, v := range vars {
		args = append(args, "-e", v)
	}
	cmd, err := Command(env, append(args, "--entrypoint", "sh", "forge", "-c", script)...)
	if err != nil {
		return nil, 0, err
	}
	if err := EnsureKey(env); err != nil {
		return nil, 0, err
	}
	var exit *exec.ExitError
	if err := cmd.Run(); errors.As(err, &exit) {
		return out.Bytes(), exit.ExitCode(), nil
	} else if err != nil {
		return out.Bytes(), 0, fmt.Errorf("cannot run podman-compose: %w; check it with ./lab doctor", err)
	}
	return out.Bytes(), 0, nil
}

// RunForge runs tool in a disposable forge container with args, creating the
// SSH key first. A failing tool returns its *exec.ExitError, so callers can
// pass its exit status on.
func RunForge(env Env, tool string, args ...string) error {
	cmd, err := Command(env, append([]string{"run", "--rm", "--no-deps", "--entrypoint", tool, "forge"}, args...)...)
	if err != nil {
		return err
	}
	if err := EnsureKey(env); err != nil {
		return err
	}
	return cmd.Run()
}
