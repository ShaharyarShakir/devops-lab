package compose

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Network is the network compose.yml names. The name is fixed, so other
// copies of this module use the same network.
const Network = "ansible-lab"

// ContainerFilter is the podman ps filter matching the containers of the
// module at root, including one-off "run" containers. podman-compose labels
// them with the real path of the folder holding compose.yml.
func ContainerFilter(root string) (string, error) {
	dir, err := filepath.Abs(root)
	if err == nil {
		dir, err = filepath.EvalSymlinks(dir)
	}
	if err != nil {
		return "", fmt.Errorf("cannot resolve the module folder %s: %w; run ./lab from an existing checkout", root, err)
	}
	return "label=com.docker.compose.project.working_dir=" + dir, nil
}

// Down removes the module's containers and the lab network. Images, volumes
// and the SSH key stay.
func Down(env Env) error {
	if err := removeAll(env); err != nil {
		return err
	}
	fmt.Fprintln(env.Out, "Lab containers and network removed. Named volumes and SSH keys preserved.")
	return nil
}

// Reset is Down followed by deleting the lab SSH key pair. The key is kept
// when anything before it fails.
func Reset(env Env) error {
	if err := removeAll(env); err != nil {
		return fmt.Errorf("%w. The SSH key was kept", err)
	}
	private := filepath.Join(env.Root, SSHKey)
	for _, path := range []string{private, private + ".pub"} {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("cannot delete %s: %w; check its permissions and run ./lab reset again", path, err)
		}
	}
	fmt.Fprintln(env.Out, "Lab reset. Named volumes are preserved.")
	fmt.Fprintln(env.Out, "Run ./lab up to recreate the lab SSH key and start the hosts.")
	return nil
}

// removeAll reports podman failures without wrapping its *exec.ExitError:
// main would print nothing, and these errors must say how to go on.
func removeAll(env Env) error {
	podman, err := lookTools(env)
	if err != nil {
		return err
	}
	filter, err := ContainerFilter(env.Root)
	if err != nil {
		return err
	}
	run := func(args ...string) error {
		cmd := exec.Command(podman, args...)
		cmd.Stdout, cmd.Stderr = env.Out, env.Err
		return cmd.Run()
	}

	list := exec.Command(podman, "ps", "-aq", "--filter", filter)
	list.Stderr = env.Err
	out, err := list.Output()
	if err != nil {
		return fmt.Errorf("cannot list the lab containers: %v; fix the podman error above and try again", err)
	}
	if ids := strings.Fields(string(out)); len(ids) == 0 {
		fmt.Fprintln(env.Out, "No lab containers to remove.")
	} else if err := run(append([]string{"rm", "-f"}, ids...)...); err != nil {
		return fmt.Errorf("cannot remove the lab containers: %v; fix the podman error above and try again", err)
	}

	// "network exists" exits 1 for a missing network.
	if err := run("network", "exists", Network); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			return nil
		}
		return fmt.Errorf("cannot check the network %s: %v; fix the podman error above and try again", Network, err)
	}
	// No --force: it would remove containers of other folders using it.
	if err := run("network", "rm", Network); err != nil {
		return fmt.Errorf("the lab containers of this folder are gone, but the network %s cannot be removed: %v; "+
			"another checkout may still use it: list its containers with podman ps -a --filter network=%s, "+
			"run ./lab down in that checkout, then try again", Network, err, Network)
	}
	return nil
}
