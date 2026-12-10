package commands

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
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
	filter, err := compose.ContainerFilter(root)
	if err != nil {
		return nil
	}
	out, err := exec.Command("podman", "ps",
		"--filter", filter,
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

func newAddHost() *cobra.Command {
	return &cobra.Command{
		Use:   "add-host NAME [--port PORT]",
		Short: "Add a host; regenerate inventories and compose.yml",
		// Parsed by hand: the Bash command ignored unknown arguments; keep that.
		DisableFlagParsing: true,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				return errors.New("usage: add-host NAME [--port PORT]")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			port := ""
			for i := 1; i < len(args); i++ {
				if value, ok := strings.CutPrefix(args[i], "--port="); ok {
					port = value
				} else if args[i] == "--port" {
					if i+1 == len(args) {
						return errors.New("--port needs a value, for example --port 2230")
					}
					i++
					port = args[i]
				}
			}
			env, err := hostEnv(cmd)
			if err != nil {
				return err
			}
			return hostcmd.Add(env, args[0], port)
		},
	}
}

func newHosts() *cobra.Command {
	return &cobra.Command{
		Use:   "hosts",
		Short: "List all managed hosts",
		// The Bash command ignored all arguments; keep that.
		DisableFlagParsing: true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			env, err := hostEnv(cmd)
			if err != nil {
				return err
			}
			return hostcmd.List(env)
		},
	}
}

func newShell() *cobra.Command {
	return &cobra.Command{
		Use:   "shell HOST",
		Short: "SSH into a managed host",
		// The Bash command ignored extra arguments; keep that.
		DisableFlagParsing: true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := hostEnv(cmd)
			if err != nil {
				return err
			}
			host := ""
			if len(args) > 0 {
				host = args[0]
			}
			return hostcmd.Shell(env, hostcmd.SSH{LookPath: exec.LookPath, Exec: syscall.Exec}, host)
		},
	}
}
