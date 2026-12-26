package commands

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
	"github.com/ShaharyarShakir/devops-lab/cli/internal/lifecycle"
	"github.com/spf13/cobra"
)

// runners runs exercises. Ansible's run in its forge container; those of other
// modules run on the host, with the learner's own rootless Podman.
type runners struct {
	cmd *cobra.Command
	env compose.Env // the Ansible module
}

// Up starts a module, showing the output only if that fails.
func (r runners) Up(name string) error {
	var log bytes.Buffer
	fmt.Fprintf(r.env.Out, "Starting the %s module...\n", name)
	var err error
	if name == ansible {
		err = lifecycle.Up(quiet(r.env, &log))
	} else {
		m, env, loadErr := loadModule(r.cmd, name)
		if loadErr != nil {
			return loadErr
		}
		err = startModule(r.cmd, m, quiet(env, &log))
	}
	if err != nil {
		r.env.Out.Write(log.Bytes())
		return fmt.Errorf("cannot start the %s module: %w; see the output above", name, err)
	}
	return nil
}

func quiet(env compose.Env, log io.Writer) compose.Env {
	env.Out, env.Err = log, log
	return env
}

func (r runners) Run(name, dir, script string) ([]byte, int, error) {
	if name != ansible {
		return runOnHost(dir, script)
	}
	return compose.CaptureForge(r.env, dir, []string{
		"ANSIBLE_INVENTORY=/workspace/" + inventoryFile,
		"ANSIBLE_HOST_KEY_CHECKING=False",
		"ANSIBLE_RETRY_FILES_ENABLED=False",
		"ANSIBLE_PYTHON_INTERPRETER=auto_silent",
	}, script)
}

func runOnHost(dir, script string) ([]byte, int, error) {
	cmd := exec.Command("sh", "-c", script)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return out, exit.ExitCode(), nil
	}
	if err != nil {
		return out, 0, fmt.Errorf("cannot run sh in %s: %w; run ./lab reset for this exercise", dir, err)
	}
	return out, 0, nil
}
