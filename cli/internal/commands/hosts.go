package commands

import (
	"errors"
	"os"
	"os/exec"
	"strings"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/hostcmd"
	"github.com/spf13/cobra"
)

// hostEnv runs the host commands in the current folder: ./lab cds into the module.
func hostEnv(cmd *cobra.Command) (hostcmd.Env, error) {
	root, err := os.Getwd()
	if err != nil {
		return hostcmd.Env{}, err
	}
	return hostcmd.Env{
		Root:    root,
		In:      cmd.InOrStdin(),
		Out:     cmd.OutOrStdout(),
		Err:     cmd.ErrOrStderr(),
		Running: runningContainers,
	}, nil
}

// runningContainers asks podman for this module's running containers of a host.
// Without podman there is nothing running.
func runningContainers(root, host string) []string {
	out, err := exec.Command("podman", "ps",
		"--filter", "label=com.docker.compose.project.working_dir="+root,
		"--filter", "label=com.docker.compose.service="+host,
		"--format", "{{.Names}}").Output()
	if err != nil {
		return nil
	}
	return strings.Fields(string(out))
}

func newRemoveHost() *cobra.Command {
	return &cobra.Command{
		Use:   "remove-host NAME",
		Short: "Remove a host after typing yes; regenerate inventories",
		// The Bash command ignored extra arguments; keep that.
		DisableFlagParsing: true,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				return errors.New("usage: remove-host NAME; run ./lab hosts to list the hosts")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := hostEnv(cmd)
			if err != nil {
				return err
			}
			return hostcmd.Remove(env, args[0])
		},
	}
}
