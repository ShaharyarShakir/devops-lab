package commands

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
	"github.com/spf13/cobra"
)

// inventoryFile is the inventory the forge container uses, relative to the module.
const inventoryFile = "inventory/lab/hosts.yml"

func newPing() *cobra.Command {
	return &cobra.Command{
		Use:   "ping [ARGS...]",
		Short: "Ping all managed hosts; extra arguments go to ansible",
		// Everything after the command goes to ansible.
		DisableFlagParsing: true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := composeEnv(cmd)
			if err != nil {
				return err
			}
			return compose.RunForge(env, "ansible", append([]string{"-i", inventoryFile, "-m", "ansible.builtin.ping", "all"}, args...)...)
		},
	}
}

func newFacts() *cobra.Command {
	return &cobra.Command{
		Use:   "facts [ARGS...]",
		Short: "Gather host facts; extra arguments go to ansible-playbook",
		// Everything after the command goes to ansible-playbook.
		DisableFlagParsing: true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := composeEnv(cmd)
			if err != nil {
				return err
			}
			return runPlaybook(env, "playbooks/01_facts.yml", args)
		},
	}
}

func newPlay() *cobra.Command {
	return &cobra.Command{
		Use:   "play PLAYBOOK [ARGS...]",
		Short: "Run a playbook; extra arguments go to ansible-playbook",
		// Everything after the playbook goes to ansible-playbook.
		DisableFlagParsing: true,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				return errors.New("usage: ./lab play PLAYBOOK [ARGS...]; for example ./lab play playbooks/00_ping.yml")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := composeEnv(cmd)
			if err != nil {
				return err
			}
			playbook := args[0]
			path := playbook
			if !filepath.IsAbs(path) {
				path = filepath.Join(env.Root, path)
			}
			if info, err := os.Stat(path); playbook == "" || err != nil || !info.Mode().IsRegular() {
				return fmt.Errorf("playbook not found: %s; give a file path relative to %s, before any options, for example playbooks/00_ping.yml", playbook, env.Root)
			}
			return runPlaybook(env, playbook, args[1:])
		},
	}
}

func runPlaybook(env compose.Env, playbook string, args []string) error {
	return compose.RunForge(env, "ansible-playbook", append([]string{"-i", inventoryFile, playbook}, args...)...)
}
