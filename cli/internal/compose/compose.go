// Package compose runs podman-compose for a module.
package compose

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

// Env is what running podman-compose uses from the machine.
type Env struct {
	Root     string // the module folder, with compose.yml
	In       io.Reader
	Out, Err io.Writer
	LookPath func(string) (string, error)
}

// SSHKey is the lab key, relative to the module root; ./lab up creates it.
const SSHKey = ".lab/ssh/id_ed25519"

// RunForge runs tool in a disposable forge container with args.
// A failing tool returns its *exec.ExitError, so callers can pass its exit status on.
func RunForge(env Env, tool string, args ...string) error {
	pc, err := env.LookPath("podman-compose")
	if err != nil {
		return errors.New("podman-compose is required; install it with your package manager and make sure it is on PATH (./lab doctor checks)")
	}
	if _, err := os.Stat(filepath.Join(env.Root, SSHKey)); err != nil {
		return fmt.Errorf("SSH key %s is missing; run ./lab up first", SSHKey)
	}
	cmd := exec.Command(pc, append([]string{"-f", "compose.yml", "run", "--rm", "--no-deps", "--entrypoint", tool, "forge"}, args...)...)
	cmd.Dir = env.Root
	cmd.Stdin, cmd.Stdout, cmd.Stderr = env.In, env.Out, env.Err
	return cmd.Run()
}
