package commands

import (
	"errors"
	"slices"
	"strings"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/compose"
	"github.com/spf13/cobra"
)

// ansibleTools are the Ansible commands the usage text of ./lab lists.
var ansibleTools = []string{
	"ansible",
	"ansible-playbook",
	"ansible-inventory",
	"ansible-vault",
	"ansible-doc",
	"ansible-galaxy",
	"ansible-config",
	"ansible-console",
	"ansible-pull",
	"ansible-test",
}

// passthroughCommands returns the commands that hand their arguments to a tool
// in the forge container. Like Bash, any other name starting with "ansible" is
// a tool too, so invoked, the command being run, gets a hidden one.
func passthroughCommands(invoked string) []*cobra.Command {
	var cmds []*cobra.Command
	for _, tool := range ansibleTools {
		cmds = append(cmds, newTool(tool, tool))
	}
	if strings.HasPrefix(invoked, "ansible") && !slices.Contains(ansibleTools, invoked) {
		other := newTool(invoked, invoked)
		other.Hidden = true
		cmds = append(cmds, other)
	}
	return append(cmds, newTool("lint", "ansible-lint"), newExec())
}

// newTool makes the command name, which runs tool with all its arguments.
func newTool(name, tool string) *cobra.Command {
	return &cobra.Command{
		Use:   name + " [ARGS...]",
		Short: "Run " + tool + " in the forge container",
		// Everything after the command goes to the tool.
		DisableFlagParsing: true,
		Args:               cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runForge(cmd, tool, args)
		},
	}
}

func newExec() *cobra.Command {
	return &cobra.Command{
		Use:   "exec COMMAND [ARGS...]",
		Short: "Run a command in the forge container",
		// Everything after exec belongs to the command.
		DisableFlagParsing: true,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				return errors.New("usage: ./lab exec COMMAND [ARGS...]; for example ./lab exec ansible --version")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return runForge(cmd, args[0], args[1:])
		},
	}
}

func runForge(cmd *cobra.Command, tool string, args []string) error {
	env, err := composeEnv(cmd)
	if err != nil {
		return err
	}
	return compose.RunForge(env, tool, args...)
}
