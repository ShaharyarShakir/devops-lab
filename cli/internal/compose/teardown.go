package compose

import (
	"bytes"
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
// and the SSH key stay. The network is shared by every checkout: while
// containers of another checkout use it, it is kept and that is not an error.
func Down(env Env) error {
	kept, err := removeAll(env)
	if err != nil {
		return err
	}
	if kept {
		fmt.Fprintln(env.Out, "Lab containers removed. Named volumes and SSH keys preserved.")
	} else {
		fmt.Fprintln(env.Out, "Lab containers and network removed. Named volumes and SSH keys preserved.")
	}
	return nil
}

// Reset is Down followed by deleting the lab SSH key pair. The key is kept
// when anything before it fails.
func Reset(env Env) error {
	if _, err := removeAll(env); err != nil {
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

// removeAll removes the module's containers, then the shared network unless
// containers of another checkout (even stopped ones) still use it; kept
// reports that. It reports podman failures without wrapping its
// *exec.ExitError: main would print nothing, and these errors must say how to
// go on.
func removeAll(env Env) (kept bool, err error) {
	podman, err := lookTools(env)
	if err != nil {
		return false, err
	}
	filter, err := ContainerFilter(env.Root)
	if err != nil {
		return false, err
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
		return false, fmt.Errorf("cannot list the lab containers: %v; fix the podman error above and try again", err)
	}
	if ids := strings.Fields(string(out)); len(ids) == 0 {
		fmt.Fprintln(env.Out, "No lab containers to remove.")
	} else if err := run(append([]string{"rm", "-f"}, ids...)...); err != nil {
		return false, fmt.Errorf("cannot remove the lab containers: %v; fix the podman error above and try again", err)
	}

	// "network exists" exits 1 for a missing network.
	if err := run("network", "exists", Network); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			return false, nil
		}
		return false, fmt.Errorf("cannot check the network %s: %v; fix the podman error above and try again", Network, err)
	}
	// No --force: it would remove containers of other folders using it.
	// Its stderr is held back: "network is being used" is not an error here.
	var rmStderr bytes.Buffer
	rm := exec.Command(podman, "network", "rm", Network)
	rm.Stdout, rm.Stderr = env.Out, &rmStderr
	rmErr := rm.Run()
	if rmErr == nil {
		return false, nil
	}
	// The network is shared. Containers left on it belong to another
	// checkout, since this one's are gone: leave the network to them.
	users := exec.Command(podman, "ps", "-aq", "--filter", "network="+Network)
	users.Stderr = env.Err
	if out, err := users.Output(); err == nil {
		if n := len(strings.Fields(string(out))); n > 0 {
			fmt.Fprintf(env.Out, "Kept the network %s: %d container(s) of another checkout still use it. "+
				"Run ./lab down in that checkout to remove it.\n", Network, n)
			return true, nil
		}
	}
	env.Err.Write(rmStderr.Bytes())
	return false, fmt.Errorf("the lab containers of this folder are gone, but the network %s cannot be removed: %v; "+
		"check what uses it with podman ps -a --filter network=%s, then try again", Network, rmErr, Network)
}
