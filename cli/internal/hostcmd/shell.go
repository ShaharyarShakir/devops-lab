package hostcmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/labhosts"
)

// originalPorts are used for an original host the configuration does not give.
var originalPorts = map[string]int{"atlas": 2226, "beacon": 2227, "ledger": 2228, "vaultbox": 2229}

// SSH is how Shell starts ssh.
type SSH struct {
	LookPath func(string) (string, error)
	// Exec replaces this process, as syscall.Exec does, so ssh owns the
	// terminal and its exit status is the command's.
	Exec func(path string, argv, env []string) error
}

// Shell opens an SSH session to a host as learner.
func Shell(env Env, ssh SSH, name string) error {
	port, err := sshPort(env.Root, name)
	if err != nil {
		return err
	}
	key := filepath.Join(env.Root, compose.SSHKey)
	if info, err := os.Stat(key); err != nil || info.Size() == 0 {
		return errors.New("SSH key missing; run ./lab up first")
	}
	path, err := ssh.LookPath("ssh")
	if err != nil {
		return errors.New("ssh is required; install OpenSSH with your package manager")
	}
	argv := []string{
		"ssh",
		"-i", key,
		"-p", strconv.Itoa(port),
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		"learner@127.0.0.1",
	}
	if err := ssh.Exec(path, argv, os.Environ()); err != nil {
		return fmt.Errorf("cannot run %s: %w; reinstall OpenSSH", path, err)
	}
	return nil
}

// sshPort is the configured port of a host. An unreadable configuration does
// not stop an original host from being reached.
func sshPort(root, name string) (int, error) {
	var hosts []labhosts.Host
	err := labhosts.EnsureConfig(root)
	if err == nil {
		hosts, err = labhosts.Load(root)
	}
	if i := slices.IndexFunc(hosts, func(h labhosts.Host) bool { return h.Name == name }); i >= 0 {
		return hosts[i].Port, nil
	}
	if port, ok := originalPorts[name]; ok {
		return port, nil
	}
	if err != nil {
		return 0, err
	}
	return 0, errors.New("usage: ./lab shell HOST (see ./lab hosts)")
}
