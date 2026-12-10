package commands

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

const usageText = `Usage: ./lab COMMAND [ARGS...]

Lab lifecycle:
  doctor                    Check prerequisites
  up                        Build and start managed hosts
  studio                    Start the hosts and browser-based VS Code
  status                    Show Compose service status
  down                      Remove lab containers and network
  reset                     Tear down lab and remove SSH keys
  up|status|down|reset|doctor MODULE
                            Act on another module, such as containers
  version                   Print the lab version

Host management:
  hosts                     List all managed hosts
  add-host NAME [--port PORT] Add a host to the lab
  remove-host NAME          Remove a host from the lab
  regenerate-inventory      Regenerate inventories from host configuration
  inventory [ARGS...]       Show the inventory graph

Convenience commands:
  ping [ARGS...]            Ping all managed hosts
  facts [ARGS...]            Gather host facts
  play PLAYBOOK [ARGS...]   Run an Ansible playbook
  shell HOST                SSH into a managed host

Exercises:
  watch                     Check on every save and advance
  list                      List the exercises and your progress
  verify [EXERCISE]         Check an exercise (default: the current one)
  hint [EXERCISE]           Show one more hint
  reset EXERCISE            Start an exercise over

Ansible CLI passthrough:
  ansible ARGS...
  ansible-playbook ARGS...
  ansible-inventory ARGS...
  ansible-vault ARGS...
  ansible-doc ARGS...
  ansible-galaxy ARGS...
  ansible-config ARGS...
  ansible-console ARGS...
  ansible-pull ARGS...
  ansible-test ARGS...
  lint [ARGS...]
  exec COMMAND [ARGS...]

Examples:
  ./lab ping
  ./lab facts
  ./lab play playbooks/10_baseline.yml
  ./lab ansible web -m ansible.builtin.command -a uptime
  ./lab ansible-inventory --graph
  ./lab lint
  ./lab studio
  ./lab hosts
  ./lab add-host foo --port 2230
  ./lab remove-host foo
`

func printUsage(out io.Writer) error {
	_, err := io.WriteString(out, usageText)
	return err
}

// setHelp makes help, -h and --help print usageText. Each other command keeps
// the help Cobra generates for it.
func setHelp(root *cobra.Command) {
	generated := root.HelpFunc()
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		if cmd != root {
			generated(cmd, args)
			return
		}
		if err := printUsage(cmd.OutOrStdout()); err != nil {
			cmd.PrintErrln("error: cannot print the usage:", err)
		}
	})
	root.SetHelpCommand(&cobra.Command{
		Use:   "help",
		Short: "Show usage",
		// The Bash command ignored all arguments; keep that.
		DisableFlagParsing: true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return printUsage(cmd.OutOrStdout())
		},
	})
}

// unknown shows the usage on the error stream, as ./lab always has, and
// returns the error for what was typed.
func unknown(cmd *cobra.Command, problem string) error {
	if err := printUsage(cmd.ErrOrStderr()); err != nil {
		return err
	}
	return fmt.Errorf("%s; %s", problem, helpHint)
}
